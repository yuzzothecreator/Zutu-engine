package media_test

import (
	"testing"

	"github.com/yuzzothecreator/zutu-engine/core/media"
)

func TestSelectFormatByHeightAndID(t *testing.T) {
	t.Parallel()

	info := &media.Info{
		Formats: []media.Format{
			{ID: "18", URL: "http://x/18", HasVideo: true, HasAudio: true, Width: 640, Height: 360, Ext: "mp4"},
			{ID: "22", URL: "http://x/22", HasVideo: true, HasAudio: true, Width: 1280, Height: 720, Ext: "mp4"},
			{ID: "137", URL: "http://x/137", HasVideo: true, HasAudio: false, Width: 1920, Height: 1080, Ext: "mp4"},
			{ID: "140", URL: "http://x/140", HasVideo: false, HasAudio: true, Ext: "m4a", Bitrate: 128},
		},
	}

	f, err := info.SelectFormat("22")
	if err != nil || f.ID != "22" {
		t.Fatalf("id select: %+v %v", f, err)
	}

	f, err = info.SelectFormat("720p")
	if err != nil || f.ID != "22" {
		t.Fatalf("720p: %+v %v", f, err)
	}

	f, err = info.SelectFormat("360")
	if err != nil || f.Height != 360 {
		t.Fatalf("360: %+v %v", f, err)
	}

	f, err = info.SelectFormat("best")
	if err != nil || f.ID != "22" { // muxed preferred over 1080 video-only
		t.Fatalf("best: %+v %v", f, err)
	}

	f, err = info.SelectFormat("worst")
	if err != nil {
		t.Fatal(err)
	}
	if f.ID != "18" && f.ID != "140" {
		// worst prefers muxed penalty path; 18 is lowest muxed video
		if f.Height > 360 && f.HasVideo {
			t.Fatalf("unexpected worst=%+v", f)
		}
	}
}
