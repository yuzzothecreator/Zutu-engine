// Package engine is the public façade of Zutu Engine.
//
// Typical usage:
//
//	eng, err := engine.New()
//	info, err := eng.Analyze(ctx, url)
//	res, err := eng.Download(ctx, info)
package engine

import (
	"context"
	"fmt"
	"os"
	"sync"

	"github.com/rs/zerolog"

	"github.com/yuzzothecreator/zutu-engine/core/downloader"
	"github.com/yuzzothecreator/zutu-engine/core/extractor"
	"github.com/yuzzothecreator/zutu-engine/core/media"
	"github.com/yuzzothecreator/zutu-engine/core/processor"
	"github.com/yuzzothecreator/zutu-engine/core/storage"
	"github.com/yuzzothecreator/zutu-engine/pkg/config"
	"github.com/yuzzothecreator/zutu-engine/pkg/logger"
	"github.com/yuzzothecreator/zutu-engine/pkg/utils"
)

// Engine orchestrates extraction, download, processing, and storage.
type Engine struct {
	opts       Options
	cfg        config.Config
	log        zerolog.Logger
	registry   *extractor.Registry
	downloader downloader.Downloader
	processor  *processor.FFmpegProcessor
	storage    storage.Storage

	mu     sync.Mutex
	state  State
	cancel context.CancelFunc
	ctx    context.Context
	wg     sync.WaitGroup
}

// New constructs an Engine with functional options.
func New(opts ...Option) (*Engine, error) {
	o := defaultOptions()
	for _, fn := range opts {
		fn(&o)
	}

	cfg := o.Config
	if cfg.OutputDir == "" {
		cfg = config.Default()
	}

	log := o.Logger
	if o.Logger.GetLevel() == zerolog.Disabled {
		log = logger.Get()
	}

	reg := o.Registry
	if reg == nil {
		reg = extractor.Default()
	}

	dl := o.Downloader
	if dl == nil {
		dl = downloader.New(cfg.Workers)
	}

	proc := o.Processor
	if proc == nil {
		proc = processor.New(processor.Options{
			FFmpegPath:  cfg.FFmpegPath,
			FFprobePath: cfg.FFprobePath,
			Overwrite:   cfg.AllowOverwrite,
			AudioCodec:  "aac",
			VideoCodec:  "libx264",
		})
	}

	store := o.Storage
	if store == nil {
		fs, err := storage.NewFilesystem(cfg.OutputDir)
		if err != nil {
			return nil, fmt.Errorf("init storage: %w", err)
		}
		store = fs
	}

	ctx, cancel := context.WithCancel(context.Background())

	e := &Engine{
		opts:       o,
		cfg:        cfg,
		log:        log,
		registry:   reg,
		downloader: dl,
		processor:  proc,
		storage:    store,
		state:      StateCreated,
		cancel:     cancel,
		ctx:        ctx,
	}
	return e, nil
}

// NewEngine is an alias for New for API familiarity.
func NewEngine(opts ...Option) (*Engine, error) {
	return New(opts...)
}

// Analyze validates the URL, selects an extractor, and returns media info.
func (e *Engine) Analyze(ctx context.Context, rawURL string) (*media.Info, error) {
	if err := e.ensureRunning(); err != nil {
		return nil, err
	}
	u, err := utils.ValidateURL(rawURL)
	if err != nil {
		return nil, err
	}

	ctx, cancel := e.withTimeout(ctx)
	defer cancel()

	e.log.Info().Str("url", u.String()).Msg("analyzing media")
	info, err := e.registry.Extract(ctx, u.String())
	if err != nil {
		return nil, err
	}
	if info.URL == "" {
		info.URL = u.String()
	}
	if info.WebpageURL == "" {
		info.WebpageURL = u.String()
	}
	return info, nil
}

// Download downloads media described by info using engine defaults.
func (e *Engine) Download(ctx context.Context, info *media.Info) (*downloader.Result, error) {
	if info == nil {
		return nil, fmt.Errorf("media info is nil")
	}
	return e.DownloadWith(ctx, *info, downloader.Options{})
}

// DownloadWith downloads using explicit downloader options.
func (e *Engine) DownloadWith(ctx context.Context, info media.Info, opts downloader.Options) (*downloader.Result, error) {
	if err := e.ensureRunning(); err != nil {
		return nil, err
	}

	opts = e.mergeDownloadOpts(opts)
	ctx, cancel := e.withTimeout(ctx)
	defer cancel()

	e.log.Info().Str("title", info.Title).Str("extractor", info.Extractor).Msg("downloading")
	return e.downloader.Download(ctx, info, opts)
}

// ExtractAudio downloads (if needed) and extracts an audio track via FFmpeg.
func (e *Engine) ExtractAudio(ctx context.Context, info *media.Info, outputName string) (string, error) {
	if info == nil {
		return "", fmt.Errorf("media info is nil")
	}
	if err := e.ensureRunning(); err != nil {
		return "", err
	}

	ctx, cancel := e.withTimeout(ctx)
	defer cancel()

	format, err := info.AudioFormat()
	if err != nil {
		return "", err
	}

	tmpName := utils.SafeFilename(info.Title) + format.PreferredExt()
	dlOpts := e.mergeDownloadOpts(downloader.Options{
		Filename:  tmpName,
		FormatID:  format.ID,
		OutputDir: e.cfg.TempDir,
	})
	if err := os.MkdirAll(e.cfg.TempDir, 0o755); err != nil {
		return "", fmt.Errorf("temp dir: %w", err)
	}

	dlRes, err := e.downloader.Download(ctx, *info, dlOpts)
	if err != nil {
		return "", err
	}
	defer func() { _ = os.Remove(dlRes.Path) }()

	if outputName == "" {
		outputName = utils.SafeFilename(info.Title) + ".m4a"
	} else {
		outputName = utils.SafeFilename(outputName)
	}
	outPath, err := utils.SafeJoin(e.cfg.OutputDir, outputName)
	if err != nil {
		return "", err
	}

	e.log.Info().Str("input", dlRes.Path).Str("output", outPath).Msg("extracting audio")
	if err := e.processor.ExtractAudio(ctx, dlRes.Path, outPath); err != nil {
		return "", err
	}
	return outPath, nil
}

// Convert runs an FFmpeg conversion from input to output path.
func (e *Engine) Convert(ctx context.Context, input, output string) error {
	if err := e.ensureRunning(); err != nil {
		return err
	}
	ctx, cancel := e.withTimeout(ctx)
	defer cancel()
	return e.processor.Convert(ctx, input, output)
}

// Registry exposes the extractor registry for advanced plugin control.
func (e *Engine) Registry() *extractor.Registry {
	return e.registry
}

// Config returns a copy of the active configuration.
func (e *Engine) Config() config.Config {
	return e.cfg
}

// State returns the lifecycle state.
func (e *Engine) State() State {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.state
}

func (e *Engine) mergeDownloadOpts(opts downloader.Options) downloader.Options {
	if opts.OutputDir == "" {
		opts.OutputDir = e.cfg.OutputDir
	}
	if opts.MaxRetries == 0 {
		opts.MaxRetries = e.cfg.MaxRetries
	}
	if opts.RetryBackoff == 0 {
		opts.RetryBackoff = e.cfg.RetryBackoff
	}
	if opts.Timeout == 0 {
		opts.Timeout = e.cfg.Timeout
	}
	if opts.UserAgent == "" {
		opts.UserAgent = e.cfg.UserAgent
	}
	if opts.ChunkSize == 0 {
		opts.ChunkSize = e.cfg.ChunkSize
	}
	if !opts.AllowOverwrite {
		opts.AllowOverwrite = e.cfg.AllowOverwrite
	}
	return opts
}

func (e *Engine) withTimeout(parent context.Context) (context.Context, context.CancelFunc) {
	if parent == nil {
		parent = e.ctx
	}
	if e.cfg.Timeout <= 0 {
		return context.WithCancel(parent)
	}
	return context.WithTimeout(parent, e.cfg.Timeout)
}

func (e *Engine) ensureRunning() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	switch e.state {
	case StateStopped, StateStopping:
		return fmt.Errorf("engine is stopped")
	case StateCreated:
		e.state = StateRunning
	}
	return nil
}
