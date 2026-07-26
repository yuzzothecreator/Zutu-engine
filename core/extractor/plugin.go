package extractor

import (
	"context"

	"github.com/yuzzothecreator/zutu-engine/core/media"
)

// Plugin documents the contract every source integration must satisfy.
// Plugins typically call MustRegister from init() so the engine discovers them
// when their package is blank-imported.
type Plugin interface {
	Extractor
}

// FuncExtractor adapts plain functions into an Extractor (useful for tests).
type FuncExtractor struct {
	PluginName string
	Match      func(url string) bool
	Run        func(ctx context.Context, url string) (*media.Info, error)
}

// Name implements Extractor.
func (f FuncExtractor) Name() string { return f.PluginName }

// Supports implements Extractor.
func (f FuncExtractor) Supports(url string) bool {
	if f.Match == nil {
		return false
	}
	return f.Match(url)
}

// Extract implements Extractor.
func (f FuncExtractor) Extract(ctx context.Context, url string) (*media.Info, error) {
	if f.Run == nil {
		return nil, context.Canceled
	}
	return f.Run(ctx, url)
}
