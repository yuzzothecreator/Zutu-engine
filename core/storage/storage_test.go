package storage_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yuzzothecreator/zutu-engine/core/storage"
)

func TestFilesystemSaveDelete(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	fs, err := storage.NewFilesystem(root)
	if err != nil {
		t.Fatal(err)
	}

	src := filepath.Join(t.TempDir(), "clip.mp4")
	if err := os.WriteFile(src, []byte("video"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := fs.Save(storage.File{Name: "clip.mp4", Path: src}); err != nil {
		t.Fatal(err)
	}
	ok, err := fs.Exists("clip.mp4")
	if err != nil || !ok {
		t.Fatalf("exists=%v err=%v", ok, err)
	}

	if err := fs.Delete("clip.mp4"); err != nil {
		t.Fatal(err)
	}
	ok, err = fs.Exists("clip.mp4")
	if err != nil || ok {
		t.Fatalf("expected deleted, exists=%v err=%v", ok, err)
	}
}

func TestFilesystemSanitizesTraversalName(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	fs, err := storage.NewFilesystem(root)
	if err != nil {
		t.Fatal(err)
	}

	// Basename traversal is neutralized to a safe leaf under root.
	if err := fs.Save(storage.File{Name: "../escape.txt", Data: strings.NewReader("x")}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "escape.txt")); err != nil {
		t.Fatalf("expected sanitized file in root: %v", err)
	}

	outside := filepath.Join(filepath.Dir(root), "outside.txt")
	if err := fs.Delete(outside); err == nil {
		t.Fatal("expected delete outside root to fail")
	}
}
