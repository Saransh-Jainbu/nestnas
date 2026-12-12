package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Saransh-Jainbu/nestnas/internal/config"
)

func TestSetUserPassword(t *testing.T) {
	st, err := config.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Setup("admin", "oldpassword", filepath.Join(t.TempDir(), "storage"), 1); err != nil {
		t.Fatal(err)
	}

	if err := setUserPassword(st, "admin", "newpassword", "newpassword"); err != nil {
		t.Fatal(err)
	}
	if _, ok := st.Authenticate("admin", "newpassword"); !ok {
		t.Fatal("new password did not authenticate")
	}
	if _, ok := st.Authenticate("admin", "oldpassword"); ok {
		t.Fatal("old password still authenticates")
	}
	if err := setUserPassword(st, "admin", "anotherpassword", "not-the-same"); err != errPasswordMismatch {
		t.Fatalf("mismatch error = %v, want %v", err, errPasswordMismatch)
	}
	if err := setUserPassword(st, "admin", "short", "short"); err != errPasswordTooShort {
		t.Fatalf("short password error = %v, want %v", err, errPasswordTooShort)
	}
	if err := setUserPassword(st, "missing", "newpassword", "newpassword"); err != errUserNotFound {
		t.Fatalf("missing user error = %v, want %v", err, errUserNotFound)
	}
	if normalizeUserName("  ADMIN  ") != "admin" {
		t.Fatal("username was not normalized")
	}
	if _, ok := st.Authenticate("admin", "newpassword"); !ok {
		t.Fatal("invalid reset attempt changed the password")
	}
}

func TestReadPasswordInputBackspaceRemovesFullRune(t *testing.T) {
	got, err := readPasswordInput(strings.NewReader("hé\blo\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got != "hlo" {
		t.Fatalf("password after backspace = %q, want %q", got, "hlo")
	}
}
