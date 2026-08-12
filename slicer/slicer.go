// Package slicer turns parsed tracks into concrete audio segments and drives
// FFmpeg to write each one to disk.
package slicer

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/arizmuajianisan/go-ytb-slicer/ffmpeg"
	"github.com/arizmuajianisan/go-ytb-slicer/parser"
)

// Segment is a concrete slice to be produced as one output file.
type Segment struct {
	Title   string        // sanitized title
	Start   time.Duration // absolute start offset
	End     time.Duration // absolute end offset (ignored when ToEOF)
	ToEOF   bool          // slice to the physical end of the input file
	OutPath string        // absolute output file path
}

// Options configures a Slice run.
type Options struct {
	InputPath  string
	OutputDir  string
	FFmpegPath string
	Runner     ffmpeg.Runner
	Logf       func(string, ...any)
}

// illegal are the characters that are invalid in Windows filenames.
const illegal = `\/:*?"<>|`

// Sanitize replaces Windows-illegal characters with '_' and trims trailing
// dots and spaces (also illegal at the end of a Windows filename).
func Sanitize(title string) string {
	var b strings.Builder
	for _, r := range title {
		if strings.ContainsRune(illegal, r) {
			b.WriteRune('_')
		} else {
			b.WriteRune(r)
		}
	}
	out := strings.TrimRight(b.String(), " .")
	if out == "" {
		out = "track"
	}
	return out
}

// Plan converts parsed tracks (in source order, including end markers) into
// output segments. It is pure: no filesystem or process access.
//
// Each real track ends at the start of the next entry (real track or end
// marker). The final real track ends at a trailing end marker if present
// (truncation), otherwise it slices to EOF. Timestamps must be strictly
// increasing.
func Plan(tracks []parser.Track, outputDir string) ([]Segment, error) {
	// Count real (output-producing) tracks to size the zero-padded prefix.
	realCount := 0
	for _, t := range tracks {
		if !t.IsEnd {
			realCount++
		}
	}
	if realCount == 0 {
		return nil, fmt.Errorf("tracklist contains no playable tracks")
	}
	width := len(fmt.Sprintf("%d", realCount))

	seen := map[string]bool{}
	var segments []Segment
	n := 0
	for i, t := range tracks {
		if t.IsEnd {
			continue
		}
		n++

		seg := Segment{
			Title: Sanitize(t.Title),
			Start: t.Start,
		}

		if i+1 < len(tracks) {
			next := tracks[i+1]
			if next.Start <= t.Start {
				return nil, fmt.Errorf("line %d: timestamp %v is not before next entry's %v (line %d)",
					t.LineNo, t.Start, next.Start, next.LineNo)
			}
			seg.End = next.Start
		} else {
			seg.ToEOF = true
		}

		name := fmt.Sprintf("%0*d - %s.mp3", width, n, seg.Title)
		name = uniqueName(name, seen)
		seg.OutPath = filepath.Join(outputDir, name)
		segments = append(segments, seg)
	}
	return segments, nil
}

// uniqueName appends " (2)", " (3)", ... before the extension until the name is
// unused, recording the chosen name in seen.
func uniqueName(name string, seen map[string]bool) string {
	key := strings.ToLower(name)
	if !seen[key] {
		seen[key] = true
		return name
	}
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for i := 2; ; i++ {
		cand := fmt.Sprintf("%s (%d)%s", base, i, ext)
		if !seen[strings.ToLower(cand)] {
			seen[strings.ToLower(cand)] = true
			return cand
		}
	}
}

// Slice plans the segments and runs FFmpeg to produce each output file.
func Slice(ctx context.Context, opts Options, tracks []parser.Track) error {
	segments, err := Plan(tracks, opts.OutputDir)
	if err != nil {
		return err
	}

	if opts.OutputDir != "" {
		if err := os.MkdirAll(opts.OutputDir, 0o755); err != nil {
			return fmt.Errorf("create output dir: %w", err)
		}
	}

	logf := opts.Logf
	if logf == nil {
		logf = func(string, ...any) {}
	}

	for i, seg := range segments {
		dur := seg.End - seg.Start
		args := ffmpeg.BuildArgs(opts.InputPath, seg.OutPath, seg.Start, dur, seg.ToEOF)
		logf("[%d/%d] %s", i+1, len(segments), filepath.Base(seg.OutPath))
		if err := opts.Runner.Run(ctx, opts.FFmpegPath, args); err != nil {
			return fmt.Errorf("slice %q: %w", seg.Title, err)
		}
	}
	logf("done: %d tracks written to %s", len(segments), opts.OutputDir)
	return nil
}
