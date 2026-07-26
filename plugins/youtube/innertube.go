package youtube

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/yuzzothecreator/zutu-engine/core/media"
)

// Public InnerTube API key used by youtube.com (not a secret).
const innertubeAPIKey = "AIzaSyAO_FJ2SlqU8Q4STEHLGCilw_Y9_11qcW8"

type innertubeClient struct {
	Name         string
	Version      string
	UserAgent    string
	APIKey       string
	ExtraContext map[string]any
}

var innertubeClients = []innertubeClient{
	{
		Name:      "ANDROID",
		Version:   "20.10.38",
		UserAgent: "com.google.android.youtube/20.10.38 (Linux; U; Android 14) gzip",
		APIKey:    "AIzaSyA8eiZmM1FaDVzZvbp9BJY3rNXiuF0Hz9A",
		ExtraContext: map[string]any{
			"androidSdkVersion": 34,
		},
	},
	{
		Name:      "IOS",
		Version:   "20.10.4",
		UserAgent: "com.google.ios.youtube/20.10.4 (iPhone16,2; U; CPU iOS 17_7 like Mac OS X;)",
		APIKey:    "AIzaSyB-63vPrdThhKuerbB2N_l7Kwwcxj6yUAc",
		ExtraContext: map[string]any{
			"deviceMake":  "Apple",
			"deviceModel": "iPhone16,2",
			"osName":      "iPhone",
			"osVersion":   "17.7.2",
		},
	},
	{
		Name:      "WEB",
		Version:   "2.20250312.00.00",
		UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
		APIKey:    innertubeAPIKey,
	},
}

type playerResponse struct {
	PlayabilityStatus struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	} `json:"playabilityStatus"`
	VideoDetails struct {
		VideoID          string   `json:"videoId"`
		Title            string   `json:"title"`
		Author           string   `json:"author"`
		ChannelID        string   `json:"channelId"`
		ShortDescription string   `json:"shortDescription"`
		LengthSeconds    string   `json:"lengthSeconds"`
		ViewCount        string   `json:"viewCount"`
		Thumbnail        struct {
			Thumbnails []struct {
				URL    string `json:"url"`
				Width  int    `json:"width"`
				Height int    `json:"height"`
			} `json:"thumbnails"`
		} `json:"thumbnail"`
	} `json:"videoDetails"`
	StreamingData struct {
		ExpiresInSeconds string         `json:"expiresInSeconds"`
		Formats          []streamFormat `json:"formats"`
		AdaptiveFormats  []streamFormat `json:"adaptiveFormats"`
	} `json:"streamingData"`
	Microformat struct {
		PlayerMicroformatRenderer struct {
			OwnerChannelName string `json:"ownerChannelName"`
			Description      struct {
				SimpleText string `json:"simpleText"`
			} `json:"description"`
		} `json:"playerMicroformatRenderer"`
	} `json:"microformat"`
}

type streamFormat struct {
	Itag             int    `json:"itag"`
	URL              string `json:"url"`
	MimeType         string `json:"mimeType"`
	Bitrate          int    `json:"bitrate"`
	Width            int    `json:"width"`
	Height           int    `json:"height"`
	FPS              int    `json:"fps"`
	Quality          string `json:"quality"`
	QualityLabel     string `json:"qualityLabel"`
	ContentLength    string `json:"contentLength"`
	AudioQuality     string `json:"audioQuality"`
	AudioSampleRate  string `json:"audioSampleRate"`
	ApproxDurationMs string `json:"approxDurationMs"`
	AudioChannels    int    `json:"audioChannels"`
	SignatureCipher  string `json:"signatureCipher"`
	Cipher           string `json:"cipher"`
}

// extractNative resolves formats via YouTube InnerTube player API (no yt-dlp).
func (e *Extractor) extractNative(ctx context.Context, webpageURL, videoID string) (*media.Info, error) {
	var lastErr error
	for _, c := range innertubeClients {
		info, err := e.player(ctx, webpageURL, videoID, c)
		if err != nil {
			lastErr = err
			continue
		}
		if len(info.Formats) == 0 {
			lastErr = fmt.Errorf("%s client returned no direct urls", c.Name)
			continue
		}
		info.Extras["client"] = c.Name
		info.Extras["source"] = "innertube"
		return info, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("all innertube clients failed")
	}
	return nil, lastErr
}

func (e *Extractor) player(ctx context.Context, webpageURL, videoID string, c innertubeClient) (*media.Info, error) {
	clientObj := map[string]any{
		"clientName":       c.Name,
		"clientVersion":    c.Version,
		"hl":               "en",
		"gl":               "US",
		"userAgent":        c.UserAgent,
		"originalUrl":      webpageURL,
		"platform":         "MOBILE",
		"clientFormFactor": "UNKNOWN_FORM_FACTOR",
	}
	for k, v := range c.ExtraContext {
		clientObj[k] = v
	}

	body := map[string]any{
		"context": map[string]any{
			"client": clientObj,
		},
		"videoId":        videoID,
		"contentCheckOk": true,
		"racyCheckOk":    true,
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	endpoint := "https://www.youtube.com/youtubei/v1/player?prettyPrint=false"
	if c.APIKey != "" {
		endpoint += "&key=" + c.APIKey
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", c.UserAgent)
	req.Header.Set("X-Youtube-Client-Name", clientNameHeader(c.Name))
	req.Header.Set("X-Youtube-Client-Version", c.Version)
	req.Header.Set("Origin", "https://www.youtube.com")
	req.Header.Set("Referer", "https://www.youtube.com/watch?v="+videoID)

	resp, err := e.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("innertube %s: %w", c.Name, err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("innertube %s: status %s", c.Name, resp.Status)
	}

	var pr playerResponse
	if err := json.Unmarshal(data, &pr); err != nil {
		return nil, fmt.Errorf("decode player: %w", err)
	}

	status := strings.ToUpper(pr.PlayabilityStatus.Status)
	if status != "" && status != "OK" {
		reason := pr.PlayabilityStatus.Reason
		if reason == "" {
			reason = status
		}
		return nil, fmt.Errorf("video unavailable (%s): %s", c.Name, reason)
	}

	formats := make([]media.Format, 0, len(pr.StreamingData.Formats)+len(pr.StreamingData.AdaptiveFormats))
	formats = append(formats, mapStreamFormats(pr.StreamingData.Formats, false)...)
	formats = append(formats, mapStreamFormats(pr.StreamingData.AdaptiveFormats, true)...)
	if len(formats) == 0 {
		return nil, fmt.Errorf("no stream urls from %s (cipher-only formats skipped)", c.Name)
	}

	title := pr.VideoDetails.Title
	if title == "" {
		title = videoID
	}
	author := pr.VideoDetails.Author
	if author == "" {
		author = pr.Microformat.PlayerMicroformatRenderer.OwnerChannelName
	}

	var thumb string
	thumbs := pr.VideoDetails.Thumbnail.Thumbnails
	if n := len(thumbs); n > 0 {
		thumb = thumbs[n-1].URL
	}

	var duration time.Duration
	if secs, err := strconv.ParseInt(pr.VideoDetails.LengthSeconds, 10, 64); err == nil && secs > 0 {
		duration = time.Duration(secs) * time.Second
	}

	return &media.Info{
		ID:          videoID,
		URL:         webpageURL,
		WebpageURL:  webpageURL,
		Title:       title,
		Author:      author,
		Description: pr.VideoDetails.ShortDescription,
		Thumbnail:   thumb,
		Duration:    duration,
		Kind:        media.KindVideo,
		Extractor:   "youtube",
		Formats:     formats,
		Headers: map[string]string{
			"User-Agent": c.UserAgent,
			"Referer":    "https://www.youtube.com/",
			"Origin":     "https://www.youtube.com",
		},
		Extras: map[string]string{},
	}, nil
}

func mapStreamFormats(in []streamFormat, adaptive bool) []media.Format {
	out := make([]media.Format, 0, len(in))
	for _, sf := range in {
		streamURL := sf.URL
		if streamURL == "" {
			// signatureCipher requires JS deciphering; skip for native path.
			continue
		}

		mime := sf.MimeType
		ext := extFromMIME(mime)
		hasVideo := sf.Width > 0 || sf.Height > 0 || strings.Contains(mime, "video/")
		hasAudio := sf.AudioChannels > 0 || sf.AudioQuality != "" || strings.Contains(mime, "audio/")
		if !hasVideo && !hasAudio {
			hasVideo = strings.HasPrefix(mime, "video/")
			hasAudio = strings.HasPrefix(mime, "audio/")
		}
		// Progressive (non-adaptive) usually muxes both.
		if !adaptive && hasVideo {
			hasAudio = true
		}

		id := strconv.Itoa(sf.Itag)
		quality := sf.QualityLabel
		if quality == "" {
			quality = sf.Quality
		}
		if quality == "" && hasAudio && !hasVideo {
			quality = sf.AudioQuality
		}

		var size int64
		if sf.ContentLength != "" {
			size, _ = strconv.ParseInt(sf.ContentLength, 10, 64)
		}

		f := media.Format{
			ID:         id,
			URL:        streamURL,
			Ext:        ext,
			MIMEType:   strings.Split(mime, ";")[0],
			Quality:    quality,
			Bitrate:    sf.Bitrate / 1000,
			FPS:        float64(sf.FPS),
			Width:      sf.Width,
			Height:     sf.Height,
			Filesize:   size,
			HasVideo:   hasVideo,
			HasAudio:   hasAudio,
			VCodec:     codecFromMIME(mime, "video"),
			ACodec:     codecFromMIME(mime, "audio"),
			Resolution: "",
			Headers: map[string]string{
				"Referer": "https://www.youtube.com/",
			},
		}
		if f.Width > 0 && f.Height > 0 {
			f.Resolution = fmt.Sprintf("%dx%d", f.Width, f.Height)
		}
		if adaptive && hasVideo && !hasAudio {
			f.ACodec = "none"
		}
		if adaptive && hasAudio && !hasVideo {
			f.VCodec = "none"
		}
		out = append(out, f)
	}
	return out
}

func extFromMIME(mime string) string {
	mime = strings.ToLower(strings.Split(mime, ";")[0])
	switch {
	case strings.Contains(mime, "mp4"):
		return "mp4"
	case strings.Contains(mime, "webm"):
		return "webm"
	case strings.Contains(mime, "3gpp"):
		return "3gp"
	case strings.Contains(mime, "m4a"):
		return "m4a"
	default:
		return "mp4"
	}
}

func codecFromMIME(mime, kind string) string {
	// mime like: video/mp4; codecs="avc1.640028"
	lower := strings.ToLower(mime)
	idx := strings.Index(lower, "codecs=")
	if idx < 0 {
		return ""
	}
	rest := mime[idx+7:]
	rest = strings.Trim(rest, `"' `)
	parts := strings.Split(rest, ",")
	for _, p := range parts {
		p = strings.TrimSpace(strings.Trim(p, `"'`))
		pl := strings.ToLower(p)
		if kind == "video" && (strings.HasPrefix(pl, "avc") || strings.HasPrefix(pl, "vp") || strings.HasPrefix(pl, "av01") || strings.HasPrefix(pl, "hev") || strings.HasPrefix(pl, "hvc")) {
			return p
		}
		if kind == "audio" && (strings.HasPrefix(pl, "mp4a") || strings.HasPrefix(pl, "opus") || strings.HasPrefix(pl, "vorbis") || strings.HasPrefix(pl, "flac")) {
			return p
		}
	}
	return ""
}

func clientNameHeader(name string) string {
	switch name {
	case "WEB":
		return "1"
	case "ANDROID":
		return "3"
	case "IOS":
		return "5"
	default:
		return "1"
	}
}
