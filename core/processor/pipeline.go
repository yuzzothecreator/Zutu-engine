package processor

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// Pipeline builds a secure FFmpeg argument list without shell interpolation.
type Pipeline struct {
	opts   Options
	input  string
	output string
	args   []string
}

// NewPipeline creates an empty FFmpeg pipeline.
func NewPipeline(opts Options) *Pipeline {
	if opts.FFmpegPath == "" {
		opts.FFmpegPath = "ffmpeg"
	}
	return &Pipeline{opts: opts, args: make([]string, 0, 16)}
}

// Input sets the input file path.
func (p *Pipeline) Input(path string) *Pipeline {
	p.input = path
	return p
}

// Output sets the output file path.
func (p *Pipeline) Output(path string) *Pipeline {
	p.output = path
	return p
}

// Format sets the output container format (-f).
func (p *Pipeline) Format(format string) *Pipeline {
	format = sanitizeArg(format)
	if format != "" {
		p.args = append(p.args, "-f", format)
	}
	return p
}

// NoVideo drops video streams (-vn).
func (p *Pipeline) NoVideo() *Pipeline {
	p.args = append(p.args, "-vn")
	return p
}

// NoAudio drops audio streams (-an).
func (p *Pipeline) NoAudio() *Pipeline {
	p.args = append(p.args, "-an")
	return p
}

// AudioCodec sets -c:a.
func (p *Pipeline) AudioCodec(codec string) *Pipeline {
	codec = sanitizeArg(codec)
	if codec != "" {
		p.args = append(p.args, "-c:a", codec)
	}
	return p
}

// VideoCodec sets -c:v.
func (p *Pipeline) VideoCodec(codec string) *Pipeline {
	codec = sanitizeArg(codec)
	if codec != "" {
		p.args = append(p.args, "-c:v", codec)
	}
	return p
}

// AudioBitrate sets -b:a.
func (p *Pipeline) AudioBitrate(rate string) *Pipeline {
	rate = sanitizeArg(rate)
	if rate != "" {
		p.args = append(p.args, "-b:a", rate)
	}
	return p
}

// AddArgs appends extra pre-validated FFmpeg arguments.
func (p *Pipeline) AddArgs(args ...string) *Pipeline {
	for _, a := range args {
		a = sanitizeArg(a)
		if a != "" {
			p.args = append(p.args, a)
		}
	}
	return p
}

// Args returns the full argument list that will be executed.
func (p *Pipeline) Args() ([]string, error) {
	if p.input == "" || p.output == "" {
		return nil, fmt.Errorf("pipeline requires input and output")
	}
	args := []string{"-hide_banner", "-loglevel", "error"}
	if p.opts.Overwrite {
		args = append(args, "-y")
	} else {
		args = append(args, "-n")
	}
	args = append(args, "-i", p.input)
	args = append(args, p.args...)
	for _, extra := range p.opts.ExtraArgs {
		if s := sanitizeArg(extra); s != "" {
			args = append(args, s)
		}
	}
	args = append(args, p.output)
	return args, nil
}

// Run executes the pipeline via exec.CommandContext (no shell).
func (p *Pipeline) Run(ctx context.Context) error {
	if err := ensurePaths(p.input, p.output); err != nil {
		return err
	}
	args, err := p.Args()
	if err != nil {
		return err
	}
	logCmd(p.opts.FFmpegPath, args)

	cmd := exec.CommandContext(ctx, p.opts.FFmpegPath, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("ffmpeg: %s", msg)
	}
	return nil
}

// sanitizeArg rejects characters that could enable shell-like injection if
// args were ever concatenated. We still pass argv arrays to exec, but this
// defense-in-depth blocks suspicious codec/format tokens.
func sanitizeArg(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if strings.ContainsAny(s, "\x00\n\r;&|`$<>") {
		return ""
	}
	return s
}
