package instagram

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/yuzzothecreator/zutu-engine/core/media"
	"github.com/yuzzothecreator/zutu-engine/pkg/utils"
)

var (
	shortcodeRe = regexp.MustCompile(`(?i)/(?:p|reel|tv|reels)/([A-Za-z0-9_-]+)`)
	metaVideoRe = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:video(?::secure_url)?["'][^>]+content=["']([^"']+)["']`)
	metaTitleRe = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
	metaImageRe = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:image["'][^>]+content=["']([^"']+)["']`)
	metaDescRe  = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:description["'][^>]+content=["']([^"']+)["']`)
	metaTypeRe  = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:type["'][^>]+content=["']([^"']+)["']`)
	jsonLDRe    = regexp.MustCompile(`(?is)<script[^>]+type=["']application/ld\+json["'][^>]*>(.*?)</script>`)
	sharedData  = regexp.MustCompile(`(?s)window\._sharedData\s*=\s*(\{.*?\});</script>`)
	addDataRe   = regexp.MustCompile(`(?s)window\.__additionalDataLoaded\([^,]+,\s*(\{.*?)\);</script>`)
	videoURLRe  = regexp.MustCompile(`"video_url"\s*:\s*"([^"\\]+(?:\\.[^"\\]*)*)"`)
	displayURL  = regexp.MustCompile(`"display_url"\s*:\s*"([^"\\]+(?:\\.[^"\\]*)*)"`)
	usernameRe  = regexp.MustCompile(`"username"\s*:\s*"([^"]+)"`)
	browserUA   = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
)

// Shortcode extracts an Instagram post/reel shortcode from a URL.
func Shortcode(raw string) (string, error) {
	u, err := utils.ValidateURL(raw)
	if err != nil {
		return "", err
	}
	if m := shortcodeRe.FindStringSubmatch(u.Path); len(m) > 1 {
		return m[1], nil
	}
	return "", fmt.Errorf("could not extract instagram shortcode")
}

func (e *Extractor) extractNative(ctx context.Context, raw string) (*media.Info, error) {
	code, err := Shortcode(raw)
	if err != nil {
		return nil, err
	}

	candidates := []string{
		fmt.Sprintf("https://www.instagram.com/p/%s/embed/captioned/", code),
		fmt.Sprintf("https://www.instagram.com/reel/%s/embed/captioned/", code),
		fmt.Sprintf("https://www.instagram.com/p/%s/", code),
		fmt.Sprintf("https://www.instagram.com/reel/%s/", code),
		raw,
	}

	var lastErr error
	seen := map[string]bool{}
	for _, pageURL := range candidates {
		if seen[pageURL] {
			continue
		}
		seen[pageURL] = true

		body, finalURL, err := e.fetchHTML(ctx, pageURL)
		if err != nil {
			lastErr = err
			continue
		}
		info, err := parseInstagramHTML(body, finalURL, code)
		if err != nil {
			lastErr = err
			continue
		}
		if len(info.Formats) == 0 {
			lastErr = fmt.Errorf("no media urls in page")
			continue
		}
		info.Extractor = e.Name()
		if info.Extras == nil {
			info.Extras = map[string]string{}
		}
		info.Extras["source"] = "native"
		info.Extras["shortcode"] = code
		return info, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("native extraction failed")
	}
	return nil, lastErr
}

func (e *Extractor) fetchHTML(ctx context.Context, pageURL string) (string, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("User-Agent", browserUA)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Referer", "https://www.instagram.com/")

	resp, err := e.client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("status %s for %s", resp.Status, pageURL)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 6<<20))
	if err != nil {
		return "", "", err
	}
	final := pageURL
	if resp.Request != nil && resp.Request.URL != nil {
		final = resp.Request.URL.String()
	}
	return string(data), final, nil
}

func parseInstagramHTML(body, pageURL, code string) (*media.Info, error) {
	info := &media.Info{
		ID:         code,
		URL:        pageURL,
		WebpageURL: pageURL,
		Title:      "instagram-" + code,
		Kind:       media.KindVideo,
		Formats:    nil,
		Headers: map[string]string{
			"User-Agent": browserUA,
			"Referer":    "https://www.instagram.com/",
		},
		Extras: map[string]string{},
	}

	if m := metaTitleRe.FindStringSubmatch(body); len(m) > 1 {
		info.Title = html.UnescapeString(m[1])
	}
	if m := metaDescRe.FindStringSubmatch(body); len(m) > 1 {
		info.Description = html.UnescapeString(m[1])
	}
	if m := metaImageRe.FindStringSubmatch(body); len(m) > 1 {
		info.Thumbnail = html.UnescapeString(m[1])
	}
	if m := usernameRe.FindStringSubmatch(body); len(m) > 1 {
		info.Author = m[1]
	}

	// og:video
	for _, m := range metaVideoRe.FindAllStringSubmatch(body, -1) {
		if len(m) < 2 {
			continue
		}
		u := html.UnescapeString(m[1])
		if !isHTTPURL(u) {
			continue
		}
		info.Formats = append(info.Formats, media.Format{
			ID:       fmt.Sprintf("og-%d", len(info.Formats)),
			URL:      u,
			Ext:      "mp4",
			MIMEType: "video/mp4",
			Quality:  "source",
			HasVideo: true,
			HasAudio: true,
			Headers: map[string]string{
				"Referer":    "https://www.instagram.com/",
				"User-Agent": browserUA,
			},
		})
	}

	// JSON-LD VideoObject
	for _, m := range jsonLDRe.FindAllStringSubmatch(body, -1) {
		if len(m) < 2 {
			continue
		}
		var payload any
		if err := json.Unmarshal([]byte(m[1]), &payload); err != nil {
			continue
		}
		collectJSONLD(payload, info)
	}

	// Embedded GraphQL / shared data blobs
	for _, re := range []*regexp.Regexp{sharedData, addDataRe} {
		if m := re.FindStringSubmatch(body); len(m) > 1 {
			collectMediaURLsFromJSON(m[1], info)
		}
	}

	// Brute-force quoted video_url fields
	for _, m := range videoURLRe.FindAllStringSubmatch(body, -1) {
		if len(m) < 2 {
			continue
		}
		u := unescapeJSONString(m[1])
		if !isHTTPURL(u) {
			continue
		}
		appendUniqueFormat(info, media.Format{
			ID:       fmt.Sprintf("vu-%d", len(info.Formats)),
			URL:      u,
			Ext:      "mp4",
			MIMEType: "video/mp4",
			Quality:  "source",
			HasVideo: true,
			HasAudio: true,
			Headers: map[string]string{
				"Referer":    "https://www.instagram.com/",
				"User-Agent": browserUA,
			},
		})
	}

	// Image-only posts
	if len(info.Formats) == 0 {
		if m := displayURL.FindStringSubmatch(body); len(m) > 1 {
			u := unescapeJSONString(m[1])
			if isHTTPURL(u) {
				info.Kind = media.KindImage
				info.Formats = append(info.Formats, media.Format{
					ID:       "image",
					URL:      u,
					Ext:      "jpg",
					MIMEType: "image/jpeg",
					Quality:  "display",
					HasVideo: false,
					HasAudio: false,
					Headers: map[string]string{
						"Referer":    "https://www.instagram.com/",
						"User-Agent": browserUA,
					},
				})
			}
		} else if info.Thumbnail != "" {
			info.Kind = media.KindImage
			info.Formats = append(info.Formats, media.Format{
				ID:       "thumb",
				URL:      info.Thumbnail,
				Ext:      "jpg",
				MIMEType: "image/jpeg",
				Quality:  "thumbnail",
			})
		}
	}

	if typ := firstSub(metaTypeRe, body); strings.Contains(strings.ToLower(typ), "video") {
		info.Kind = media.KindVideo
	}

	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("no downloadable media found")
	}
	return info, nil
}

func collectJSONLD(node any, info *media.Info) {
	switch v := node.(type) {
	case map[string]any:
		typ, _ := v["@type"].(string)
		if strings.Contains(strings.ToLower(typ), "video") {
			if contentURL, ok := v["contentUrl"].(string); ok && isHTTPURL(contentURL) {
				appendUniqueFormat(info, media.Format{
					ID:       fmt.Sprintf("ld-%d", len(info.Formats)),
					URL:      contentURL,
					Ext:      "mp4",
					MIMEType: "video/mp4",
					HasVideo: true,
					HasAudio: true,
					Headers: map[string]string{
						"Referer":    "https://www.instagram.com/",
						"User-Agent": browserUA,
					},
				})
			}
			if name, ok := v["name"].(string); ok && name != "" && strings.HasPrefix(info.Title, "instagram-") {
				info.Title = name
			}
			if thumb, ok := v["thumbnailUrl"].(string); ok && info.Thumbnail == "" {
				info.Thumbnail = thumb
			}
		}
		for _, child := range v {
			collectJSONLD(child, info)
		}
	case []any:
		for _, child := range v {
			collectJSONLD(child, info)
		}
	}
}

func collectMediaURLsFromJSON(raw string, info *media.Info) {
	var root any
	if err := json.Unmarshal([]byte(raw), &root); err != nil {
		return
	}
	var walk func(any)
	walk = func(n any) {
		switch v := n.(type) {
		case map[string]any:
			if u, ok := v["video_url"].(string); ok && isHTTPURL(u) {
				appendUniqueFormat(info, media.Format{
					ID:       fmt.Sprintf("gql-%d", len(info.Formats)),
					URL:      u,
					Ext:      "mp4",
					MIMEType: "video/mp4",
					HasVideo: true,
					HasAudio: true,
					Headers: map[string]string{
						"Referer":    "https://www.instagram.com/",
						"User-Agent": browserUA,
					},
				})
			}
			if u, ok := v["display_url"].(string); ok && info.Thumbnail == "" && isHTTPURL(u) {
				info.Thumbnail = u
			}
			if u, ok := v["username"].(string); ok && info.Author == "" {
				info.Author = u
			}
			for _, child := range v {
				walk(child)
			}
		case []any:
			for _, child := range v {
				walk(child)
			}
		}
	}
	walk(root)
}

func appendUniqueFormat(info *media.Info, f media.Format) {
	for _, existing := range info.Formats {
		if existing.URL == f.URL {
			return
		}
	}
	info.Formats = append(info.Formats, f)
}

func isHTTPURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https"
}

func unescapeJSONString(s string) string {
	s = strings.ReplaceAll(s, `\u0026`, "&")
	s = strings.ReplaceAll(s, `\/`, `/`)
	s = strings.ReplaceAll(s, `\\`, `\`)
	var out string
	if err := json.Unmarshal([]byte(`"`+s+`"`), &out); err == nil {
		return out
	}
	return html.UnescapeString(s)
}

func firstSub(re *regexp.Regexp, body string) string {
	m := re.FindStringSubmatch(body)
	if len(m) > 1 {
		return html.UnescapeString(m[1])
	}
	return ""
}

// ParseHTMLForTest exposes HTML parsing for unit tests.
func ParseHTMLForTest(body, pageURL, code string) (*media.Info, error) {
	return parseInstagramHTML(body, pageURL, code)
}
