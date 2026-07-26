// Package youtube implements a YouTube extractor plugin with native InnerTube support.
package youtube

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/yuzzothecreator/zutu-engine/core/extractor"
	"github.com/yuzzothecreator/zutu-engine/core/media"
	"github.com/yuzzothecreator/zutu-engine/pkg/utils"
	"github.com/yuzzothecreator/zutu-engine/plugins/ytdlp"
)

func init() {
	extractor.MustRegister(New())
}

// Extractor extracts YouTube media metadata and stream formats.
type Extractor struct {
	client *http.Client
}

// New returns a YouTube extractor.
func New() *Extractor {
	return &Extractor{
		client: &http.Client{
			Timeout: 45 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 10 {
					return fmt.Errorf("too many redirects")
				}
				return nil
			},
		},
	}
}

// Name implements extractor.Extractor.
func (e *Extractor) Name() string { return "youtube" }

// Supports reports whether url looks like YouTube.
func (e *Extractor) Supports(raw string) bool {
	return IsYouTubeHost(raw)
}

// Extract uses native InnerTube first, then yt-dlp, then oEmbed metadata.
func (e *Extractor) Extract(ctx context.Context, raw string) (*media.Info, error) {
	u, err := utils.ValidateURL(raw)
	if err != nil {
		return nil, err
	}
	if !e.Supports(u.String()) {
		return nil, fmt.Errorf("not a youtube url")
	}

	videoID, err := VideoID(u.String())
	if err != nil {
		return nil, err
	}
	watchURL := "https://www.youtube.com/watch?v=" + videoID

	if info, err := e.extractNative(ctx, watchURL, videoID); err == nil && len(info.Formats) > 0 {
		info.Extractor = e.Name()
		return info, nil
	}

	if ytdlp.Available(ctx) {
		if info, err := ytdlp.Extract(ctx, watchURL); err == nil {
			info.Extractor = e.Name()
			if info.Extras == nil {
				info.Extras = map[string]string{}
			}
			info.Extras["source"] = "yt-dlp"
			return info, nil
		}
	}

	info, err := e.oembed(ctx, watchURL, videoID)
	if err != nil {
		return nil, fmt.Errorf("youtube extraction failed for %s: %w", videoID, err)
	}
	return info, nil
}

type oembedResp struct {
	Title        string `json:"title"`
	AuthorName   string `json:"author_name"`
	ThumbnailURL string `json:"thumbnail_url"`
}

func (e *Extractor) oembed(ctx context.Context, raw, videoID string) (*media.Info, error) {
	endpoint := "https://www.youtube.com/oembed?format=json&url=" + url.QueryEscape(raw)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := e.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("oembed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("oembed status %s", resp.Status)
	}

	var oe oembedResp
	if err := json.NewDecoder(resp.Body).Decode(&oe); err != nil {
		return nil, fmt.Errorf("decode oembed: %w", err)
	}

	return &media.Info{
		ID:         videoID,
		URL:        raw,
		WebpageURL: raw,
		Title:      oe.Title,
		Author:     oe.AuthorName,
		Thumbnail:  oe.ThumbnailURL,
		Kind:       media.KindVideo,
		Extractor:  e.Name(),
		Formats:    nil,
		Extras: map[string]string{
			"source": "oembed",
			"note":   "metadata only; stream URLs unavailable",
		},
	}, nil
}
