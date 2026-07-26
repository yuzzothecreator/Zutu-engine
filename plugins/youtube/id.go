package youtube

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/yuzzothecreator/zutu-engine/pkg/utils"
)

var (
	hostRe = regexp.MustCompile(`(?i)(^|\.)youtube\.com$|(^|\.)youtu\.be$|(^|\.)youtube-nocookie\.com$`)
	idRe   = regexp.MustCompile(`(?i)^[A-Za-z0-9_-]{11}$`)
	pathID = regexp.MustCompile(`(?i)(?:/shorts/|/embed/|/live/|/v/|/e/)([A-Za-z0-9_-]{11})`)
)

// VideoID extracts an 11-character YouTube video id from a URL.
func VideoID(raw string) (string, error) {
	u, err := utils.ValidateURL(raw)
	if err != nil {
		return "", err
	}
	host := strings.ToLower(u.Hostname())
	if !hostRe.MatchString(host) {
		return "", fmt.Errorf("not a youtube host")
	}

	if strings.Contains(host, "youtu.be") {
		id := strings.Trim(strings.TrimPrefix(u.Path, "/"), "/")
		id = strings.Split(id, "/")[0]
		if idRe.MatchString(id) {
			return id, nil
		}
		return "", fmt.Errorf("invalid youtu.be id")
	}

	if v := u.Query().Get("v"); idRe.MatchString(v) {
		return v, nil
	}

	if m := pathID.FindStringSubmatch(u.Path); len(m) > 1 {
		return m[1], nil
	}

	// Fragment style: #v=ID (rare)
	if frag, err := url.ParseQuery(strings.TrimPrefix(u.Fragment, "")); err == nil {
		if v := frag.Get("v"); idRe.MatchString(v) {
			return v, nil
		}
	}

	return "", fmt.Errorf("could not extract youtube video id")
}

// IsYouTubeHost reports whether raw is a YouTube URL.
func IsYouTubeHost(raw string) bool {
	u, err := utils.ValidateURL(raw)
	if err != nil {
		return false
	}
	return hostRe.MatchString(strings.ToLower(u.Hostname()))
}
