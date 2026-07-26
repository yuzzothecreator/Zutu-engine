package engine

import (
	"github.com/rs/zerolog"

	"github.com/yuzzothecreator/zutu-engine/core/downloader"
	"github.com/yuzzothecreator/zutu-engine/core/extractor"
	"github.com/yuzzothecreator/zutu-engine/core/processor"
	"github.com/yuzzothecreator/zutu-engine/core/storage"
	"github.com/yuzzothecreator/zutu-engine/pkg/config"
)

// Options configures Engine construction.
type Options struct {
	Config     config.Config
	Logger     zerolog.Logger
	Registry   *extractor.Registry
	Downloader downloader.Downloader
	Processor  *processor.FFmpegProcessor
	Storage    storage.Storage
}

// Option mutates Options.
type Option func(*Options)

func defaultOptions() Options {
	return Options{
		Config: config.Default(),
		Logger: zerolog.Nop(),
	}
}

// WithConfig sets engine configuration.
func WithConfig(cfg config.Config) Option {
	return func(o *Options) { o.Config = cfg }
}

// WithLogger sets the engine logger.
func WithLogger(l zerolog.Logger) Option {
	return func(o *Options) { o.Logger = l }
}

// WithRegistry sets a custom extractor registry.
func WithRegistry(r *extractor.Registry) Option {
	return func(o *Options) { o.Registry = r }
}

// WithDownloader sets a custom downloader.
func WithDownloader(d downloader.Downloader) Option {
	return func(o *Options) { o.Downloader = d }
}

// WithProcessor sets a custom FFmpeg processor.
func WithProcessor(p *processor.FFmpegProcessor) Option {
	return func(o *Options) { o.Processor = p }
}

// WithStorage sets a custom storage backend.
func WithStorage(s storage.Storage) Option {
	return func(o *Options) { o.Storage = s }
}

// WithOutputDir is a convenience option for cfg.OutputDir.
func WithOutputDir(dir string) Option {
	return func(o *Options) { o.Config.OutputDir = dir }
}

// WithWorkers sets download worker concurrency.
func WithWorkers(n int) Option {
	return func(o *Options) {
		if n > 0 {
			o.Config.Workers = n
		}
	}
}
