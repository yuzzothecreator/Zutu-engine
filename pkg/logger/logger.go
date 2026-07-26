// Package logger provides a shared zerolog-based logger for Zutu Engine.
package logger

import (
	"io"
	"os"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

var (
	mu     sync.RWMutex
	global zerolog.Logger
)

func init() {
	global = New(os.Stderr, zerolog.InfoLevel)
}

// New creates a console-friendly logger writing to w at the given level.
func New(w io.Writer, level zerolog.Level) zerolog.Logger {
	output := zerolog.ConsoleWriter{
		Out:        w,
		TimeFormat: time.RFC3339,
	}
	return zerolog.New(output).Level(level).With().Timestamp().Caller().Logger()
}

// Set configures the package-level logger.
func Set(l zerolog.Logger) {
	mu.Lock()
	defer mu.Unlock()
	global = l
}

// Get returns a copy of the package-level logger.
func Get() zerolog.Logger {
	mu.RLock()
	defer mu.RUnlock()
	return global
}

// Ctx returns a pointer to a logger snapshot for method chains that need *Logger.
func Ctx() *zerolog.Logger {
	mu.RLock()
	defer mu.RUnlock()
	l := global
	return &l
}

// With returns a child logger with the given key/value pairs.
func With(key string, value any) zerolog.Logger {
	return Get().With().Interface(key, value).Logger()
}
