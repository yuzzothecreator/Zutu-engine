// Package cmd implements the zutu CLI commands.
package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog"
	"github.com/spf13/cobra"

	"github.com/yuzzothecreator/zutu-engine/engine"
	"github.com/yuzzothecreator/zutu-engine/pkg/config"
	"github.com/yuzzothecreator/zutu-engine/pkg/logger"
	"github.com/yuzzothecreator/zutu-engine/pkg/utils"
	"github.com/yuzzothecreator/zutu-engine/pkg/version"

	// Register built-in extractor plugins.
	_ "github.com/yuzzothecreator/zutu-engine/plugins"
)

var (
	cfgFile   string
	outputDir string
	logLevel  string
	workers   int
	quiet     bool
	quality   string
)

// rootCmd is the base command.
// Passing a URL alone downloads it: `zutu https://youtu.be/...`
var rootCmd = &cobra.Command{
	Use:   "zutu [url]",
	Short: "Zutu — download and process media",
	Long: `Zutu Engine CLI
Created by Yuzzo The Creator
https://github.com/yuzzothecreator/zutu-engine

Common usage:
  zutu <url>              download best
  zutu <url> -f 720p      download 720p
  zutu i <url>            list resolutions
  zutu a <url>            audio`,
	Example: `  zutu https://youtu.be/jNQXAC9IVRw
  zutu https://youtu.be/jNQXAC9IVRw -f 720p
  zutu i https://youtu.be/jNQXAC9IVRw
  zutu a https://youtu.be/jNQXAC9IVRw`,
	Args:          cobra.ArbitraryArgs,
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return cmd.Help()
		}
		// Bare URL → download (yt-dlp style).
		if _, err := utils.ValidateURL(args[0]); err == nil {
			return runDownload(cmd, args[:1])
		}
		return fmt.Errorf("unknown command %q\n\nTry: zutu <url> | zutu get <url> | zutu i <url> | zutu a <url>", args[0])
	},
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file")
	rootCmd.PersistentFlags().StringVarP(&outputDir, "output", "o", "", "output directory (default: ./downloads)")
	rootCmd.PersistentFlags().StringVarP(&quality, "format", "f", "", "quality: 720p, 1080p, best, worst, or format id")
	rootCmd.PersistentFlags().StringVar(&logLevel, "log-level", "", "log level")
	rootCmd.PersistentFlags().IntVar(&workers, "workers", 0, "download workers")
	rootCmd.PersistentFlags().BoolVarP(&quiet, "quiet", "q", true, "hide engine logs")

	rootCmd.AddCommand(infoCmd)
	rootCmd.AddCommand(downloadCmd)
	rootCmd.AddCommand(audioCmd)
	rootCmd.AddCommand(versionCmd)
}

func newEngine() (*engine.Engine, error) {
	cfg, err := config.Load(cfgFile)
	if err != nil {
		return nil, err
	}
	if outputDir != "" {
		cfg.OutputDir = outputDir
	}
	if workers > 0 {
		cfg.Workers = workers
	}
	if logLevel != "" {
		cfg.LogLevel = logLevel
	} else if quiet {
		cfg.LogLevel = "error"
	}

	level, err := zerolog.ParseLevel(strings.ToLower(cfg.LogLevel))
	if err != nil {
		level = zerolog.InfoLevel
	}
	log := logger.New(os.Stderr, level)
	logger.Set(log)

	return engine.New(
		engine.WithConfig(cfg),
		engine.WithLogger(log),
	)
}

func formatDuration(d time.Duration) string {
	if d <= 0 {
		return "unknown"
	}
	total := int64(d.Seconds())
	h := total / 3600
	m := (total % 3600) / 60
	s := total % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}

func printVersion() {
	fmt.Println(version.Full())
}
