// Package tiktok implements a TikTok extractor with native page JSON parsing.
package tiktok

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/yuzzothecreator/zutu-engine/core/extractor"
	"github.com/yuzzothecreator/zutu-engine/core/media"
	"github.com/yuzzothecreator/zutu-engine/pkg/utils"
	"github.com/yuzzothecreator/zutu-engine/plugins/ytdlp"
)

func init() {
	extractor.MustRegister(New())
}

// Extractor extracts TikTok media metadata and streams.
type Extractor struct {
	client *http.Client
}

// New returns a TikTok extractor.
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
func (e *Extractor) Name() string { return "tiktok" }

// Supports reports whether url looks like TikTok.
func (e *Extractor) Supports(raw string) bool {
	u, err := utils.ValidateURL(raw)
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "tiktok.com" ||
		strings.HasSuffix(host, ".tiktok.com") ||
		host == "vm.tiktok.com" ||
		host == "vt.tiktok.com"
}

// Extract prefers native page JSON, then yt-dlp, then oEmbed.
func (e *Extractor) Extract(ctx context.Context, raw string) (*media.Info, error) {
	u, err := utils.ValidateURL(raw)
	if err != nil {
		return nil, err
	}
	if !e.Supports(u.String()) {
		return nil, fmt.Errorf("not a tiktok url")
	}

	if info, err := e.extractNative(ctx, u.String()); err == nil && len(info.Formats) > 0 {
		return info, nil
	}

	if ytdlp.Available(ctx) {
		if info, err := ytdlp.Extract(ctx, u.String()); err == nil {
			info.Extractor = e.Name()
			if info.Extras == nil {
				info.Extras = map[string]string{}
			}
			info.Extras["source"] = "yt-dlp"
			return info, nil
		}
	}

	return e.oembed(ctx, u.String())
}

type oembedResp struct {
	Title        string `json:"title"`
	AuthorName   string `json:"author_name"`
	ThumbnailURL string `json:"thumbnail_url"`
}

func (e *Extractor) oembed(ctx context.Context, raw string) (*media.Info, error) {
	endpoint := "https://www.tiktok.com/oembed?url=" + url.QueryEscape(raw)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", browserUA)
	resp, err := e.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("tiktok extraction failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tiktok extraction failed (oembed %s)", resp.Status)
	}

	var oe oembedResp
	if err := json.NewDecoder(resp.Body).Decode(&oe); err != nil {
		return nil, err
	}
	title := oe.Title
	if title == "" {
		title = "tiktok-media"
	}
	return &media.Info{
		URL:        raw,
		WebpageURL: raw,
		Title:      title,
		Author:     oe.AuthorName,
		Thumbnail:  oe.ThumbnailURL,
		Kind:       media.KindVideo,
		Extractor:  e.Name(),
		Extras: map[string]string{
			"source": "oembed",
			"note":   "metadata only; stream URLs unavailable",
		},
	}, nil
}
