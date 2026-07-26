package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/yuzzothecreator/zutu-engine/core/downloader"
)

var (
	formatID  string
	overwrite bool
)

var downloadCmd = &cobra.Command{
	Use:     "get [url]",
	Aliases: []string{"download", "dl", "d"},
	Short:   "Download media from a URL",
	Example: `  zutu get https://youtu.be/jNQXAC9IVRw
  zutu d https://youtu.be/jNQXAC9IVRw
  zutu https://youtu.be/jNQXAC9IVRw`,
	Args: cobra.ExactArgs(1),
	RunE: runDownload,
}

func init() {
	downloadCmd.Flags().StringVarP(&formatID, "format", "f", "", "format id (optional)")
	downloadCmd.Flags().BoolVarP(&overwrite, "force", "y", true, "overwrite if file exists")
}

func runDownload(cmd *cobra.Command, args []string) error {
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

	fmt.Printf("Downloading: %s\n", info.Title)
	res, err := eng.DownloadWith(ctx, *info, downloader.Options{
		FormatID:       formatID,
		AllowOverwrite: overwrite,
		Progress: func(p downloader.Progress) {
			if p.Total > 0 {
				pct := float64(p.Downloaded) / float64(p.Total) * 100
				fmt.Printf("\r  %.0f%%", pct)
			} else {
				fmt.Printf("\r  %d bytes", p.Downloaded)
			}
		},
	})
	if err != nil {
		fmt.Println()
		return err
	}
	fmt.Printf("\nSaved: %s\n", res.Path)
	return nil
}
