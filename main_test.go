package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readAllClose(t *testing.T, rc io.ReadCloser) string {
	t.Helper()
	defer rc.Close()
	b, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	return string(b)
}

func TestResolveTracklistInline(t *testing.T) {
	rc, err := resolveTracklist("", "00:00 Song", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := readAllClose(t, rc); got != "00:00 Song" {
		t.Errorf("got %q", got)
	}
}

func TestResolveTracklistStdin(t *testing.T) {
	rc, err := resolveTracklist("-", "", strings.NewReader("00:00 Song"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := readAllClose(t, rc); got != "00:00 Song" {
		t.Errorf("got %q", got)
	}
}

func TestResolveTracklistFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "list.txt")
	if err := os.WriteFile(path, []byte("00:00 Song"), 0o644); err != nil {
		t.Fatal(err)
	}
	rc, err := resolveTracklist(path, "", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := readAllClose(t, rc); got != "00:00 Song" {
		t.Errorf("got %q", got)
	}
}

func TestResolveTracklistMutuallyExclusive(t *testing.T) {
	if _, err := resolveTracklist("list.txt", "00:00 Song", nil); err == nil {
		t.Fatal("expected error when both -list and -list-text are set")
	}
}

func TestResolveTracklistNone(t *testing.T) {
	if _, err := resolveTracklist("", "", nil); err == nil {
		t.Fatal("expected error when no tracklist source is provided")
	}
}
