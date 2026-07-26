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
	"github.com/yuzzothecreator/zutu-engine/pkg/version"

	// Register built-in extractor plugins.
	_ "github.com/yuzzothecreator/zutu-engine/plugins"
)

var (
	cfgFile   string
	outputDir string
	logLevel  string
	workers   int
)

// rootCmd is the base command.
var rootCmd = &cobra.Command{
	Use:           "zutu",
	Short:         "Zutu Engine — the engine behind modern media tools",
	Long:          "Zutu is a high-performance modular media processing engine.\nUse it to analyze, download, and process media from the command line.",
	SilenceUsage:  true,
	SilenceErrors: true,
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default: ./zutu.yaml)")
	rootCmd.PersistentFlags().StringVarP(&outputDir, "output", "o", "", "output directory")
	rootCmd.PersistentFlags().StringVar(&logLevel, "log-level", "", "log level (debug|info|warn|error)")
	rootCmd.PersistentFlags().IntVar(&workers, "workers", 0, "concurrent download workers")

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
	fmt.Println(version.String())
}
