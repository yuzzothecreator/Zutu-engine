package instagram_test

import (
	"testing"

	"github.com/yuzzothecreator/zutu-engine/plugins/instagram"
)

func TestShortcode(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"https://www.instagram.com/p/AbC123xyZ/":     "AbC123xyZ",
		"https://www.instagram.com/reel/AbC123xyZ/":  "AbC123xyZ",
		"https://www.instagram.com/tv/AbC123xyZ/":    "AbC123xyZ",
		"https://www.instagram.com/reels/AbC123xyZ/": "AbC123xyZ",
	}
	for raw, want := range cases {
		got, err := instagram.Shortcode(raw)
		if err != nil {
			t.Fatalf("%s: %v", raw, err)
		}
		if got != want {
			t.Fatalf("%s: got %s want %s", raw, got, want)
		}
	}
}

func TestSupports(t *testing.T) {
	t.Parallel()
	e := instagram.New()
	if !e.Supports("https://www.instagram.com/p/AbC123xyZ/") {
		t.Fatal("expected support")
	}
	if e.Supports("https://example.com/p/x") {
		t.Fatal("unexpected support")
	}
}

func TestParseEmbedHTML(t *testing.T) {
	t.Parallel()
	html := `
<html><head>
<meta property="og:title" content="Sample Reel by @creator" />
<meta property="og:image" content="https://cdn.instagram.com/thumb.jpg" />
<meta property="og:video" content="https://cdn.instagram.com/video.mp4" />
<meta property="og:type" content="video" />
<script type="application/ld+json">
{"@type":"VideoObject","name":"LD Title","contentUrl":"https://cdn.instagram.com/ld.mp4","thumbnailUrl":"https://cdn.instagram.com/t2.jpg"}
</script>
</head><body></body></html>`

	info, err := instagram.ParseHTMLForTest(html, "https://www.instagram.com/p/AbC123xyZ/", "AbC123xyZ")
	if err != nil {
		t.Fatal(err)
	}
	if info.Title == "" {
		t.Fatal("expected title")
	}
	if len(info.Formats) < 1 {
		t.Fatal("expected formats")
	}
	found := false
	for _, f := range info.Formats {
		if f.URL == "https://cdn.instagram.com/video.mp4" || f.URL == "https://cdn.instagram.com/ld.mp4" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected video url in formats: %+v", info.Formats)
	}
}
