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
	Use:     "info [url]",
	Aliases: []string{"i", "formats", "ls"},
	Short:   "Show available resolutions and format ids",
	Example: `  zutu i https://youtu.be/jNQXAC9IVRw
  zutu get https://youtu.be/jNQXAC9IVRw -f 720p`,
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

		fmt.Printf("%s\n", info.Title)
		if info.Author != "" {
			fmt.Printf("by %s", info.Author)
			if info.Duration > 0 {
				fmt.Printf(" · %s", formatDuration(info.Duration))
			}
			fmt.Println()
		} else if info.Duration > 0 {
			fmt.Printf("%s\n", formatDuration(info.Duration))
		}
		fmt.Println()

		if len(info.Formats) == 0 {
			fmt.Println("No downloadable formats.")
			if note := info.Extras["note"]; note != "" {
				fmt.Printf("Note: %s\n", note)
			}
			return nil
		}

		fmt.Printf("%-6s %-8s %-7s %-5s %s\n", "ID", "RES", "TYPE", "EXT", "SIZE")
		fmt.Printf("%-6s %-8s %-7s %-5s %s\n", "------", "--------", "-------", "-----", "----")
		for _, f := range info.Formats {
			size := "-"
			if f.Filesize > 0 {
				size = humanSize(f.Filesize)
			}
			ext := f.Ext
			if ext == "" {
				ext = "-"
			}
			fmt.Printf("%-6s %-8s %-7s %-5s %s\n", f.ID, f.Label(), f.TypeLabel(), ext, size)
		}

		fmt.Println()
		fmt.Println("Download a resolution:")
		fmt.Printf("  zutu get %s -f 720p\n", args[0])
		fmt.Printf("  zutu get %s -f <ID>\n", args[0])
		return nil
	},
}

func humanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}
