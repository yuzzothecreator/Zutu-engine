package media

import "time"

// Metadata is a lightweight view of Info suitable for CLI/API responses.
type Metadata struct {
	Title     string        `json:"title"`
	Author    string        `json:"author,omitempty"`
	Duration  time.Duration `json:"duration,omitempty"`
	Thumbnail string        `json:"thumbnail,omitempty"`
	Kind      Kind          `json:"kind"`
	Extractor string        `json:"extractor,omitempty"`
	Formats   int           `json:"formats"`
}

// ToMetadata projects Info into Metadata.
func (m *Info) ToMetadata() Metadata {
	if m == nil {
		return Metadata{}
	}
	return Metadata{
		Title:     m.Title,
		Author:    m.Author,
		Duration:  m.Duration,
		Thumbnail: m.Thumbnail,
		Kind:      m.Kind,
		Extractor: m.Extractor,
		Formats:   len(m.Formats),
	}
}
