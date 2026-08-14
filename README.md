# go-ytb-slicer

[![CI](https://github.com/arizmuajianisan/go-ytb-slicer/actions/workflows/ci.yml/badge.svg)](https://github.com/arizmuajianisan/go-ytb-slicer/actions/workflows/ci.yml)
[![Release](https://github.com/arizmuajianisan/go-ytb-slicer/actions/workflows/release.yml/badge.svg)](https://github.com/arizmuajianisan/go-ytb-slicer/actions/workflows/release.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/arizmuajianisan/go-ytb-slicer.svg)](https://pkg.go.dev/github.com/arizmuajianisan/go-ytb-slicer)

A small, dependency-light CLI written in Go that splits one long MP3 (for
example a "full album" or "study mix" ripped from YouTube) into individual
tracks, using a tracklist with timestamps.

Slicing uses FFmpeg's stream copy (`-c copy`), so it's near-instant and
lossless — no re-encoding.

## Features

- **Zero-config FFmpeg** — detects `ffmpeg` on your `PATH`; on Windows it
  automatically downloads a static build to a per-user cache if none is found.
- **Flexible tracklist parsing** — tolerates common formats and delimiters:
  `00:00 1. Title`, `03:26 - 2. Title`, `06:28 Title`, plus `HH:MM:SS`.
- **End-marker truncation** — a trailing `Repeat` / `End` line is treated as a
  hard stop, so trailing loops or padding are cut off instead of being written.
- **Safe filenames** — titles are sanitized of characters that are illegal on
  Windows (`\ / : * ? " < > |`), and duplicate names get ` (2)`, ` (3)`, … .
- **Cross-platform** — Windows and Linux (macOS builds work too if you have
  FFmpeg installed).

## Installation

### Download a release

Grab a prebuilt archive from the [Releases](https://github.com/arizmuajianisan/go-ytb-slicer/releases)
page, extract it, and put the binary somewhere on your `PATH`.

### Build from source

Requires Go 1.25+.

```bash
go install github.com/arizmuajianisan/go-ytb-slicer@latest
```

Or clone and build:

```bash
git clone https://github.com/arizmuajianisan/go-ytb-slicer.git
cd go-ytb-slicer
go build -o go-ytb-slicer .
```

## FFmpeg

FFmpeg is the only runtime dependency.

- **Linux / macOS** — install it yourself: `sudo apt install ffmpeg` or
  `brew install ffmpeg`.
- **Windows** — if FFmpeg isn't on your `PATH`, the tool downloads a static
  build from [BtbN/FFmpeg-Builds](https://github.com/BtbN/FFmpeg-Builds) into
  your user cache directory on first run.

## Usage

```bash
go-ytb-slicer -file <audio_file.mp3> -list <tracklist.txt> [-output <folder>]
```

| Flag      | Required | Description                                               |
| --------- | -------- | --------------------------------------------------------- |
| `-file`   | yes      | Path to the source MP3.                                   |
| `-list`   | yes      | Path to the tracklist text file.                          |
| `-output` | no       | Folder for the sliced files (default: current directory). |

### Example

```bash
go-ytb-slicer -file "groove-jazz-mix.mp3" -list songlist.txt -output out/
```

Output files are numbered and zero-padded so they sort correctly:

```
out/
├── 1 - Stay Spot.mp3
├── 2 - Good Day Loop.mp3
└── 3 - Sunshine on Repeat.mp3
```

### Interactive TUI

Run with no arguments (or `-tui`) to launch an interactive terminal UI:

```bash
go-ytb-slicer
```

Drag the audio file onto the terminal to fill the path, paste the tracklist,
set an optional output directory, then press Ctrl+S to slice. Press Ctrl+C to quit.

## Tracklist format

One entry per line — `timestamp` then `title`. The parser is lenient about the
separator and optional track numbering:

```
00:00 1. Stay Spot           # space + numbering
03:26 - 2. Good Day Loop     # dash + numbering
06:28 3. Sunshine on Repeat  # space + numbering
31:50 Repeat                 # end marker — no file produced
```

- Timestamps may be `MM:SS` or `HH:MM:SS`.
- Separators can be a space or a dash (`-`, `–`, `—`).
- Track numbers (`1.`, `2)`) are optional.
- Timestamps must be strictly increasing.
- A final `Repeat` or `End` line sets the end time of the previous track and
  produces no output file. Without it, the last track runs to the end of the
  input file.

### Tracklist sources (CLI)

You can provide the tracklist in three ways:

- `-list <file>` — read the tracklist from a file (the standard method).
- `-list -`      — read the tracklist from stdin (pipe or paste).
- `-list-text "<inline>"` — pass the tracklist inline as a string; mutually exclusive with `-list`.

## Development

```bash
# Run directly
go run . -file input.mp3 -list tracklist.txt

# Run tests
go test ./...

# Vet + format check
go vet ./...
gofmt -l .

# Build
go build -o go-ytb-slicer .

# Cross-compile for Linux from Windows
GOOS=linux GOARCH=amd64 go build -o go-ytb-slicer .
```

### Project layout

```
go-ytb-slicer/
├── main.go            # CLI flag parsing & entry point
├── parser/            # timestamp & title extraction
├── ffmpeg/            # FFmpeg detection/download + command builder & runner
└── slicer/            # planning durations & orchestrating the slice
```

## Continuous integration

- **`ci.yml`** — on every push and pull request: runs `gofmt`, `go vet`, and
  `go test ./...` on Linux, Windows, and macOS.
- **`release.yml`** — on a `v*` tag: cross-compiles binaries for Linux and
  Windows (amd64 + arm64), packages them as `.tar.gz` / `.zip` with checksums,
  and attaches them to a GitHub Release.

To cut a release:

```bash
git tag v1.0.0
git push origin v1.0.0
```

## License

See [LICENSE](LICENSE).
