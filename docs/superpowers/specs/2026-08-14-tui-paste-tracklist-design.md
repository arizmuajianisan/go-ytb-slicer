# Design: Interactive TUI + paste-able tracklist

- **Date:** 2026-08-14
- **Branch:** `feat/tui-paste-tracklist`
- **Issue:** [#1 — Make tracklist direct copy instead of using a file](https://github.com/arizmuajianisan/go-ytb-slicer/issues/1)

## Problem

Today `go-ytb-slicer` only accepts a tracklist via `-list <file>`. Issue #1
asks for a way to paste the tracklist directly instead of pointing at a file.
Separately, we want a friendlier, interactive way to run the tool: drag the
audio file onto the window and paste the songlist, without memorizing flags —
while fully preserving the existing non-interactive CLI.

## Goals

- Let users paste (or pipe) a tracklist instead of only referencing a file.
- Provide an interactive **TUI** front-end: point at an audio file (via
  drag-to-paste path) and paste the tracklist in one screen, with live slicing
  progress.
- Keep the existing `-file` / `-list` CLI behavior working unchanged.
- Stay within project constraints: **pure Go, zero cgo / C dependencies**,
  cross-compilable from Windows to Linux.

## Non-Goals (YAGNI)

- No native desktop GUI (would require cgo/OpenGL — breaks the pure-Go rule).
- No multi-step wizard — a single-screen form is enough.
- No config files, theming beyond minimal styling, or in-TUI file browser.

## Decisions

| Question | Decision |
| --- | --- |
| GUI vs TUI | **TUI only** (pure Go, in-constraint). |
| TUI framework | **Bubble Tea** (`charmbracelet/bubbletea` + `bubbles` + `lipgloss`) — pure Go, no cgo. |
| Invocation | **Auto**: no args (or `-tui`) launches the TUI; `-file`/`-list` runs today's CLI. |
| CLI paste | **Yes** — add `-list -` (stdin) and `-list-text "<inline>"`, keep `-list <file>`. |
| TUI flow | **Single-screen form** with live progress. |

## Architecture

The core engine stays untouched and UI-agnostic. `parser.Parse(io.Reader)`,
`slicer.Slice`, and `ffmpeg.*` already form a clean engine; the CLI and TUI are
two front-ends over it.

```
main.go            entry point: dispatch CLI vs TUI; resolve tracklist source
├── (cli path)     existing flag handling + new stdin/inline tracklist sources
├── tui/           NEW: Bubble Tea single-screen form
parser/ slicer/ ffmpeg/   unchanged engine (see "Engine tweak" below)
```

New dependencies (all pure Go, no cgo):
`github.com/charmbracelet/bubbletea`, `.../bubbles`, `.../lipgloss`.

## Entry point & tracklist sources

`main.go` dispatch:

- **No args, or explicit `-tui`** → launch TUI.
- **`-file` and/or `-list`/`-list-text` present** → non-interactive CLI (as today).

A shared helper `resolveTracklist` produces an `io.Reader` from exactly one of:

- `-list <file>` — open the file (as today).
- `-list -` — read the full tracklist from **stdin** (pipe or paste + EOF).
- `-list-text "<inline>"` — read the tracklist from the inline string.

Precedence / validation:

- `-list-text` and `-list` are mutually exclusive; supplying both is an error.
- The resulting reader is handed to the existing `parser.Parse`. **No parser
  changes.**

## TUI (single-screen form)

Built with `bubbles/textinput` (audio path, output dir) and `bubbles/textarea`
(tracklist). One screen:

```
┌ go-ytb-slicer ─────────────────────────────┐
│ Audio file  [ ...path... ]  (drag file here)│
│ Tracklist   ┌───────────────────────────┐   │
│             │ 00:00 1. Song            │   │
│             │ 03:26 - 2. Another       │   │  paste multiline
│             └───────────────────────────┘   │
│ Output dir  [ . ]                           │
│                                             │
│ [Tab] next  [Ctrl+S] slice  [Ctrl+C] quit   │
├─────────────────────────────────────────────┤
│ ▸ [2/8] 2 - Another.mp3                      │  live progress
└─────────────────────────────────────────────┘
```

Behavior:

- **Focus:** `Tab` / `Shift+Tab` cycle between the three fields; `Ctrl+C`/`Esc`
  quits.
- **Drag-and-drop** = the user drags the audio file onto the terminal; the
  terminal itself pastes the file path into the focused Audio-file field. We
  just accept text and **strip surrounding quotes** (Windows/`*nix` drag often
  wraps the path in quotes).
- **Ctrl+S (slice):** validate, then run slicing in a background goroutine,
  streaming per-track progress back into the model as Bubble Tea messages.
  - Validation: audio file exists; tracklist parses via `parser.Parse`. On
    failure, render the error inline (red) and stay on the form — no crash.
  - Progress: each `[i/n] name` update and the final "done" line appear in the
    progress area. On completion, show a success summary; allow quit.

### Engine tweak: quiet runner for the TUI

`ffmpeg.ExecRunner` streams ffmpeg stderr straight to `os.Stderr`, which would
corrupt the Bubble Tea screen. The TUI will instead use a **quiet runner** that
captures ffmpeg stderr and surfaces it only inside a returned error. It
implements the existing `ffmpeg.Runner` interface, so `slicer.Slice` is used
unchanged. The CLI keeps using `ExecRunner`.

Progress is delivered through the existing `slicer.Options.Logf` callback: in
TUI mode `Logf` pushes messages onto a channel that a Bubble Tea `tea.Cmd`
drains into `tea.Msg`s. `slicer.Slice` runs in its own goroutine so the UI stays
responsive.

## Error handling

- **CLI:** validation and slicing errors print to stderr and return a non-zero
  exit code (unchanged pattern).
- **TUI:** validation and slicing errors render inline; the program never
  panics out of the alt-screen. Quit always restores the terminal.

## Testing

- Existing `parser`, `slicer`, `ffmpeg` tests remain green (engine unchanged
  apart from the additive quiet runner).
- **New unit tests:**
  - `resolveTracklist`: file source, `-` stdin source, inline `-list-text`
    source, and the mutually-exclusive error.
  - Quiet runner: captures stderr into the error on failure; returns nil on
    success (using a fake/echo command or the existing Runner test seam).
  - TUI model: drive `Model.Update` with synthesized `tea.KeyMsg` / paste
    messages and progress messages — assert focus cycling, quote-stripping of
    the pasted path, validation-error state, and progress rendering. No real
    terminal required.

## Rollout / docs

- Update `README.md` and `CLAUDE.md` usage sections to document: bare-invocation
  TUI, `-tui`, `-list -` (stdin), and `-list-text`.
