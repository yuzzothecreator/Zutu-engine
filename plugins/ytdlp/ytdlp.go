// Package ytdlp provides a secure optional integration with the yt-dlp CLI.
package ytdlp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/yuzzothecreator/zutu-engine/core/media"
)

// Available reports whether yt-dlp is on PATH.
func Available(ctx context.Context) bool {
	cmd := exec.CommandContext(ctx, "yt-dlp", "--version")
	return cmd.Run() == nil
}

// Extract runs yt-dlp -J to obtain media metadata and formats.
// Arguments are passed as an argv array (no shell).
func Extract(ctx context.Context, rawURL string) (*media.Info, error) {
	args := []string{
		"--no-playlist",
		"--no-warnings",
		"--dump-single-json",
		"--no-download",
		rawURL,
	}
	cmd := exec.CommandContext(ctx, "yt-dlp", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("yt-dlp: %s", msg)
	}

	var raw map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &raw); err != nil {
		return nil, fmt.Errorf("parse yt-dlp json: %w", err)
	}
	return mapInfo(raw)
}

func mapInfo(raw map[string]any) (*media.Info, error) {
	info := &media.Info{
		ID:          asString(raw["id"]),
		URL:         asString(raw["url"]),
		WebpageURL:  firstNonEmpty(asString(raw["webpage_url"]), asString(raw["original_url"])),
		Title:       firstNonEmpty(asString(raw["title"]), "untitled"),
		Author:      firstNonEmpty(asString(raw["uploader"]), asString(raw["channel"]), asString(raw["creator"])),
		Description: asString(raw["description"]),
		Thumbnail:   asString(raw["thumbnail"]),
		Extractor:   asString(raw["extractor_key"]),
		Kind:        media.KindVideo,
		Extras:      map[string]string{},
	}

	if d, ok := asFloat(raw["duration"]); ok {
		info.Duration = time.Duration(d * float64(time.Second))
	}

	formats, _ := raw["formats"].([]any)
	for _, item := range formats {
		fm, ok := item.(map[string]any)
		if !ok {
			continue
		}
		u := asString(fm["url"])
		if u == "" {
			continue
		}
		f := media.Format{
			ID:         asString(fm["format_id"]),
			URL:        u,
			Ext:        asString(fm["ext"]),
			Quality:    asString(fm["format_note"]),
			Resolution: asString(fm["resolution"]),
			VCodec:     asString(fm["vcodec"]),
			ACodec:     asString(fm["acodec"]),
		}
		if headers, ok := fm["http_headers"].(map[string]any); ok {
			f.Headers = map[string]string{}
			for k, v := range headers {
				if s, ok := v.(string); ok {
					f.Headers[k] = s
				}
			}
		}
		if v, ok := asFloat(fm["fps"]); ok {
			f.FPS = v
		}
		if v, ok := asInt(fm["width"]); ok {
			f.Width = v
		}
		if v, ok := asInt(fm["height"]); ok {
			f.Height = v
		}
		if v, ok := asInt64(fm["filesize"]); ok {
			f.Filesize = v
		} else if v, ok := asInt64(fm["filesize_approx"]); ok {
			f.Filesize = v
		}
		if v, ok := asInt(fm["tbr"]); ok {
			f.Bitrate = v
		}
		f.HasVideo = f.VCodec != "" && f.VCodec != "none"
		f.HasAudio = f.ACodec != "" && f.ACodec != "none"
		if f.Width > 0 && f.Height > 0 && f.Resolution == "" {
			f.Resolution = fmt.Sprintf("%dx%d", f.Width, f.Height)
		}
		info.Formats = append(info.Formats, f)
	}

	// Prefer direct url as a synthetic format when formats list is empty.
	if len(info.Formats) == 0 && info.URL != "" {
		info.Formats = append(info.Formats, media.Format{
			ID:       "0",
			URL:      info.URL,
			Ext:      asString(raw["ext"]),
			HasVideo: true,
			HasAudio: true,
		})
	}

	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("no downloadable formats returned by yt-dlp")
	}

	// Infer kind from formats.
	onlyAudio := true
	for _, f := range info.Formats {
		if f.HasVideo {
			onlyAudio = false
			break
		}
	}
	if onlyAudio {
		info.Kind = media.KindAudio
	}
	return info, nil
}

func asString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case json.Number:
		return t.String()
	default:
		return ""
	}
}

func asFloat(v any) (float64, bool) {
	switch t := v.(type) {
	case float64:
		return t, true
	case json.Number:
		f, err := t.Float64()
		return f, err == nil
	case string:
		f, err := strconv.ParseFloat(t, 64)
		return f, err == nil
	default:
		return 0, false
	}
}

func asInt(v any) (int, bool) {
	f, ok := asFloat(v)
	if !ok {
		return 0, false
	}
	return int(f), true
}

func asInt64(v any) (int64, bool) {
	f, ok := asFloat(v)
	if !ok {
		return 0, false
	}
	return int64(f), true
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
