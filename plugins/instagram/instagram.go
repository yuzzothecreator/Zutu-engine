// Package instagram implements an Instagram extractor plugin.
package instagram

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/yuzzothecreator/zutu-engine/core/extractor"
	"github.com/yuzzothecreator/zutu-engine/core/media"
	"github.com/yuzzothecreator/zutu-engine/pkg/utils"
	"github.com/yuzzothecreator/zutu-engine/plugins/ytdlp"
)

var hostRe = regexp.MustCompile(`(?i)(^|\.)instagram\.com$`)

func init() {
	extractor.MustRegister(New())
}

// Extractor extracts Instagram media metadata.
type Extractor struct {
	client *http.Client
}

// New returns an Instagram extractor.
func New() *Extractor {
	return &Extractor{client: &http.Client{Timeout: 30 * time.Second}}
}

// Name implements extractor.Extractor.
func (e *Extractor) Name() string { return "instagram" }

// Supports reports whether url looks like Instagram.
func (e *Extractor) Supports(raw string) bool {
	u, err := utils.ValidateURL(raw)
	if err != nil {
		return false
	}
	return hostRe.MatchString(strings.ToLower(u.Hostname()))
}

// Extract prefers yt-dlp; falls back to oEmbed when available.
func (e *Extractor) Extract(ctx context.Context, raw string) (*media.Info, error) {
	u, err := utils.ValidateURL(raw)
	if err != nil {
		return nil, err
	}
	if !e.Supports(u.String()) {
		return nil, fmt.Errorf("not an instagram url")
	}

	if ytdlp.Available(ctx) {
		info, err := ytdlp.Extract(ctx, u.String())
		if err == nil {
			info.Extractor = e.Name()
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
	endpoint := "https://www.instagram.com/api/v1/oembed/?url=" + url.QueryEscape(raw)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "ZutuEngine/0.1")
	resp, err := e.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("instagram oembed: %w (install yt-dlp for full extraction)", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("instagram extraction requires yt-dlp (oembed status %s)", resp.Status)
	}

	var oe oembedResp
	if err := json.NewDecoder(resp.Body).Decode(&oe); err != nil {
		return nil, err
	}

	title := oe.Title
	if title == "" {
		title = "instagram-media"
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
			"note": "metadata via oEmbed; install yt-dlp for downloadable formats",
		},
	}, nil
}
