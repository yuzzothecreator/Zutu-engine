// Package zutu is the root import path convenience façade.
//
//	import zutu "github.com/yuzzothecreator/zutu-engine"
//	eng, err := zutu.New()
package zutu

import (
	"github.com/yuzzothecreator/zutu-engine/engine"
)

// Engine is the main media processing engine.
type Engine = engine.Engine

// New creates a new Zutu Engine instance.
func New(opts ...engine.Option) (*Engine, error) {
	return engine.New(opts...)
}

// NewEngine is an alias for New.
func NewEngine(opts ...engine.Option) (*Engine, error) {
	return engine.NewEngine(opts...)
}

// Option configures engine construction.
type Option = engine.Option

// Re-export common options.
var (
	WithConfig     = engine.WithConfig
	WithLogger     = engine.WithLogger
	WithRegistry   = engine.WithRegistry
	WithDownloader = engine.WithDownloader
	WithProcessor  = engine.WithProcessor
	WithStorage    = engine.WithStorage
	WithOutputDir  = engine.WithOutputDir
	WithWorkers    = engine.WithWorkers
)
