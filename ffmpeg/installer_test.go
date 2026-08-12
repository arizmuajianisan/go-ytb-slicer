package ffmpeg

import (
	"archive/zip"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// makeZip writes a zip containing the given entries (name -> content) and
// returns its path.
func makeZip(t *testing.T, entries map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "test.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	for name, content := range entries {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return zipPath
}

func TestExtractFFmpeg(t *testing.T) {
	zipPath := makeZip(t, map[string]string{
		"ffmpeg-master/bin/ffmpeg.exe":  "FAKE-BINARY",
		"ffmpeg-master/bin/ffprobe.exe": "other",
		"ffmpeg-master/README.txt":      "readme",
	})
	dst := filepath.Join(t.TempDir(), "ffmpeg.exe")

	if err := extractFFmpeg(zipPath, dst); err != nil {
		t.Fatalf("extractFFmpeg: %v", err)
	}
	got, err := os.ReadFile(dst)
	if err != nil {
		t.Fatalf("read extracted: %v", err)
	}
	if string(got) != "FAKE-BINARY" {
		t.Errorf("extracted content = %q, want FAKE-BINARY", got)
	}
}

func TestExtractFFmpegMissing(t *testing.T) {
	zipPath := makeZip(t, map[string]string{"README.txt": "no binary here"})
	dst := filepath.Join(t.TempDir(), "ffmpeg.exe")
	if err := extractFFmpeg(zipPath, dst); err == nil {
		t.Fatal("expected error when ffmpeg.exe is absent")
	}
}

func TestBinaryName(t *testing.T) {
	want := "ffmpeg"
	if runtime.GOOS == "windows" {
		want = "ffmpeg.exe"
	}
	if got := binaryName(); got != want {
		t.Errorf("binaryName() = %q, want %q", got, want)
	}
}

func TestCacheDir(t *testing.T) {
	dir, err := cacheDir()
	if err != nil {
		t.Fatalf("cacheDir: %v", err)
	}
	if !filepath.IsAbs(dir) {
		t.Errorf("cacheDir not absolute: %q", dir)
	}
}
