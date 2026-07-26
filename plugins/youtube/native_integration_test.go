package youtube_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/yuzzothecreator/zutu-engine/plugins/youtube"
)

func TestNativeInnerTubeIntegration(t *testing.T) {
	if os.Getenv("ZUTU_NET_TEST") == "" {
		t.Skip("set ZUTU_NET_TEST=1 to run live YouTube InnerTube test")
	}

	e := youtube.New()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	info, err := e.Extract(ctx, "https://www.youtube.com/watch?v=jNQXAC9IVRw")
	if err != nil {
		t.Fatal(err)
	}
	if info.Title == "" {
		t.Fatal("expected title")
	}
	if len(info.Formats) == 0 {
		t.Fatal("expected downloadable formats from native InnerTube")
	}
	if info.Extras["source"] != "innertube" && info.Extras["source"] != "yt-dlp" {
		t.Fatalf("unexpected source=%v", info.Extras)
	}
	t.Logf("title=%q formats=%d source=%s client=%s", info.Title, len(info.Formats), info.Extras["source"], info.Extras["client"])
}
