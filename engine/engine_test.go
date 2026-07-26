package engine_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/yuzzothecreator/zutu-engine/core/extractor"
	"github.com/yuzzothecreator/zutu-engine/core/media"
	"github.com/yuzzothecreator/zutu-engine/engine"
	"github.com/yuzzothecreator/zutu-engine/pkg/config"
)

func TestEngineLifecycle(t *testing.T) {
	t.Parallel()

	eng, err := engine.New(engine.WithConfig(config.Default()), engine.WithOutputDir(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	if eng.State() != engine.StateCreated {
		t.Fatalf("state=%s", eng.State())
	}
	if err := eng.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if eng.State() != engine.StateRunning {
		t.Fatalf("state=%s", eng.State())
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := eng.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	if eng.State() != engine.StateStopped {
		t.Fatalf("state=%s", eng.State())
	}
	if _, err := eng.Analyze(context.Background(), "https://example.com/a.mp4"); err == nil {
		t.Fatal("expected error on stopped engine")
	}
}

func TestEngineAnalyzeDownload(t *testing.T) {
	t.Parallel()

	payload := []byte("zutu-test-bytes")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "video/mp4")
		w.Header().Set("Content-Length", "15")
		if r.Method == http.MethodGet && r.Header.Get("Range") == "" {
			_, _ = w.Write(payload)
		}
	}))
	defer srv.Close()

	reg := extractor.NewRegistry()
	_ = reg.Register(extractor.FuncExtractor{
		PluginName: "test",
		Match:      func(url string) bool { return true },
		Run: func(ctx context.Context, url string) (*media.Info, error) {
			return &media.Info{
				Title: "unit",
				URL:   url,
				Kind:  media.KindVideo,
				Formats: []media.Format{{
					ID: "0", URL: srv.URL, Ext: "mp4", HasVideo: true, HasAudio: true,
				}},
			}, nil
		},
	})

	cfg := config.Default()
	cfg.OutputDir = t.TempDir()
	cfg.AllowOverwrite = true
	cfg.Timeout = 30 * time.Second

	eng, err := engine.New(engine.WithConfig(cfg), engine.WithRegistry(reg))
	if err != nil {
		t.Fatal(err)
	}
	_ = eng.Start(context.Background())

	info, err := eng.Analyze(context.Background(), srv.URL+"/clip.mp4")
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "unit" {
		t.Fatalf("title=%s", info.Title)
	}

	res, err := eng.Download(context.Background(), info)
	if err != nil {
		t.Fatal(err)
	}
	if res.Bytes == 0 {
		t.Fatal("expected downloaded bytes")
	}
}
