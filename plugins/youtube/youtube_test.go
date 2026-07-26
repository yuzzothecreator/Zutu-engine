package youtube

import "testing"

func TestVideoID(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ":        "dQw4w9WgXcQ",
		"https://youtu.be/dQw4w9WgXcQ":                        "dQw4w9WgXcQ",
		"https://www.youtube.com/shorts/dQw4w9WgXcQ":         "dQw4w9WgXcQ",
		"https://www.youtube.com/embed/dQw4w9WgXcQ":          "dQw4w9WgXcQ",
		"https://www.youtube.com/live/dQw4w9WgXcQ":           "dQw4w9WgXcQ",
		"https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ": "dQw4w9WgXcQ",
	}
	for raw, want := range cases {
		got, err := VideoID(raw)
		if err != nil {
			t.Fatalf("%s: %v", raw, err)
		}
		if got != want {
			t.Fatalf("%s: got %s want %s", raw, got, want)
		}
	}
	if _, err := VideoID("https://example.com/watch?v=dQw4w9WgXcQ"); err == nil {
		t.Fatal("expected error for non-youtube host")
	}
}

func TestYouTubeSupports(t *testing.T) {
	t.Parallel()
	e := New()
	cases := map[string]bool{
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ": true,
		"https://youtu.be/dQw4w9WgXcQ":                 true,
		"https://www.youtube.com/shorts/abc123xyzAA":  true,
		"https://example.com/watch?v=dQw4w9WgXcQ":     false,
		"not-a-url": false,
	}
	for u, want := range cases {
		if got := e.Supports(u); got != want {
			t.Fatalf("%s: got %v want %v", u, got, want)
		}
	}
}

func TestExtAndCodecHelpers(t *testing.T) {
	t.Parallel()
	if got := extFromMIME(`video/mp4; codecs="avc1.640028"`); got != "mp4" {
		t.Fatalf("ext=%s", got)
	}
	if got := codecFromMIME(`video/mp4; codecs="avc1.640028, mp4a.40.2"`, "video"); got != "avc1.640028" {
		t.Fatalf("vcodec=%s", got)
	}
	if got := codecFromMIME(`audio/mp4; codecs="mp4a.40.2"`, "audio"); got != "mp4a.40.2" {
		t.Fatalf("acodec=%s", got)
	}
}
