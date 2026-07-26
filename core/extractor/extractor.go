// Package extractor defines the plugin interface and registry for media extractors.
package extractor

import (
	"context"
	"fmt"
	"sync"

	"github.com/yuzzothecreator/zutu-engine/core/media"
)

// Extractor is implemented by each media source plugin.
type Extractor interface {
	// Name returns a stable plugin identifier (e.g. "youtube").
	Name() string
	// Supports reports whether this extractor can handle the given URL.
	Supports(url string) bool
	// Extract analyzes the URL and returns media metadata and formats.
	Extract(ctx context.Context, url string) (*media.Info, error)
}

// Registry maps source URLs to registered extractors.
type Registry struct {
	mu         sync.RWMutex
	extractors []Extractor
}

// NewRegistry creates an empty extractor registry.
func NewRegistry() *Registry {
	return &Registry{
		extractors: make([]Extractor, 0),
	}
}

// Register adds an extractor. Later registrations are checked first (LIFO priority).
func (r *Registry) Register(e Extractor) error {
	if e == nil {
		return fmt.Errorf("extractor is nil")
	}
	name := e.Name()
	if name == "" {
		return fmt.Errorf("extractor name is empty")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	for _, existing := range r.extractors {
		if existing.Name() == name {
			return fmt.Errorf("extractor %q already registered", name)
		}
	}

	// Append preserves registration order. Register specific host plugins
	// before the generic fallback so Find() prefers them.
	r.extractors = append(r.extractors, e)
	return nil
}

// List returns registered extractors in match order.
func (r *Registry) List() []Extractor {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Extractor, len(r.extractors))
	copy(out, r.extractors)
	return out
}

// Find returns the first extractor that supports url.
// The "generic" fallback is only used when no host-specific plugin matches.
func (r *Registry) Find(url string) (Extractor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var fallback Extractor
	for _, e := range r.extractors {
		if !e.Supports(url) {
			continue
		}
		if e.Name() == "generic" {
			fallback = e
			continue
		}
		return e, nil
	}
	if fallback != nil {
		return fallback, nil
	}
	return nil, fmt.Errorf("no extractor supports url: %s", url)
}

// Extract selects a matching extractor and runs Extract.
func (r *Registry) Extract(ctx context.Context, url string) (*media.Info, error) {
	e, err := r.Find(url)
	if err != nil {
		return nil, err
	}
	info, err := e.Extract(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", e.Name(), err)
	}
	if info != nil && info.Extractor == "" {
		info.Extractor = e.Name()
	}
	return info, nil
}
