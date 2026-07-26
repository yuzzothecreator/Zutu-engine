// Package media defines shared media domain models used across Zutu Engine.
package media

import (
	"fmt"
	"time"
)

// Kind classifies the primary content type of a media item.
type Kind string

const (
	KindUnknown Kind = "unknown"
	KindVideo   Kind = "video"
	KindAudio   Kind = "audio"
	KindImage   Kind = "image"
)

// Format describes a single downloadable representation of media.
type Format struct {
	ID         string            `json:"id"`
	URL        string            `json:"url"`
	Ext        string            `json:"ext,omitempty"`
	MIMEType   string            `json:"mime_type,omitempty"`
	Quality    string            `json:"quality,omitempty"`
	Resolution string            `json:"resolution,omitempty"`
	Bitrate    int               `json:"bitrate,omitempty"`
	FPS        float64           `json:"fps,omitempty"`
	Width      int               `json:"width,omitempty"`
	Height     int               `json:"height,omitempty"`
	Filesize   int64             `json:"filesize,omitempty"`
	VCodec     string            `json:"vcodec,omitempty"`
	ACodec     string            `json:"acodec,omitempty"`
	HasVideo   bool              `json:"has_video"`
	HasAudio   bool              `json:"has_audio"`
	Headers    map[string]string `json:"headers,omitempty"`
}

// String returns a compact human-readable format summary.
func (f Format) String() string {
	parts := f.ID
	if f.Resolution != "" {
		parts += " " + f.Resolution
	} else if f.Quality != "" {
		parts += " " + f.Quality
	}
	if f.Ext != "" {
		parts += " ." + stringsTrimDot(f.Ext)
	}
	if f.Filesize > 0 {
		parts += fmt.Sprintf(" (%s)", humanBytes(f.Filesize))
	}
	return parts
}

func stringsTrimDot(ext string) string {
	if len(ext) > 0 && ext[0] == '.' {
		return ext[1:]
	}
	return ext
}

func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}

// Info holds analyzed metadata for a media resource.
type Info struct {
	ID          string            `json:"id,omitempty"`
	URL         string            `json:"url"`
	WebpageURL  string            `json:"webpage_url,omitempty"`
	Title       string            `json:"title"`
	Author      string            `json:"author,omitempty"`
	Description string            `json:"description,omitempty"`
	Thumbnail   string            `json:"thumbnail,omitempty"`
	Duration    time.Duration     `json:"duration,omitempty"`
	Kind        Kind              `json:"kind"`
	Extractor   string            `json:"extractor,omitempty"`
	Formats     []Format          `json:"formats,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
	Extras      map[string]string `json:"extras,omitempty"`
}

// BestFormat selects a preferred downloadable format.
// Preference: video+audio combined > highest resolution video > audio-only.
func (m *Info) BestFormat() (*Format, error) {
	if m == nil || len(m.Formats) == 0 {
		return nil, fmt.Errorf("no formats available")
	}

	var best *Format
	score := func(f *Format) int {
		s := 0
		// Strongly prefer progressive (muxed) streams — the engine downloads a
		// single file and does not merge adaptive video+audio tracks yet.
		if f.HasVideo && f.HasAudio {
			s += 50_000_000
		}
		if f.HasVideo {
			s += 1000
		}
		if f.HasAudio {
			s += 500
		}
		s += f.Width * f.Height
		s += f.Bitrate
		return s
	}

	for i := range m.Formats {
		f := &m.Formats[i]
		if f.URL == "" {
			continue
		}
		if best == nil || score(f) > score(best) {
			best = f
		}
	}
	if best == nil {
		return nil, fmt.Errorf("no downloadable formats found")
	}
	return best, nil
}

// AudioFormat returns the best audio-capable format, preferring audio-only.
func (m *Info) AudioFormat() (*Format, error) {
	if m == nil || len(m.Formats) == 0 {
		return nil, fmt.Errorf("no formats available")
	}

	score := func(f *Format) int {
		s := f.Bitrate
		if f.IsAudioOnly() {
			s += 100000
		}
		return s
	}

	var best *Format
	for i := range m.Formats {
		f := &m.Formats[i]
		if !f.HasAudio || f.URL == "" {
			continue
		}
		if best == nil || score(f) > score(best) {
			best = f
		}
	}
	if best == nil {
		return nil, fmt.Errorf("no audio formats found")
	}
	return best, nil
}

// DurationSeconds returns duration as whole seconds for display.
func (m *Info) DurationSeconds() int64 {
	if m == nil {
		return 0
	}
	return int64(m.Duration / time.Second)
}
