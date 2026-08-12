// Package ffmpeg builds and runs FFmpeg commands and ensures a usable binary
// is available (detecting an existing install or downloading one on Windows).
package ffmpeg

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"
)

// Runner executes an FFmpeg invocation. It is an interface so the slicer can be
// tested without spawning a real process.
type Runner interface {
	Run(ctx context.Context, ffmpegPath string, args []string) error
}

// ExecRunner runs FFmpeg via os/exec, streaming its stderr to the console.
type ExecRunner struct{}

// Run executes ffmpegPath with the given args.
func (ExecRunner) Run(ctx context.Context, ffmpegPath string, args []string) error {
	cmd := exec.CommandContext(ctx, ffmpegPath, args...)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ffmpeg %v: %w", args, err)
	}
	return nil
}

// formatDuration renders a duration as seconds with millisecond precision,
// e.g. 206.000, which FFmpeg accepts unambiguously across versions.
func formatDuration(d time.Duration) string {
	return fmt.Sprintf("%.3f", d.Seconds())
}

// BuildArgs builds FFmpeg arguments to stream-copy a slice of input to output.
//
// Normal: -ss <start> -i <input> -t <dur> -c copy -map 0 <output>
// ToEOF:  -ss <start> -i <input>          -c copy -map 0 <output>
//
// -ss before -i uses fast input seeking; -t <duration> is used instead of -to
// because -to combined with input-side -ss is interpreted inconsistently across
// FFmpeg versions.
func BuildArgs(input, output string, start, dur time.Duration, toEOF bool) []string {
	args := []string{
		"-hide_banner",
		"-loglevel", "error",
		"-y",
		"-ss", formatDuration(start),
		"-i", input,
	}
	if !toEOF {
		args = append(args, "-t", formatDuration(dur))
	}
	args = append(args, "-c", "copy", "-map", "0", output)
	return args
}
