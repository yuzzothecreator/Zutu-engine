package processor_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/yuzzothecreator/zutu-engine/core/processor"
)

func TestPipelineArgsNoShell(t *testing.T) {
	t.Parallel()

	p := processor.NewPipeline(processor.Options{FFmpegPath: "ffmpeg", Overwrite: true})
	p.Input("in.mp4").Output("out.m4a").NoVideo().AudioCodec("aac").Format("ipod")
	args, err := p.Args()
	if err != nil {
		t.Fatal(err)
	}
	joined := ""
	for _, a := range args {
		if a == "sh" || a == "-c" || a == "cmd" {
			t.Fatalf("shell invocation detected: %#v", args)
		}
		joined += a
	}
	if len(args) < 5 {
		t.Fatalf("unexpected args: %#v", args)
	}
	_ = joined
}

func TestPipelineRejectsUnsafeTokens(t *testing.T) {
	t.Parallel()
	p := processor.NewPipeline(processor.Options{})
	p.Input("in.mp4").Output("out.mp3").AudioCodec("aac;rm -rf /")
	args, err := p.Args()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range args {
		if a == "aac;rm -rf /" {
			t.Fatal("unsafe codec was not sanitized")
		}
	}
}

func TestExtractAudioIntegration(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}

	dir := t.TempDir()
	in := filepath.Join(dir, "tone.wav")
	out := filepath.Join(dir, "tone.mp3")

	// Generate a short silent wav with ffmpeg itself.
	gen := exec.Command("ffmpeg", "-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=1", in)
	if outBytes, err := gen.CombinedOutput(); err != nil {
		t.Fatalf("generate wav: %v (%s)", err, outBytes)
	}

	proc := processor.New(processor.Options{
		FFmpegPath: "ffmpeg",
		Overwrite:  true,
		AudioCodec: "libmp3lame",
		Format:     "mp3",
	})
	if err := proc.ExtractAudio(context.Background(), in, out); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(out)
	if err != nil || st.Size() == 0 {
		t.Fatalf("missing output: %v", err)
	}
}
