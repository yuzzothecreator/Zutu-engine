package utils_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/yuzzothecreator/zutu-engine/pkg/utils"
)

func TestValidateURL(t *testing.T) {
	t.Parallel()

	if _, err := utils.ValidateURL("https://example.com/a.mp4"); err != nil {
		t.Fatalf("expected valid url, got %v", err)
	}
	if _, err := utils.ValidateURL("ftp://example.com/a"); err == nil {
		t.Fatal("expected scheme error")
	}
	if _, err := utils.ValidateURL("not a url"); err == nil {
		t.Fatal("expected parse error")
	}
	if _, err := utils.ValidateURL(""); err == nil {
		t.Fatal("expected empty error")
	}
}

func TestSafeFilename(t *testing.T) {
	t.Parallel()

	got := utils.SafeFilename(`my/../evil<>file?.mp4`)
	if got == "" || got == "." || got == ".." {
		t.Fatalf("unsafe filename produced: %q", got)
	}
	if filepath.Base(got) != got {
		t.Fatalf("filename contains path components: %q", got)
	}
}

func TestSafeJoin(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	ok, err := utils.SafeJoin(base, "clip.mp4")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(ok) != base && filepath.Clean(filepath.Dir(ok)) != filepath.Clean(base) {
		// On Windows Abs may normalize; ensure prefix.
		rel, relErr := filepath.Rel(base, ok)
		if relErr != nil || len(rel) >= 2 && rel[:2] == ".." {
			t.Fatalf("join escaped base: %s", ok)
		}
	}

	if _, err := utils.SafeJoin(base, "../outside.txt"); err == nil {
		t.Fatal("expected traversal rejection")
	}

	if runtime.GOOS == "windows" {
		if _, err := utils.SafeJoin(base, `C:\Windows\system.ini`); err == nil {
			t.Fatal("expected absolute path rejection")
		}
	} else {
		if _, err := utils.SafeJoin(base, "/etc/passwd"); err == nil {
			t.Fatal("expected absolute path rejection")
		}
	}
}
