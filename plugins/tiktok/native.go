package tiktok

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/yuzzothecreator/zutu-engine/core/media"
	"github.com/yuzzothecreator/zutu-engine/pkg/utils"
)

var (
	videoIDPathRe = regexp.MustCompile(`(?i)/video/(\d+)`)
	universalRe   = regexp.MustCompile(`(?s)<script[^>]+id="__UNIVERSAL_DATA_FOR_REHYDRATION__"[^>]*>(.*?)</script>`)
	sigiRe        = regexp.MustCompile(`(?s)<script[^>]+id="SIGI_STATE"[^>]*>(.*?)</script>`)
	metaVideoRe   = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:video(?::secure_url)?["'][^>]+content=["']([^"']+)["']`)
	metaTitleRe   = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
	metaImageRe   = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:image["'][^>]+content=["']([^"']+)["']`)
	metaDescRe    = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:description["'][^>]+content=["']([^"']+)["']`)
	browserUA     = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	mobileUA      = "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1"
)

func (e *Extractor) extractNative(ctx context.Context, raw string) (*media.Info, error) {
	pageURL, err := e.resolveURL(ctx, raw)
	if err != nil {
		return nil, err
	}

	body, finalURL, err := e.fetchHTML(ctx, pageURL, browserUA)
	if err != nil {
		// Retry with mobile UA — TikTok often serves richer JSON to mobile.
		body, finalURL, err = e.fetchHTML(ctx, pageURL, mobileUA)
		if err != nil {
			return nil, err
		}
	}

	info, err := parseTikTokHTML(body, finalURL)
	if err != nil {
		return nil, err
	}
	info.Extractor = e.Name()
	if info.Extras == nil {
		info.Extras = map[string]string{}
	}
	info.Extras["source"] = "native"
	return info, nil
}

func (e *Extractor) resolveURL(ctx context.Context, raw string) (string, error) {
	u, err := utils.ValidateURL(raw)
	if err != nil {
		return "", err
	}
	host := strings.ToLower(u.Hostname())
	if host == "vm.tiktok.com" || host == "vt.tiktok.com" || strings.HasPrefix(u.Path, "/t/") {
		req, err := http.NewRequestWithContext(ctx, http.MethodHead, u.String(), nil)
		if err != nil {
			return "", err
		}
		req.Header.Set("User-Agent", browserUA)
		resp, err := e.client.Do(req)
		if err != nil {
			// Some CDNs reject HEAD; fall back to GET with no body read beyond redirect.
			req, err = http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
			if err != nil {
				return "", err
			}
			req.Header.Set("User-Agent", browserUA)
			resp, err = e.client.Do(req)
			if err != nil {
				return "", err
			}
		}
		defer resp.Body.Close()
		if resp.Request != nil && resp.Request.URL != nil {
			return resp.Request.URL.String(), nil
		}
	}
	return u.String(), nil
}

func (e *Extractor) fetchHTML(ctx context.Context, pageURL, ua string) (string, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Referer", "https://www.tiktok.com/")

	resp, err := e.client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("status %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return "", "", err
	}
	final := pageURL
	if resp.Request != nil && resp.Request.URL != nil {
		final = resp.Request.URL.String()
	}
	return string(data), final, nil
}

func parseTikTokHTML(body, pageURL string) (*media.Info, error) {
	info := &media.Info{
		URL:        pageURL,
		WebpageURL: pageURL,
		Title:      "tiktok-video",
		Kind:       media.KindVideo,
		Headers: map[string]string{
			"User-Agent": browserUA,
			"Referer":    "https://www.tiktok.com/",
		},
		Extras: map[string]string{},
	}

	if m := videoIDPathRe.FindStringSubmatch(pageURL); len(m) > 1 {
		info.ID = m[1]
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

	parsed := false
	if m := universalRe.FindStringSubmatch(body); len(m) > 1 {
		if err := applyUniversalData(m[1], info); err == nil {
			parsed = len(info.Formats) > 0
		}
	}
	if !parsed {
		if m := sigiRe.FindStringSubmatch(body); len(m) > 1 {
			if err := applySIGIState(m[1], info); err == nil {
				parsed = len(info.Formats) > 0
			}
		}
	}

	// og:video fallback
	for _, m := range metaVideoRe.FindAllStringSubmatch(body, -1) {
		if len(m) < 2 {
			continue
		}
		u := html.UnescapeString(m[1])
		if !isHTTPURL(u) {
			continue
		}
		appendUnique(info, media.Format{
			ID:       fmt.Sprintf("og-%d", len(info.Formats)),
			URL:      u,
			Ext:      "mp4",
			MIMEType: "video/mp4",
			Quality:  "source",
			HasVideo: true,
			HasAudio: true,
			Headers: map[string]string{
				"Referer":    "https://www.tiktok.com/",
				"User-Agent": browserUA,
			},
		})
	}

	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("no downloadable tiktok streams found")
	}
	return info, nil
}

func applyUniversalData(raw string, info *media.Info) error {
	var root map[string]any
	if err := json.Unmarshal([]byte(raw), &root); err != nil {
		return err
	}

	// Typical path: __DEFAULT_SCOPE__["webapp.video-detail"].itemInfo.itemStruct
	scope, _ := root["__DEFAULT_SCOPE__"].(map[string]any)
	if scope == nil {
		return walkVideoStruct(root, info)
	}
	detail, _ := scope["webapp.video-detail"].(map[string]any)
	if detail == nil {
		// Alternate keys observed across TikTok web versions.
		for k, v := range scope {
			if strings.Contains(k, "video-detail") || strings.Contains(k, "video_detail") {
				if m, ok := v.(map[string]any); ok {
					detail = m
					break
				}
			}
		}
	}
	if detail == nil {
		return walkVideoStruct(root, info)
	}
	itemInfo, _ := detail["itemInfo"].(map[string]any)
	item, _ := itemInfo["itemStruct"].(map[string]any)
	if item == nil {
		return walkVideoStruct(detail, info)
	}
	return applyItemStruct(item, info)
}

func applySIGIState(raw string, info *media.Info) error {
	var root map[string]any
	if err := json.Unmarshal([]byte(raw), &root); err != nil {
		return err
	}
	if itemModule, ok := root["ItemModule"].(map[string]any); ok {
		for _, v := range itemModule {
			if item, ok := v.(map[string]any); ok {
				if err := applyItemStruct(item, info); err == nil && len(info.Formats) > 0 {
					return nil
				}
			}
		}
	}
	return walkVideoStruct(root, info)
}

func applyItemStruct(item map[string]any, info *media.Info) error {
	if id, ok := item["id"].(string); ok && info.ID == "" {
		info.ID = id
	}
	if desc, ok := item["desc"].(string); ok && desc != "" {
		info.Title = desc
		info.Description = desc
	}

	if author, ok := item["author"].(map[string]any); ok {
		if u, ok := author["uniqueId"].(string); ok {
			info.Author = u
		} else if n, ok := author["nickname"].(string); ok {
			info.Author = n
		}
	}

	if video, ok := item["video"].(map[string]any); ok {
		if cover, ok := video["cover"].(string); ok && info.Thumbnail == "" {
			info.Thumbnail = cover
		}
		if d, ok := asFloat(video["duration"]); ok && d > 0 {
			info.Duration = time.Duration(d) * time.Second
		}
		if w, ok := asInt(video["width"]); ok {
			_ = w
		}

		for _, key := range []string{"playAddr", "downloadAddr", "playApi"} {
			if u, ok := video[key].(string); ok && isHTTPURL(u) {
				appendUnique(info, media.Format{
					ID:       key,
					URL:      u,
					Ext:      "mp4",
					MIMEType: "video/mp4",
					Quality:  key,
					HasVideo: true,
					HasAudio: true,
					Width:    asIntDefault(video["width"]),
					Height:   asIntDefault(video["height"]),
					Headers: map[string]string{
						"Referer":    "https://www.tiktok.com/",
						"User-Agent": browserUA,
					},
				})
			}
		}

		// bitrateInfo[].PlayAddr.UrlList
		if bitrates, ok := video["bitrateInfo"].([]any); ok {
			for i, b := range bitrates {
				bm, ok := b.(map[string]any)
				if !ok {
					continue
				}
				playAddr, _ := bm["PlayAddr"].(map[string]any)
				if playAddr == nil {
					playAddr, _ = bm["playAddr"].(map[string]any)
				}
				urls := urlList(playAddr)
				for j, u := range urls {
					appendUnique(info, media.Format{
						ID:       fmt.Sprintf("br-%d-%d", i, j),
						URL:      u,
						Ext:      "mp4",
						MIMEType: "video/mp4",
						Quality:  fmt.Sprintf("bitrate-%d", i),
						HasVideo: true,
						HasAudio: true,
						Width:    asIntDefault(playAddr["Width"]),
						Height:   asIntDefault(playAddr["Height"]),
						Bitrate:  asIntDefault(bm["Bitrate"]) / 1000,
						Headers: map[string]string{
							"Referer":    "https://www.tiktok.com/",
							"User-Agent": browserUA,
						},
					})
				}
			}
		}
	}

	if len(info.Formats) == 0 {
		return fmt.Errorf("itemStruct missing play addresses")
	}
	return nil
}

func walkVideoStruct(node any, info *media.Info) error {
	found := false
	var walk func(any)
	walk = func(n any) {
		switch v := n.(type) {
		case map[string]any:
			if _, hasDesc := v["desc"]; hasDesc {
				if video, ok := v["video"].(map[string]any); ok {
					if _, ok := video["playAddr"]; ok {
						if err := applyItemStruct(v, info); err == nil {
							found = true
						}
					}
				}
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
	walk(node)
	if !found && len(info.Formats) == 0 {
		return fmt.Errorf("video struct not found")
	}
	return nil
}

func urlList(playAddr map[string]any) []string {
	if playAddr == nil {
		return nil
	}
	var out []string
	for _, key := range []string{"UrlList", "url_list", "urlList"} {
		if list, ok := playAddr[key].([]any); ok {
			for _, item := range list {
				if s, ok := item.(string); ok && isHTTPURL(s) {
					out = append(out, s)
				}
			}
		}
	}
	if u, ok := playAddr["Url"].(string); ok && isHTTPURL(u) {
		out = append(out, u)
	}
	return out
}

func appendUnique(info *media.Info, f media.Format) {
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

func asFloat(v any) (float64, bool) {
	switch t := v.(type) {
	case float64:
		return t, true
	case int:
		return float64(t), true
	case int64:
		return float64(t), true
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

func asIntDefault(v any) int {
	n, _ := asInt(v)
	return n
}

// ParseHTMLForTest exposes HTML parsing for unit tests.
func ParseHTMLForTest(body, pageURL string) (*media.Info, error) {
	return parseTikTokHTML(body, pageURL)
}
