package youtube_test

import (
	"testing"

	"github.com/yuzzothecreator/zutu-engine/plugins/youtube"
)

func TestYouTubeSupports(t *testing.T) {
	t.Parallel()
	e := youtube.New()
	cases := map[string]bool{
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ": true,
		"https://youtu.be/dQw4w9WgXcQ":                 true,
		"https://www.youtube.com/shorts/abc123xyz":    true,
		"https://example.com/watch?v=dQw4w9WgXcQ":     false,
		"not-a-url": false,
	}
	for u, want := range cases {
		if got := e.Supports(u); got != want {
			t.Fatalf("%s: got %v want %v", u, got, want)
		}
	}
}
