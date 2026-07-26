package media

import (
	"fmt"
	"strconv"
	"strings"
)

// SelectFormat picks a format by id, quality label, or height shortcut.
//
// Supported specs:
//   - "" / "best"     → BestFormat()
//   - "worst"         → lowest muxed (or lowest overall) format
//   - format id       → exact ID match (e.g. "18")
//   - "720p" / "720"  → best muxed format at or below that height
//   - "1080p"         → same for 1080
//   - quality label   → case-insensitive Quality / Resolution match
func (m *Info) SelectFormat(spec string) (*Format, error) {
	if m == nil || len(m.Formats) == 0 {
		return nil, fmt.Errorf("no formats available")
	}

	spec = strings.TrimSpace(strings.ToLower(spec))
	if spec == "" || spec == "best" {
		return m.BestFormat()
	}
	if spec == "worst" {
		return m.worstFormat()
	}

	// Exact ID match (preserve original case comparison via ToLower on both).
	for i := range m.Formats {
		f := &m.Formats[i]
		if f.URL == "" {
			continue
		}
		if strings.ToLower(f.ID) == spec {
			return f, nil
		}
	}

	if h, ok := parseHeightSpec(spec); ok {
		return m.formatAtMostHeight(h)
	}

	// Match quality / resolution labels (e.g. "hd720", "medium", "320x240").
	for i := range m.Formats {
		f := &m.Formats[i]
		if f.URL == "" {
			continue
		}
		if strings.ToLower(f.Quality) == spec || strings.ToLower(f.Resolution) == spec {
			return f, nil
		}
		if f.Height > 0 && strings.ToLower(fmt.Sprintf("%dp", f.Height)) == spec {
			return f, nil
		}
	}

	return nil, fmt.Errorf("no format matching %q (try: zutu i <url> then -f 720p or -f <id>)", spec)
}

func parseHeightSpec(spec string) (int, bool) {
	s := strings.TrimSpace(spec)
	s = strings.TrimSuffix(s, "p")
	s = strings.TrimSuffix(s, "P")
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 || n > 8640 {
		return 0, false
	}
	// Treat plain numbers as heights only when they look like resolutions.
	switch n {
	case 144, 240, 360, 480, 720, 1080, 1440, 2160, 4320:
		return n, true
	default:
		// Also allow any number ending path used as "720p" already stripped.
		if strings.HasSuffix(strings.ToLower(spec), "p") {
			return n, true
		}
		return 0, false
	}
}

func (m *Info) formatAtMostHeight(maxH int) (*Format, error) {
	score := func(f *Format) int {
		s := 0
		if f.HasVideo && f.HasAudio {
			s += 50_000_000
		}
		if f.HasVideo {
			s += 1000
		}
		if f.HasAudio {
			s += 500
		}
		s += f.Width * f.Height
		s += f.Bitrate
		return s
	}

	var best *Format
	for i := range m.Formats {
		f := &m.Formats[i]
		if f.URL == "" || !f.HasVideo {
			continue
		}
		h := f.Height
		if h == 0 {
			h = heightFromLabel(f)
		}
		if h == 0 || h > maxH {
			continue
		}
		if best == nil || score(f) > score(best) {
			best = f
		}
	}
	if best != nil {
		return best, nil
	}

	// No format at/below target — pick the closest above among muxed, else any.
	var closest *Format
	closestDelta := int(^uint(0) >> 1)
	for i := range m.Formats {
		f := &m.Formats[i]
		if f.URL == "" || !f.HasVideo {
			continue
		}
		h := f.Height
		if h == 0 {
			h = heightFromLabel(f)
		}
		if h == 0 {
			continue
		}
		delta := h - maxH
		if delta < 0 {
			delta = -delta
		}
		prefer := false
		if closest == nil {
			prefer = true
		} else if delta < closestDelta {
			prefer = true
		} else if delta == closestDelta && score(f) > score(closest) {
			prefer = true
		}
		if prefer {
			closest = f
			closestDelta = delta
		}
	}
	if closest == nil {
		return nil, fmt.Errorf("no video format near %dp", maxH)
	}
	return closest, nil
}

func (m *Info) worstFormat() (*Format, error) {
	score := func(f *Format) int {
		s := f.Width * f.Height
		if s == 0 {
			s = f.Bitrate
		}
		if f.HasVideo && f.HasAudio {
			s -= 50_000_000 // prefer muxed even when seeking worst
		}
		return s
	}
	var worst *Format
	for i := range m.Formats {
		f := &m.Formats[i]
		if f.URL == "" {
			continue
		}
		if worst == nil || score(f) < score(worst) {
			worst = f
		}
	}
	if worst == nil {
		return nil, fmt.Errorf("no downloadable formats found")
	}
	return worst, nil
}

func heightFromLabel(f *Format) int {
	for _, s := range []string{f.Quality, f.Resolution} {
		s = strings.ToLower(strings.TrimSpace(s))
		if s == "" {
			continue
		}
		// "720p" or "1280x720"
		if strings.Contains(s, "x") {
			parts := strings.Split(s, "x")
			if len(parts) == 2 {
				if h, err := strconv.Atoi(parts[1]); err == nil {
					return h
				}
			}
		}
		s = strings.TrimSuffix(s, "p")
		if h, err := strconv.Atoi(s); err == nil {
			return h
		}
	}
	return 0
}

// Label returns a friendly resolution label like "720p".
func (f Format) Label() string {
	if f.Height > 0 {
		return fmt.Sprintf("%dp", f.Height)
	}
	if h := heightFromLabel(&f); h > 0 {
		return fmt.Sprintf("%dp", h)
	}
	if f.Quality != "" {
		return f.Quality
	}
	if f.IsAudioOnly() {
		return "audio"
	}
	return "-"
}

// TypeLabel describes stream contents for CLI tables.
func (f Format) TypeLabel() string {
	switch {
	case f.HasVideo && f.HasAudio:
		return "av"
	case f.HasVideo:
		return "video"
	case f.HasAudio:
		return "audio"
	default:
		return "-"
	}
}
