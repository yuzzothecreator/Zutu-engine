package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/yuzzothecreator/zutu-engine/core/downloader"
	"github.com/yuzzothecreator/zutu-engine/pkg/version"
)

var overwrite bool

var downloadCmd = &cobra.Command{
	Use:     "get [url]",
	Aliases: []string{"download", "dl", "d"},
	Short:   "Download media from a URL",
	Example: `  zutu https://youtu.be/jNQXAC9IVRw
  zutu get https://youtu.be/jNQXAC9IVRw -f 720p
  zutu d https://youtu.be/jNQXAC9IVRw -f 18`,
	Args: cobra.ExactArgs(1),
	RunE: runDownload,
}

func init() {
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

	formatSpec := quality
	selected, err := info.SelectFormat(formatSpec)
	if err != nil {
		return err
	}

	fmt.Println(version.Banner())
	label := selected.Label()
	if formatSpec == "" {
		fmt.Printf("Downloading: %s (%s, best)\n", info.Title, label)
	} else {
		fmt.Printf("Downloading: %s (%s, id %s)\n", info.Title, label, selected.ID)
	}

	res, err := eng.DownloadWith(ctx, *info, downloader.Options{
		FormatID:       selected.ID,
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
	fmt.Printf("Created with %s by %s\n", version.Name, version.Author)
	return nil
}
