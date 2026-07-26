package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
)

var infoCmd = &cobra.Command{
	Use:   "info [url]",
	Short: "Analyze a media URL and print metadata",
	Args:  cobra.ExactArgs(1),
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

		fmt.Printf("Title:     %s\n", info.Title)
		fmt.Printf("Author:    %s\n", emptyDash(info.Author))
		fmt.Printf("Duration:  %s\n", formatDuration(info.Duration))
		fmt.Printf("Kind:      %s\n", info.Kind)
		fmt.Printf("Extractor: %s\n", info.Extractor)
		fmt.Printf("Thumbnail: %s\n", emptyDash(info.Thumbnail))
		fmt.Printf("Formats:   %d\n", len(info.Formats))
		if len(info.Formats) > 0 {
			fmt.Println()
			fmt.Println("Available formats:")
			for _, f := range info.Formats {
				fmt.Printf("  - %s\n", f.String())
			}
		}
		if note := info.Extras["note"]; note != "" {
			fmt.Println()
			fmt.Printf("Note: %s\n", note)
		}
		return nil
	},
}

func emptyDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
