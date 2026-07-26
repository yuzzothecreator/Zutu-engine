// Package storage defines persistence abstractions for processed media files.
package storage

import (
	"io"
	"time"
)

// File represents a file to be persisted by Storage.
type File struct {
	Name    string
	Path    string
	Data    io.Reader
	Size    int64
	ModTime time.Time
}

// Storage persists and removes media files.
type Storage interface {
	Save(file File) error
	Delete(path string) error
	Exists(path string) (bool, error)
	BaseDir() string
}
