package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
)

var audioOut string

var audioCmd = &cobra.Command{
	Use:     "audio [url]",
	Aliases: []string{"a", "mp3"},
	Short:   "Extract audio from a URL",
	Example: `  zutu audio https://youtu.be/jNQXAC9IVRw
  zutu a https://youtu.be/jNQXAC9IVRw`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		eng, err := newEngine()
		if err != nil {
			return err
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()

		info, err := eng.Analyze(ctx, args[0])
		if err != nil {
			return err
		}
		if len(info.Formats) == 0 {
			return fmt.Errorf("no downloadable formats found")
		}

		fmt.Printf("Extracting audio: %s\n", info.Title)
		out, err := eng.ExtractAudio(ctx, info, audioOut)
		if err != nil {
			return err
		}
		fmt.Printf("Saved: %s\n", out)
		return nil
	},
}

func init() {
	audioCmd.Flags().StringVarP(&audioOut, "name", "n", "", "output filename")
}
