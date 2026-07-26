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
	Use:   "download [url]",
	Short: "Download media from a URL",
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
		if len(info.Formats) == 0 {
			return fmt.Errorf("no downloadable formats (install yt-dlp for platform URLs)")
		}

		fmt.Printf("Downloading: %s\n", info.Title)
		res, err := eng.DownloadWith(ctx, *info, downloader.Options{
			FormatID:       formatID,
			AllowOverwrite: overwrite,
			Progress: func(p downloader.Progress) {
				if p.Total > 0 {
					pct := float64(p.Downloaded) / float64(p.Total) * 100
					fmt.Printf("\r  %s  %.1f%% (%d/%d)", p.Filename, pct, p.Downloaded, p.Total)
				} else {
					fmt.Printf("\r  %s  %d bytes", p.Filename, p.Downloaded)
				}
			},
		})
		if err != nil {
			fmt.Println()
			return err
		}
		fmt.Printf("\nSaved: %s (%d bytes)\n", res.Path, res.Bytes)
		return nil
	},
}

func init() {
	downloadCmd.Flags().StringVar(&formatID, "format", "", "format id to download")
	downloadCmd.Flags().BoolVar(&overwrite, "overwrite", false, "overwrite existing files")
}
