// Command go-ytb-slicer splits a long MP3 into individual tracks using a
// timestamped tracklist, slicing with FFmpeg (stream copy, no re-encode).
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/arizmuajianisan/go-ytb-slicer/ffmpeg"
	"github.com/arizmuajianisan/go-ytb-slicer/parser"
	"github.com/arizmuajianisan/go-ytb-slicer/slicer"
	"github.com/arizmuajianisan/go-ytb-slicer/tui"
)

// version is set at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	os.Exit(run())
}

func run() int {
	filePath := flag.String("file", "", "path to the source MP3 audio file")
	listPath := flag.String("list", "", "tracklist file path, or '-' to read stdin")
	listText := flag.String("list-text", "", "inline tracklist text (alternative to -list)")
	outputDir := flag.String("output", ".", "folder to write sliced audio files")
	tuiFlag := flag.Bool("tui", false, "launch the interactive TUI")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		return 0
	}

	ctx := context.Background()

	// No CLI inputs (or -tui) launches the interactive TUI.
	if *tuiFlag || (*filePath == "" && *listPath == "" && *listText == "") {
		fmt.Fprintln(os.Stderr, "locating ffmpeg...")
		ffmpegPath, err := ffmpeg.Ensure(ctx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			return 1
		}
		if err := tui.Run(ctx, ffmpegPath); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			return 1
		}
		return 0
	}

	// Non-interactive CLI path.
	if *filePath == "" {
		fmt.Fprintln(os.Stderr, "error: -file is required")
		flag.Usage()
		return 2
	}
	if _, err := os.Stat(*filePath); err != nil {
		fmt.Fprintf(os.Stderr, "error: input file %q: %v\n", *filePath, err)
		return 2
	}

	listReader, err := resolveTracklist(*listPath, *listText, os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 2
	}
	defer listReader.Close()

	tracks, err := parser.Parse(listReader)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: parse tracklist: %v\n", err)
		return 1
	}

	fmt.Fprintln(os.Stderr, "locating ffmpeg...")
	ffmpegPath, err := ffmpeg.Ensure(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	fmt.Fprintf(os.Stderr, "using ffmpeg: %s\n", ffmpegPath)

	err = slicer.Slice(ctx, slicer.Options{
		InputPath:  *filePath,
		OutputDir:  *outputDir,
		FFmpegPath: ffmpegPath,
		Runner:     ffmpeg.ExecRunner{},
		Logf:       func(format string, a ...any) { fmt.Fprintf(os.Stderr, format+"\n", a...) },
	}, tracks)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	return 0
}

// resolveTracklist returns the tracklist as an io.ReadCloser from exactly one
// source: an inline string (listText), stdin (listPath == "-"), or a file path.
// listPath and listText are mutually exclusive. The caller must Close the result.
func resolveTracklist(listPath, listText string, stdin io.Reader) (io.ReadCloser, error) {
	switch {
	case listText != "" && listPath != "":
		return nil, fmt.Errorf("-list and -list-text are mutually exclusive")
	case listText != "":
		return io.NopCloser(strings.NewReader(listText)), nil
	case listPath == "-":
		return io.NopCloser(stdin), nil
	case listPath != "":
		f, err := os.Open(listPath)
		if err != nil {
			return nil, fmt.Errorf("open tracklist: %w", err)
		}
		return f, nil
	default:
		return nil, fmt.Errorf("no tracklist: use -list <file>, -list - (stdin), or -list-text")
	}
}
