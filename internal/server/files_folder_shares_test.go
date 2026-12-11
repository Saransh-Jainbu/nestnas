package server

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Saransh-Jainbu/nestnas/internal/config"
)

func TestShareTarget(t *testing.T) {
	root := t.TempDir()
	folder := filepath.Join(root, "photos")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	grant := config.FolderShare{Path: "photos"}
	for _, tc := range []struct {
		input string
		want  string
	}{
		{"", "/photos"},
		{"holiday/pic.jpg", "/photos/holiday/pic.jpg"},
		{"../private", ""},
		{"nested/../pic.jpg", ""},
		{".trash", ""},
		{"nested/.upload-test.part", ""},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, ok := shareTarget(root, grant, tc.input)
			if ok != (tc.want != "") || got != tc.want {
				t.Fatalf("shareTarget(%q) = %q, %t, want %q", tc.input, got, ok, tc.want)
			}
		})
	}
}

func TestShareTargetRejectsLinks(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"photos", "private"} {
		if err := os.Mkdir(filepath.Join(root, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(root, "private"), filepath.Join(root, "photos", "link")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if _, ok := shareTarget(root, config.FolderShare{Path: "photos"}, "link/file"); ok {
		t.Fatal("accepted a symlink into the owner's unshared folder")
	}
}
