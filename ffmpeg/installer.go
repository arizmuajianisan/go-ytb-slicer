package ffmpeg

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// winDownloadURL is the Windows amd64 static build (a .zip, decodable with the
// stdlib archive/zip). BtbN publishes a stable "latest" asset name.
const winDownloadURL = "https://github.com/BtbN/FFmpeg-Builds/releases/latest/download/ffmpeg-master-latest-win64-gpl.zip"

// binaryName is the platform-specific ffmpeg executable name.
func binaryName() string {
	if runtime.GOOS == "windows" {
		return "ffmpeg.exe"
	}
	return "ffmpeg"
}

// cacheDir returns the per-user cache directory for the downloaded binary.
func cacheDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "go-ytb-slicer", "ffmpeg", runtime.GOOS+"-"+runtime.GOARCH), nil
}

// cachedBinary returns the path to a previously downloaded binary if it exists.
func cachedBinary() (string, bool) {
	dir, err := cacheDir()
	if err != nil {
		return "", false
	}
	p := filepath.Join(dir, binaryName())
	if info, err := os.Stat(p); err == nil && !info.IsDir() {
		return p, true
	}
	return "", false
}

// Ensure returns a usable ffmpeg path, searching PATH, then the local cache,
// then (on Windows) downloading a build. On non-Windows platforms without a
// system ffmpeg it returns an actionable error.
func Ensure(ctx context.Context) (string, error) {
	if p, err := exec.LookPath("ffmpeg"); err == nil {
		return p, nil
	}
	if p, ok := cachedBinary(); ok {
		return p, nil
	}

	if runtime.GOOS != "windows" {
		return "", fmt.Errorf("ffmpeg not found on PATH; please install it (e.g. `sudo apt install ffmpeg` or `brew install ffmpeg`)")
	}

	dir, err := cacheDir()
	if err != nil {
		return "", err
	}
	dst := filepath.Join(dir, binaryName())
	if err := downloadWindows(ctx, winDownloadURL, dst); err != nil {
		return "", fmt.Errorf("download ffmpeg: %w", err)
	}
	return dst, nil
}

// downloadWindows fetches the zip at url and extracts the ffmpeg.exe entry to
// dst atomically (extract to temp, then rename).
func downloadWindows(ctx context.Context, url, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}

	tmpZip, err := os.CreateTemp(filepath.Dir(dst), "ffmpeg-*.zip")
	if err != nil {
		return err
	}
	tmpZipPath := tmpZip.Name()
	defer os.Remove(tmpZipPath)

	if err := fetch(ctx, url, tmpZip); err != nil {
		tmpZip.Close()
		return err
	}
	if err := tmpZip.Close(); err != nil {
		return err
	}

	return extractFFmpeg(tmpZipPath, dst)
}

// fetch streams url into w, verifying a 200 response.
func fetch(ctx context.Context, url string, w io.Writer) error {
	client := &http.Client{Timeout: 10 * time.Minute}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %s", resp.Status)
	}
	_, err = io.Copy(w, resp.Body)
	return err
}

// extractFFmpeg opens the zip at zipPath, finds the bin/ffmpeg.exe entry, and
// writes it to dst atomically.
func extractFFmpeg(zipPath, dst string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()

	var entry *zip.File
	for _, f := range zr.File {
		name := strings.ToLower(filepath.ToSlash(f.Name))
		if strings.HasSuffix(name, "bin/ffmpeg.exe") || name == "ffmpeg.exe" {
			entry = f
			break
		}
	}
	if entry == nil {
		return fmt.Errorf("ffmpeg.exe not found in archive")
	}

	rc, err := entry.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	tmpOut, err := os.CreateTemp(filepath.Dir(dst), "ffmpeg-bin-*")
	if err != nil {
		return err
	}
	tmpOutPath := tmpOut.Name()
	if _, err := io.Copy(tmpOut, rc); err != nil {
		tmpOut.Close()
		os.Remove(tmpOutPath)
		return err
	}
	if err := tmpOut.Close(); err != nil {
		os.Remove(tmpOutPath)
		return err
	}
	if err := os.Chmod(tmpOutPath, 0o755); err != nil {
		os.Remove(tmpOutPath)
		return err
	}
	if err := os.Rename(tmpOutPath, dst); err != nil {
		os.Remove(tmpOutPath)
		return err
	}
	return nil
}
