package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestAcquireLockExclusive(t *testing.T) {
	dir := t.TempDir()
	first, err := AcquireLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := AcquireLock(dir); !errors.Is(err, ErrLocked) {
		t.Fatalf("second lock error = %v, want %v", err, ErrLocked)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	third, err := AcquireLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := third.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestAcquireLockDoesNotCreateSettingsDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "missing")
	if _, err := AcquireLock(dir); !os.IsNotExist(err) {
		t.Fatalf("lock error = %v, want missing directory", err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("settings directory stat error = %v, want missing directory", err)
	}
}
