package tests

import (
	"testing"

	"github.com/yuzzothecreator/zutu-engine/core/extractor"
	"github.com/yuzzothecreator/zutu-engine/plugins/generic"
	"github.com/yuzzothecreator/zutu-engine/plugins/instagram"
	"github.com/yuzzothecreator/zutu-engine/plugins/tiktok"
	"github.com/yuzzothecreator/zutu-engine/plugins/youtube"
)

// TestPluginDetectionOrder ensures host plugins win over the generic fallback.
func TestPluginDetectionOrder(t *testing.T) {
	t.Parallel()

	reg := extractor.NewRegistry()
	for _, e := range []extractor.Extractor{
		youtube.New(),
		instagram.New(),
		tiktok.New(),
		generic.New(),
	} {
		if err := reg.Register(e); err != nil {
			t.Fatal(err)
		}
	}

	cases := []struct {
		url  string
		want string
	}{
		{"https://www.youtube.com/watch?v=dQw4w9WgXcQ", "youtube"},
		{"https://www.instagram.com/p/abc123/", "instagram"},
		{"https://www.tiktok.com/@user/video/123", "tiktok"},
		{"https://cdn.example.com/file.mp4", "generic"},
	}

	for _, tc := range cases {
		e, err := reg.Find(tc.url)
		if err != nil {
			t.Fatalf("%s: %v", tc.url, err)
		}
		if e.Name() != tc.want {
			t.Fatalf("%s: got %s want %s", tc.url, e.Name(), tc.want)
		}
	}
}
