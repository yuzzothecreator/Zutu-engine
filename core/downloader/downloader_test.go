package downloader_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yuzzothecreator/zutu-engine/core/downloader"
	"github.com/yuzzothecreator/zutu-engine/core/media"
)

func TestQueueWorkers(t *testing.T) {
	t.Parallel()

	q := downloader.NewQueue(2)
	if q.Workers() != 2 {
		t.Fatalf("workers=%d", q.Workers())
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	q.Start(ctx)

	var n atomic.Int32
	for i := 0; i < 5; i++ {
		if err := q.Submit(ctx, func(ctx context.Context) error {
			n.Add(1)
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(50 * time.Millisecond)
	q.Close()
	if n.Load() != 5 {
		t.Fatalf("got %d jobs", n.Load())
	}
}

func TestHTTPDownloadAndResume(t *testing.T) {
	t.Parallel()

	payload := []byte("hello-zutu-engine-media-bytes")
	var sawRange atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if rng := r.Header.Get("Range"); rng != "" {
			sawRange.Store(true)
			w.Header().Set("Content-Range", "bytes 5-28/29")
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write(payload[5:])
			return
		}
		w.Header().Set("Content-Length", "29")
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	dir := t.TempDir()
	dl := downloader.New(2)
	info := media.Info{
		Title: "sample",
		Formats: []media.Format{{
			ID: "0", URL: srv.URL, Ext: "bin", HasAudio: true,
		}},
	}

	res, err := dl.Download(context.Background(), info, downloader.Options{
		OutputDir:      dir,
		Filename:       "sample.bin",
		AllowOverwrite: true,
		MaxRetries:     1,
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(res.Path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != string(payload) {
		t.Fatalf("content mismatch: %q", data)
	}

	// Truncate and resume.
	partial := filepath.Join(dir, "sample.bin")
	if err := os.WriteFile(partial, payload[:5], 0o644); err != nil {
		t.Fatal(err)
	}
	res, err = dl.Download(context.Background(), info, downloader.Options{
		OutputDir:      dir,
		Filename:       "sample.bin",
		AllowOverwrite: true,
		MaxRetries:     1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !sawRange.Load() {
		t.Fatal("expected Range request on resume")
	}
	data, _ = os.ReadFile(res.Path)
	if string(data) != string(payload) {
		t.Fatalf("resumed content mismatch: %q", data)
	}
}
