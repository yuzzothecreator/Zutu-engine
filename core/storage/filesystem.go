package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/yuzzothecreator/zutu-engine/pkg/utils"
)

// Filesystem stores files under a root directory with path traversal protection.
type Filesystem struct {
	root string
}

// NewFilesystem creates storage rooted at dir (created if missing).
func NewFilesystem(dir string) (*Filesystem, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("resolve storage root: %w", err)
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return nil, fmt.Errorf("create storage root: %w", err)
	}
	return &Filesystem{root: abs}, nil
}

// BaseDir returns the storage root.
func (fs *Filesystem) BaseDir() string {
	return fs.root
}

// Save writes file content under the storage root using a safe filename.
func (fs *Filesystem) Save(file File) error {
	name := file.Name
	if name == "" {
		if file.Path != "" {
			name = filepath.Base(file.Path)
		} else {
			return fmt.Errorf("file name is required")
		}
	}
	name = utils.SafeFilename(name)

	dest, err := utils.SafeJoin(fs.root, name)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return fmt.Errorf("create parent dirs: %w", err)
	}

	// Copy from Path if Data is nil.
	if file.Data == nil {
		if file.Path == "" {
			return fmt.Errorf("file data or path is required")
		}
		return copyFile(file.Path, dest)
	}

	tmp := dest + ".partial"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}

	_, copyErr := io.Copy(out, file.Data)
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("write file: %w", copyErr)
	}
	if closeErr != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("close file: %w", closeErr)
	}

	if err := os.Rename(tmp, dest); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("finalize file: %w", err)
	}
	return nil
}

// Delete removes a file relative to (or under) the storage root.
func (fs *Filesystem) Delete(path string) error {
	full, err := fs.resolve(path)
	if err != nil {
		return err
	}
	if err := os.Remove(full); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("delete: %w", err)
	}
	return nil
}

// Exists reports whether path exists under the storage root.
func (fs *Filesystem) Exists(path string) (bool, error) {
	full, err := fs.resolve(path)
	if err != nil {
		return false, err
	}
	_, err = os.Stat(full)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

func (fs *Filesystem) resolve(path string) (string, error) {
	if filepath.IsAbs(path) {
		abs, err := filepath.Abs(path)
		if err != nil {
			return "", err
		}
		rel, err := filepath.Rel(fs.root, abs)
		if err != nil || len(rel) >= 2 && rel[:2] == ".." {
			return "", fmt.Errorf("path outside storage root")
		}
		return abs, nil
	}
	return utils.SafeJoin(fs.root, path)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("open source: %w", err)
	}
	defer in.Close()

	tmp := dst + ".partial"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("create dest: %w", err)
	}

	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(tmp)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmp)
		return closeErr
	}
	return os.Rename(tmp, dst)
}
