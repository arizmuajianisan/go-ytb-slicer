package ffmpeg

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// CaptureRunner runs FFmpeg with stderr captured into a buffer rather than
// streamed to os.Stderr. On failure it folds the captured stderr into the
// returned error. Use it when a live TUI owns the terminal.
type CaptureRunner struct{}

// Run executes ffmpegPath with args, surfacing captured stderr only on error.
func (CaptureRunner) Run(ctx context.Context, ffmpegPath string, args []string) error {
	cmd := exec.CommandContext(ctx, ffmpegPath, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return fmt.Errorf("ffmpeg: %s: %w", msg, err)
		}
		return fmt.Errorf("ffmpeg %v: %w", args, err)
	}
	return nil
}
