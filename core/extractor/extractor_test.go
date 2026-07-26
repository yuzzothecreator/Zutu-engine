package extractor_test

import (
	"context"
	"testing"

	"github.com/yuzzothecreator/zutu-engine/core/extractor"
	"github.com/yuzzothecreator/zutu-engine/core/media"
)

func TestRegistryRegisterAndFind(t *testing.T) {
	t.Parallel()

	reg := extractor.NewRegistry()
	yt := extractor.FuncExtractor{
		PluginName: "youtube",
		Match:      func(url string) bool { return url == "https://youtu.be/abc" },
		Run: func(ctx context.Context, url string) (*media.Info, error) {
			return &media.Info{Title: "demo", URL: url, Kind: media.KindVideo}, nil
		},
	}
	gen := extractor.FuncExtractor{
		PluginName: "generic",
		Match:      func(url string) bool { return true },
		Run: func(ctx context.Context, url string) (*media.Info, error) {
			return &media.Info{Title: "file", URL: url}, nil
		},
	}

	if err := reg.Register(yt); err != nil {
		t.Fatal(err)
	}
	if err := reg.Register(gen); err != nil {
		t.Fatal(err)
	}
	if err := reg.Register(yt); err == nil {
		t.Fatal("expected duplicate registration error")
	}

	e, err := reg.Find("https://youtu.be/abc")
	if err != nil {
		t.Fatal(err)
	}
	if e.Name() != "youtube" {
		t.Fatalf("want youtube, got %s", e.Name())
	}

	e, err = reg.Find("https://cdn.example/a.mp4")
	if err != nil {
		t.Fatal(err)
	}
	if e.Name() != "generic" {
		t.Fatalf("want generic fallback, got %s", e.Name())
	}

	info, err := reg.Extract(context.Background(), "https://youtu.be/abc")
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "demo" || info.Extractor != "youtube" {
		t.Fatalf("unexpected info: %+v", info)
	}
}

func TestRegistryEmpty(t *testing.T) {
	t.Parallel()
	reg := extractor.NewRegistry()
	if _, err := reg.Find("https://example.com"); err == nil {
		t.Fatal("expected no extractor error")
	}
}
