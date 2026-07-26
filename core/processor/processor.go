// Package processor integrates FFmpeg for media conversion and audio extraction.
package processor

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/yuzzothecreator/zutu-engine/pkg/logger"
	"github.com/yuzzothecreator/zutu-engine/pkg/utils"
)

// Processor transforms media files (convert, extract audio, etc.).
type Processor interface {
	Process(ctx context.Context, input, output string) error
}

// Options configures an FFmpeg-backed processor.
type Options struct {
	FFmpegPath  string
	FFprobePath string
	Overwrite   bool
	AudioCodec  string
	VideoCodec  string
	AudioBitrate string
	Format      string
	ExtraArgs   []string
}

// FFmpegProcessor runs FFmpeg with a controlled argument list (no shell).
type FFmpegProcessor struct {
	opts Options
}

// New creates an FFmpegProcessor with defaults.
func New(opts Options) *FFmpegProcessor {
	if opts.FFmpegPath == "" {
		opts.FFmpegPath = "ffmpeg"
	}
	if opts.FFprobePath == "" {
		opts.FFprobePath = "ffprobe"
	}
	if opts.AudioCodec == "" {
		opts.AudioCodec = "aac"
	}
	if opts.VideoCodec == "" {
		opts.VideoCodec = "libx264"
	}
	return &FFmpegProcessor{opts: opts}
}

// Process converts input to output using a basic re-encode pipeline.
func (p *FFmpegProcessor) Process(ctx context.Context, input, output string) error {
	pipe := NewPipeline(p.opts)
	pipe.Input(input).Output(output)
	if p.opts.Format != "" {
		pipe.Format(p.opts.Format)
	}
	return pipe.Run(ctx)
}

// ExtractAudio demuxes/encodes audio from input into output.
func (p *FFmpegProcessor) ExtractAudio(ctx context.Context, input, output string) error {
	pipe := NewPipeline(p.opts)
	pipe.Input(input).
		Output(output).
		NoVideo().
		AudioCodec(p.opts.AudioCodec)
	if p.opts.AudioBitrate != "" {
		pipe.AudioBitrate(p.opts.AudioBitrate)
	}
	if p.opts.Format != "" {
		pipe.Format(p.opts.Format)
	} else if ext := strings.TrimPrefix(filepath.Ext(output), "."); ext != "" {
		pipe.Format(ext)
	}
	return pipe.Run(ctx)
}

// Convert re-encodes input to the target container/codecs.
func (p *FFmpegProcessor) Convert(ctx context.Context, input, output string) error {
	pipe := NewPipeline(p.opts)
	pipe.Input(input).
		Output(output).
		VideoCodec(p.opts.VideoCodec).
		AudioCodec(p.opts.AudioCodec)
	if p.opts.Format != "" {
		pipe.Format(p.opts.Format)
	}
	return pipe.Run(ctx)
}

// Available reports whether the configured ffmpeg binary is executable.
func (p *FFmpegProcessor) Available(ctx context.Context) bool {
	cmd := exec.CommandContext(ctx, p.opts.FFmpegPath, "-version")
	return cmd.Run() == nil
}

// ensurePaths validates input exists and output path is safe relative to its dir.
func ensurePaths(input, output string) error {
	if strings.TrimSpace(input) == "" || strings.TrimSpace(output) == "" {
		return fmt.Errorf("input and output paths are required")
	}
	if _, err := os.Stat(input); err != nil {
		return fmt.Errorf("input file: %w", err)
	}
	outDir := filepath.Dir(output)
	base := filepath.Base(output)
	if _, err := utils.SafeJoin(outDir, base); err != nil {
		return fmt.Errorf("unsafe output path: %w", err)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("create output dir: %w", err)
	}
	return nil
}

func logCmd(name string, args []string) {
	logger.Ctx().Debug().Str("bin", name).Strs("args", args).Msg("ffmpeg invoke")
}
