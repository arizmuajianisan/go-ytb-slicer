# Youtube Slicer (go-ytb-slicer)

`go-ytb-slicer` is a CLI tool written in Go that splits a single long audio file (MP3) into individual tracks using a provided tracklist with timestamps.

## Project Goal & Key Features

- **FFmpeg Integration:** Automatically detects, downloads, and embeds/installs FFmpeg binaries if not present on the host system.
- **Cross-Platform:** Supports Windows and Linux (Primary development environment: Windows).
- **Flexible Tracklist Parsing:** Handles multiple timestamp formats and delimiters (e.g., `00:00 1. Song Title`, `00:00 - Song Title`, `00:00 Song Title`).
- **Smart End Marker & Duration Truncation:** Treats end markers (e.g., `31:50 Repeat`, `31:50 End`) as a hard stop. If an MP3 continues past the last track list timestamp, slicing terminates at that end timestamp, cutting off trailing loops or extra audio.

## Usage Interface

```bash
go-ytb-slicer -file <audio_file.mp3> -list <tracklist.txt> [-output <output_folder>]

-file: Path to the source MP3 audio file (Required).

-list: Path to the text file containing timestamps and track names (Required).

-output: Folder path to output sliced audio files (Optional. If omitted, files are saved in the current working directory).
```

### Interactive TUI

Running with no arguments (or `-tui`) launches an interactive terminal UI:

    go-ytb-slicer

Drag the audio file onto the terminal to fill the path, paste the tracklist,
set an optional output dir, then press Ctrl+S to slice. Ctrl+C quits.

### Pasting / piping the tracklist (CLI)

- `-list <file>` — read the tracklist from a file (as before).
- `-list -`      — read the tracklist from stdin (pipe or paste).
- `-list-text "<inline>"` — pass the tracklist inline. Mutually exclusive with `-list`.

## Tracklist Format Guidelines

The parser must handle variations like:

```
00:00 1. Stay Spot (Space + Numbering)

03:26 - 2. Good Day Loop (Dash + Space)

06:28 3. Sunshine on Repeat

31:50 Repeat (End marker - signals the end timestamp for the previous track; no output file generated for this line)
```

## Expected Project Architecture

```Plaintext
go-ytb-slicer/
├── main.go # CLI flag parsing & execution entry point
├── parser/
├── parser.go # Parsing logic for timestamp & song name extractions
├── ffmpeg/
│ ├── installer.go # Automatic FFmpeg downloader & dependency check
│ └── exec.go # Command builder and execution wrapper for FFmpeg
└── slicer/
└── slicer.go # Core orchestration logic calculating durations & slicing
```

## Core FFmpeg Logic

Use ffmpeg -ss [start_time] -to [end_time] -i [input.mp3] -c copy [output.mp3] to slice without re-encoding (lightning-fast execution).

For the final track (if no explicit end timestamp is provided), slice from -ss [start_time] to the end of the input file.

## Development & Build Commands

Run project directly:

```Bash
go run main.go -file input.mp3 -list tracklist.txt
```

Build executable:

```Bash
go build -o go-ytb-slicer.exe main.go
```

Cross-compile for Linux (from Windows):

```DOS
set GOOS=linux&& set GOARCH=amd64&& go build -o go-ytb-slicer main.go
```

Run tests:

```Bash
go test ./...
```

## Code Conventions & Standards

Keep zero third-party C dependencies (Pure Go wherever possible, using standard library flag, os/exec, bufio, regexp).

Ensure output filenames are sanitized to prevent illegal characters on Windows (\, /, :, *, ?, ", <, >, |).
