// Package config loads and exposes Zutu Engine configuration via Viper.
package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config holds runtime settings for the engine and CLI.
type Config struct {
	OutputDir      string        `mapstructure:"output_dir"`
	TempDir        string        `mapstructure:"temp_dir"`
	Workers        int           `mapstructure:"workers"`
	MaxRetries     int           `mapstructure:"max_retries"`
	RetryBackoff   time.Duration `mapstructure:"retry_backoff"`
	Timeout        time.Duration `mapstructure:"timeout"`
	UserAgent      string        `mapstructure:"user_agent"`
	FFmpegPath     string        `mapstructure:"ffmpeg_path"`
	FFprobePath    string        `mapstructure:"ffprobe_path"`
	LogLevel       string        `mapstructure:"log_level"`
	ChunkSize      int64         `mapstructure:"chunk_size"`
	AllowOverwrite bool          `mapstructure:"allow_overwrite"`
}

// Default returns a production-sensible default configuration.
func Default() Config {
	return Config{
		OutputDir:      "./downloads",
		TempDir:        "./.zutu-tmp",
		Workers:        4,
		MaxRetries:     3,
		RetryBackoff:   time.Second,
		Timeout:        5 * time.Minute,
		UserAgent:      "ZutuEngine/0.1 (+https://github.com/yuzzothecreator/zutu-engine)",
		FFmpegPath:     "ffmpeg",
		FFprobePath:    "ffprobe",
		LogLevel:       "info",
		ChunkSize:      1 << 20, // 1 MiB
		AllowOverwrite: false,
	}
}

// Load reads configuration from file, environment, and defaults.
// Search paths: ., $HOME/.zutu, /etc/zutu.
func Load(path string) (Config, error) {
	cfg := Default()
	v := viper.New()

	v.SetConfigName("zutu")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("$HOME/.zutu")
	v.AddConfigPath("/etc/zutu")

	if path != "" {
		v.SetConfigFile(path)
	}

	v.SetEnvPrefix("ZUTU")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	setDefaults(v, cfg)

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return cfg, fmt.Errorf("read config: %w", err)
		}
	}

	if err := v.Unmarshal(&cfg); err != nil {
		return cfg, fmt.Errorf("unmarshal config: %w", err)
	}

	if cfg.Workers < 1 {
		cfg.Workers = 1
	}
	if cfg.MaxRetries < 0 {
		cfg.MaxRetries = 0
	}
	if cfg.ChunkSize < 1 {
		cfg.ChunkSize = 1 << 20
	}

	return cfg, nil
}

func setDefaults(v *viper.Viper, cfg Config) {
	v.SetDefault("output_dir", cfg.OutputDir)
	v.SetDefault("temp_dir", cfg.TempDir)
	v.SetDefault("workers", cfg.Workers)
	v.SetDefault("max_retries", cfg.MaxRetries)
	v.SetDefault("retry_backoff", cfg.RetryBackoff)
	v.SetDefault("timeout", cfg.Timeout)
	v.SetDefault("user_agent", cfg.UserAgent)
	v.SetDefault("ffmpeg_path", cfg.FFmpegPath)
	v.SetDefault("ffprobe_path", cfg.FFprobePath)
	v.SetDefault("log_level", cfg.LogLevel)
	v.SetDefault("chunk_size", cfg.ChunkSize)
	v.SetDefault("allow_overwrite", cfg.AllowOverwrite)
}
