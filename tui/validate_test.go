package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStripQuotes(t *testing.T) {
	cases := map[string]string{
		`"C:\a b\song.mp3"`: `C:\a b\song.mp3`,
		`'song.mp3'`:        `song.mp3`,
		`song.mp3`:          `song.mp3`,
		`"unbalanced`:       `"unbalanced`,
		``:                  ``,
	}
	for in, want := range cases {
		if got := stripQuotes(in); got != want {
			t.Errorf("stripQuotes(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestValidateOK(t *testing.T) {
	dir := t.TempDir()
	audio := filepath.Join(dir, "song.mp3")
	if err := os.WriteFile(audio, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	clean, err := validate(`"`+audio+`"`, "00:00 1. Song")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if clean != audio {
		t.Errorf("clean path = %q, want %q", clean, audio)
	}
}

func TestValidateMissingAudio(t *testing.T) {
	if _, err := validate("", "00:00 1. Song"); err == nil {
		t.Error("expected error for empty audio path")
	}
	if _, err := validate("does-not-exist.mp3", "00:00 1. Song"); err == nil {
		t.Error("expected error for nonexistent audio file")
	}
}

func TestValidateBadTracklist(t *testing.T) {
	dir := t.TempDir()
	audio := filepath.Join(dir, "song.mp3")
	if err := os.WriteFile(audio, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := validate(audio, "   "); err == nil {
		t.Error("expected error for empty tracklist")
	}
	if _, err := validate(audio, "not a timestamp"); err == nil {
		t.Error("expected error for unparseable tracklist")
	}
}

func TestValidateRejectsDir(t *testing.T) {
	if _, err := validate(t.TempDir(), "00:00 1. Song"); err == nil {
		t.Error("expected error when audio path is a directory")
	}
	_ = strings.TrimSpace
}
