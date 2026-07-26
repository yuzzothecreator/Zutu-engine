// Package youtube implements a YouTube extractor plugin.
package youtube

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

var (
	hostRe = regexp.MustCompile(`(?i)(^|\.)youtube\.com$|(^|\.)youtu\.be$|(^|\.)youtube-nocookie\.com$`)
	idRe   = regexp.MustCompile(`(?i)(?:v=|/shorts/|/embed/|/live/|youtu\.be/)([A-Za-z0-9_-]{6,})`)
)

func init() {
	extractor.MustRegister(New())
}

// Extractor extracts YouTube media metadata.
type Extractor struct {
	client *http.Client
}

// New returns a YouTube extractor.
func New() *Extractor {
	return &Extractor{client: &http.Client{Timeout: 30 * time.Second}}
}

// Name implements extractor.Extractor.
func (e *Extractor) Name() string { return "youtube" }

// Supports reports whether url looks like YouTube.
func (e *Extractor) Supports(raw string) bool {
	u, err := utils.ValidateURL(raw)
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return hostRe.MatchString(host)
}

// Extract prefers yt-dlp when available; otherwise uses oEmbed metadata.
func (e *Extractor) Extract(ctx context.Context, raw string) (*media.Info, error) {
	u, err := utils.ValidateURL(raw)
	if err != nil {
		return nil, err
	}
	if !e.Supports(u.String()) {
		return nil, fmt.Errorf("not a youtube url")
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
	ProviderName string `json:"provider_name"`
}

func (e *Extractor) oembed(ctx context.Context, raw string) (*media.Info, error) {
	endpoint := "https://www.youtube.com/oembed?format=json&url=" + url.QueryEscape(raw)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := e.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("youtube oembed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("youtube oembed: status %s (install yt-dlp for full extraction)", resp.Status)
	}

	var oe oembedResp
	if err := json.NewDecoder(resp.Body).Decode(&oe); err != nil {
		return nil, fmt.Errorf("decode oembed: %w", err)
	}

	id := ""
	if m := idRe.FindStringSubmatch(raw); len(m) > 1 {
		id = m[1]
	}

	return &media.Info{
		ID:         id,
		URL:        raw,
		WebpageURL: raw,
		Title:      oe.Title,
		Author:     oe.AuthorName,
		Thumbnail:  oe.ThumbnailURL,
		Kind:       media.KindVideo,
		Extractor:  e.Name(),
		Formats:    nil,
		Extras: map[string]string{
			"note": "metadata via oEmbed; install yt-dlp for downloadable formats",
		},
	}, nil
}
