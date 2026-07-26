// Package downloader implements concurrent, resumable media downloads.
package downloader

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/yuzzothecreator/zutu-engine/core/media"
	"github.com/yuzzothecreator/zutu-engine/pkg/logger"
	"github.com/yuzzothecreator/zutu-engine/pkg/utils"
)

// Options controls a single download operation.
type Options struct {
	OutputDir      string
	Filename       string
	FormatID       string
	MaxRetries     int
	RetryBackoff   time.Duration
	Timeout        time.Duration
	UserAgent      string
	ChunkSize      int64
	AllowOverwrite bool
	Headers        map[string]string
	Progress       ProgressFunc
}

// ProgressFunc receives download progress updates.
type ProgressFunc func(p Progress)

// Progress reports bytes transferred for a download.
type Progress struct {
	Downloaded int64
	Total      int64
	Filename   string
}

// Result describes a completed download.
type Result struct {
	Path     string
	Bytes    int64
	FormatID string
	Resumed  bool
}

// Downloader downloads media described by media.Info.
type Downloader interface {
	Download(ctx context.Context, info media.Info, opts Options) (*Result, error)
}

// HTTPDownloader streams media over HTTP(S) with resume and retry support.
type HTTPDownloader struct {
	client *http.Client
	queue  *Queue
}

// New creates an HTTPDownloader with the given worker count.
func New(workers int) *HTTPDownloader {
	if workers < 1 {
		workers = 1
	}
	return &HTTPDownloader{
		client: &http.Client{
			Timeout: 0, // per-request context controls deadlines
		},
		queue: NewQueue(workers),
	}
}

// Queue returns the underlying worker queue.
func (d *HTTPDownloader) Queue() *Queue {
	return d.queue
}

// Download selects a format and downloads it to disk.
func (d *HTTPDownloader) Download(ctx context.Context, info media.Info, opts Options) (*Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	format, err := selectFormat(info, opts.FormatID)
	if err != nil {
		return nil, err
	}
	if _, err := utils.ValidateURL(format.URL); err != nil {
		return nil, fmt.Errorf("format url: %w", err)
	}

	outDir := opts.OutputDir
	if outDir == "" {
		outDir = "."
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, fmt.Errorf("create output dir: %w", err)
	}

	filename := opts.Filename
	if filename == "" {
		filename = utils.SafeFilename(info.Title) + format.PreferredExt()
	} else {
		filename = utils.SafeFilename(filename)
	}

	dest, err := utils.SafeJoin(outDir, filename)
	if err != nil {
		return nil, err
	}

	if !opts.AllowOverwrite {
		if _, err := os.Stat(dest); err == nil {
			return nil, fmt.Errorf("file already exists: %s (set AllowOverwrite to replace)", dest)
		}
	}

	headers := mergeHeaders(info.Headers, format.Headers, opts.Headers)
	if opts.UserAgent != "" {
		if headers == nil {
			headers = map[string]string{}
		}
		if _, ok := headers["User-Agent"]; !ok {
			headers["User-Agent"] = opts.UserAgent
		}
	}

	retries := opts.MaxRetries
	if retries < 0 {
		retries = 0
	}
	backoff := opts.RetryBackoff
	if backoff <= 0 {
		backoff = time.Second
	}

	var lastErr error
	var resumed bool
	var written int64

	for attempt := 0; attempt <= retries; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if attempt > 0 {
			logger.Ctx().Warn().Int("attempt", attempt).Err(lastErr).Msg("retrying download")
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff * time.Duration(attempt)):
			}
		}

		n, didResume, err := d.downloadOnce(ctx, format.URL, dest, headers, opts)
		if err != nil {
			lastErr = err
			continue
		}
		written = n
		resumed = didResume
		lastErr = nil
		break
	}
	if lastErr != nil {
		return nil, fmt.Errorf("download failed after %d attempts: %w", retries+1, lastErr)
	}

	return &Result{
		Path:     dest,
		Bytes:    written,
		FormatID: format.ID,
		Resumed:  resumed,
	}, nil
}

func (d *HTTPDownloader) downloadOnce(
	ctx context.Context,
	rawURL, dest string,
	headers map[string]string,
	opts Options,
) (int64, bool, error) {
	var existing int64
	resumed := false

	if st, err := os.Stat(dest); err == nil {
		existing = st.Size()
		resumed = existing > 0
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return 0, false, fmt.Errorf("build request: %w", err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	if existing > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", existing))
	}

	resp, err := d.client.Do(req)
	if err != nil {
		return 0, false, fmt.Errorf("http get: %w", err)
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusOK:
		// Server ignored Range; restart from scratch.
		existing = 0
		resumed = false
	case resp.StatusCode == http.StatusPartialContent:
		// Resume accepted.
	case resp.StatusCode >= 400:
		return 0, false, fmt.Errorf("unexpected status %s", resp.Status)
	default:
		return 0, false, fmt.Errorf("unexpected status %s", resp.Status)
	}

	flag := os.O_CREATE | os.O_WRONLY
	if existing > 0 && resp.StatusCode == http.StatusPartialContent {
		flag |= os.O_APPEND
	} else {
		flag |= os.O_TRUNC
		existing = 0
		resumed = false
	}

	f, err := os.OpenFile(dest, flag, 0o644)
	if err != nil {
		return 0, false, fmt.Errorf("open destination: %w", err)
	}
	defer f.Close()

	total := resp.ContentLength
	if total > 0 && existing > 0 {
		total += existing
	} else if total < 0 {
		total = -1
	} else if existing == 0 {
		// total already ContentLength
	}

	chunk := opts.ChunkSize
	if chunk < 1 {
		chunk = 1 << 20
	}

	buf := make([]byte, chunk)
	downloaded := existing
	reader := io.Reader(resp.Body)

	for {
		n, readErr := reader.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				return downloaded, resumed, fmt.Errorf("write: %w", werr)
			}
			downloaded += int64(n)
			if opts.Progress != nil {
				opts.Progress(Progress{
					Downloaded: downloaded,
					Total:      total,
					Filename:   filepath.Base(dest),
				})
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return downloaded, resumed, fmt.Errorf("read: %w", readErr)
		}
		if err := ctx.Err(); err != nil {
			return downloaded, resumed, err
		}
	}

	return downloaded, resumed, nil
}

func selectFormat(info media.Info, formatID string) (*media.Format, error) {
	if formatID != "" {
		for i := range info.Formats {
			if info.Formats[i].ID == formatID {
				return &info.Formats[i], nil
			}
		}
		return nil, fmt.Errorf("format %q not found", formatID)
	}
	return info.BestFormat()
}

func mergeHeaders(parts ...map[string]string) map[string]string {
	out := map[string]string{}
	for _, p := range parts {
		for k, v := range p {
			out[k] = v
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
