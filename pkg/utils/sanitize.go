// Package utils provides shared helpers for path safety, URL validation, and IDs.
package utils

import (
	"fmt"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

var (
	unsafeChars = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)
	multiDash   = regexp.MustCompile(`-+`)
)

// ValidateURL parses and validates that raw is an absolute http(s) URL.
func ValidateURL(raw string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("url is empty")
	}

	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid url: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("unsupported url scheme %q (want http or https)", u.Scheme)
	}
	if u.Host == "" {
		return nil, fmt.Errorf("url missing host")
	}
	return u, nil
}

// SafeFilename removes path separators and unsafe characters from a basename.
func SafeFilename(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "download"
	}

	name = filepath.Base(name)
	name = unsafeChars.ReplaceAllString(name, "-")
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, name)
	name = strings.Trim(name, " .-_")
	name = multiDash.ReplaceAllString(name, "-")

	if name == "" || name == "." || name == ".." {
		return "download"
	}
	// Cap length to avoid OS path limits while preserving extension when possible.
	if len(name) > 200 {
		ext := filepath.Ext(name)
		base := strings.TrimSuffix(name, ext)
		if len(base) > 200-len(ext) {
			base = base[:200-len(ext)]
		}
		name = base + ext
	}
	return name
}

// SafeJoin joins base with a relative path and ensures the result stays under base.
func SafeJoin(base, name string) (string, error) {
	cleanBase, err := filepath.Abs(filepath.Clean(base))
	if err != nil {
		return "", fmt.Errorf("resolve base path: %w", err)
	}

	// Reject absolute / rooted names and parent traversal in the leaf.
	name = filepath.Clean(name)
	if filepath.IsAbs(name) {
		return "", fmt.Errorf("absolute paths are not allowed: %s", name)
	}
	if strings.HasPrefix(name, "..") {
		return "", fmt.Errorf("path traversal rejected: %s", name)
	}

	full := filepath.Join(cleanBase, name)
	full, err = filepath.Abs(full)
	if err != nil {
		return "", fmt.Errorf("resolve target path: %w", err)
	}

	rel, err := filepath.Rel(cleanBase, full)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("path escapes base directory: %s", name)
	}
	return full, nil
}

// ExtensionForMIME returns a best-effort file extension for common media MIME types.
func ExtensionForMIME(mime string) string {
	mime = strings.ToLower(strings.TrimSpace(strings.Split(mime, ";")[0]))
	switch mime {
	case "video/mp4":
		return ".mp4"
	case "video/webm":
		return ".webm"
	case "video/x-matroska", "video/mkv":
		return ".mkv"
	case "audio/mpeg", "audio/mp3":
		return ".mp3"
	case "audio/mp4", "audio/aac":
		return ".m4a"
	case "audio/ogg", "audio/opus":
		return ".ogg"
	case "audio/wav", "audio/x-wav":
		return ".wav"
	case "audio/flac":
		return ".flac"
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	default:
		return ""
	}
}
