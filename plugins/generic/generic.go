// Package generic implements an extractor for direct media URLs.
package generic

import (
	"context"
	"fmt"
	"mime"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/yuzzothecreator/zutu-engine/core/extractor"
	"github.com/yuzzothecreator/zutu-engine/core/media"
	"github.com/yuzzothecreator/zutu-engine/pkg/utils"
)

func init() {
	extractor.MustRegister(New())
}

// Extractor handles direct http(s) media file links.
type Extractor struct {
	client *http.Client
}

// New returns a generic direct-media extractor.
func New() *Extractor {
	return &Extractor{
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

// Name implements extractor.Extractor.
func (e *Extractor) Name() string { return "generic" }

// Supports accepts any valid http(s) URL (fallback plugin — register last).
func (e *Extractor) Supports(raw string) bool {
	_, err := utils.ValidateURL(raw)
	return err == nil
}

// Extract probes the URL with HEAD/GET and builds media.Info.
func (e *Extractor) Extract(ctx context.Context, raw string) (*media.Info, error) {
	u, err := utils.ValidateURL(raw)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodHead, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "ZutuEngine/0.1")

	resp, err := e.client.Do(req)
	if err != nil || resp.StatusCode >= 400 || resp.Header.Get("Content-Type") == "" {
		if resp != nil {
			resp.Body.Close()
		}
		// Fallback to ranged GET for servers that reject HEAD.
		req, err = http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", "ZutuEngine/0.1")
		req.Header.Set("Range", "bytes=0-0")
		resp, err = e.client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("probe url: %w", err)
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("remote returned %s", resp.Status)
	}

	ct := resp.Header.Get("Content-Type")
	ct = strings.TrimSpace(strings.Split(ct, ";")[0])
	ext := utils.ExtensionForMIME(ct)
	if ext == "" {
		ext = path.Ext(u.Path)
	}

	kind := media.KindUnknown
	hasVideo, hasAudio := false, false
	switch {
	case strings.HasPrefix(ct, "video/"):
		kind = media.KindVideo
		hasVideo, hasAudio = true, true
	case strings.HasPrefix(ct, "audio/"):
		kind = media.KindAudio
		hasAudio = true
	case strings.HasPrefix(ct, "image/"):
		kind = media.KindImage
	default:
		// Still allow download of unknown binary if URL looks like media.
		if ext != "" {
			kind = guessKind(ext)
			hasVideo = kind == media.KindVideo
			hasAudio = kind == media.KindAudio || kind == media.KindVideo
		}
	}

	title := path.Base(u.Path)
	if title == "" || title == "/" || title == "." {
		title = "media"
	}
	if ext == "" {
		if exts, _ := mime.ExtensionsByType(ct); len(exts) > 0 {
			ext = exts[0]
		}
	}

	var size int64
	if resp.ContentLength > 0 {
		size = resp.ContentLength
	}

	info := &media.Info{
		URL:        u.String(),
		WebpageURL: u.String(),
		Title:      utils.SafeFilename(title),
		Kind:       kind,
		Extractor:  e.Name(),
		Formats: []media.Format{{
			ID:       "0",
			URL:      u.String(),
			Ext:      strings.TrimPrefix(ext, "."),
			MIMEType: ct,
			Filesize: size,
			HasVideo: hasVideo,
			HasAudio: hasAudio,
			Quality:  "source",
		}},
	}
	return info, nil
}

func guessKind(ext string) media.Kind {
	ext = strings.ToLower(strings.TrimPrefix(ext, "."))
	switch ext {
	case "mp4", "webm", "mkv", "mov", "avi", "m4v":
		return media.KindVideo
	case "mp3", "m4a", "aac", "ogg", "opus", "flac", "wav":
		return media.KindAudio
	case "jpg", "jpeg", "png", "webp", "gif":
		return media.KindImage
	default:
		return media.KindUnknown
	}
}
