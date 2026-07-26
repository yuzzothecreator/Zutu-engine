package media_test

import (
	"testing"

	"github.com/yuzzothecreator/zutu-engine/core/media"
)

func TestBestAndAudioFormat(t *testing.T) {
	t.Parallel()

	info := &media.Info{
		Formats: []media.Format{
			{ID: "a", URL: "http://x/a", HasAudio: true, HasVideo: false, Bitrate: 128},
			{ID: "v", URL: "http://x/v", HasAudio: true, HasVideo: true, Width: 1920, Height: 1080, Bitrate: 4000},
			{ID: "bad", URL: "", HasAudio: true, HasVideo: true},
		},
	}

	best, err := info.BestFormat()
	if err != nil || best.ID != "v" {
		t.Fatalf("best=%v err=%v", best, err)
	}

	// Muxed should beat higher-res video-only.
	info2 := &media.Info{
		Formats: []media.Format{
			{ID: "vo", URL: "http://x/vo", HasAudio: false, HasVideo: true, Width: 3840, Height: 2160, Bitrate: 8000},
			{ID: "mux", URL: "http://x/mux", HasAudio: true, HasVideo: true, Width: 1280, Height: 720, Bitrate: 2500},
		},
	}
	best, err = info2.BestFormat()
	if err != nil || best.ID != "mux" {
		t.Fatalf("expected muxed format, got=%v err=%v", best, err)
	}

	audio, err := info.AudioFormat()
	if err != nil || audio.ID != "a" {
		t.Fatalf("audio=%v err=%v", audio, err)
	}
}
