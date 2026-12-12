package app

import (
	"errors"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/Saransh-Jainbu/nestnas/internal/config"
)

func TestInstanceHoldsSettingsLock(t *testing.T) {
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := probe.Addr().(*net.TCPAddr).Port
	if err := probe.Close(); err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	instance, err := Start(Options{
		Home:      home,
		Port:      port,
		TLSPort:   -1,
		SetupPort: -1,
		Listen:    "127.0.0.1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := config.AcquireLock(home); !errors.Is(err, config.ErrLocked) {
		t.Fatalf("settings lock error = %v, want %v", err, config.ErrLocked)
	}
	if err := instance.Close(); err != nil {
		t.Fatal(err)
	}
	lock, err := config.AcquireLock(home)
	if err != nil {
		t.Fatal(err)
	}
	if err := lock.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestCloseReleasesSettingsLockAfterShutdownTimeout(t *testing.T) {
	home := t.TempDir()
	settingsLock, err := config.AcquireLock(home)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		_ = settingsLock.Close()
		t.Fatal(err)
	}
	entered := make(chan struct{})
	release := make(chan struct{})
	srv := &http.Server{Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		close(entered)
		<-release
	})}
	serveDone := make(chan struct{})
	go func() {
		defer close(serveDone)
		_ = srv.Serve(listener)
	}()
	requestDone := make(chan struct{})
	go func() {
		defer close(requestDone)
		_, _ = http.Get("http://" + listener.Addr().String())
	}()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		close(release)
		_ = srv.Close()
		_ = settingsLock.Close()
		t.Fatal("request did not reach the handler")
	}

	instance := &Instance{srvs: []*http.Server{srv}, settings: settingsLock}
	if err := instance.Close(); err == nil {
		close(release)
		t.Fatal("Close succeeded despite a timed-out shutdown")
	}
	nextLock, err := config.AcquireLock(home)
	if err != nil {
		close(release)
		t.Fatalf("settings lock was not released after shutdown failure: %v", err)
	}
	if err := nextLock.Close(); err != nil {
		close(release)
		t.Fatal(err)
	}
	close(release)
	select {
	case <-requestDone:
	case <-time.After(5 * time.Second):
		t.Fatal("request handler did not exit")
	}
	select {
	case <-serveDone:
	case <-time.After(5 * time.Second):
		t.Fatal("HTTP server did not stop")
	}
}
