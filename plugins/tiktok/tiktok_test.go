package tiktok_test

import (
	"testing"

	"github.com/yuzzothecreator/zutu-engine/plugins/tiktok"
)

func TestSupports(t *testing.T) {
	t.Parallel()
	e := tiktok.New()
	cases := map[string]bool{
		"https://www.tiktok.com/@user/video/1234567890123456789": true,
		"https://vm.tiktok.com/ZMabcdef/":                        true,
		"https://vt.tiktok.com/ZMabcdef/":                        true,
		"https://example.com/video/1":                            false,
	}
	for u, want := range cases {
		if got := e.Supports(u); got != want {
			t.Fatalf("%s: got %v want %v", u, got, want)
		}
	}
}

func TestParseUniversalData(t *testing.T) {
	t.Parallel()
	html := `
<html><head>
<meta property="og:title" content="cool dance" />
<meta property="og:image" content="https://cdn.tiktok.com/cover.jpg" />
<script id="__UNIVERSAL_DATA_FOR_REHYDRATION__" type="application/json">
{"__DEFAULT_SCOPE__":{"webapp.video-detail":{"itemInfo":{"itemStruct":{
  "id":"1234567890123456789",
  "desc":"cool dance #fyp",
  "author":{"uniqueId":"creator"},
  "video":{
    "cover":"https://cdn.tiktok.com/cover.jpg",
    "duration":12,
    "width":576,
    "height":1024,
    "playAddr":"https://cdn.tiktok.com/play.mp4",
    "downloadAddr":"https://cdn.tiktok.com/dl.mp4",
    "bitrateInfo":[{"Bitrate":1200000,"PlayAddr":{"Width":576,"Height":1024,"UrlList":["https://cdn.tiktok.com/br.mp4"]}}]
  }
}}}}}
</script>
</head></html>`

	info, err := tiktok.ParseHTMLForTest(html, "https://www.tiktok.com/@creator/video/1234567890123456789")
	if err != nil {
		t.Fatal(err)
	}
	if info.Author != "creator" {
		t.Fatalf("author=%s", info.Author)
	}
	if info.ID != "1234567890123456789" {
		t.Fatalf("id=%s", info.ID)
	}
	if len(info.Formats) < 2 {
		t.Fatalf("formats=%d", len(info.Formats))
	}
	hasPlay := false
	for _, f := range info.Formats {
		if f.URL == "https://cdn.tiktok.com/play.mp4" {
			hasPlay = true
		}
	}
	if !hasPlay {
		t.Fatalf("missing playAddr: %+v", info.Formats)
	}
}
