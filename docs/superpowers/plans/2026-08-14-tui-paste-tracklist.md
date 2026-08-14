# TUI + Paste-able Tracklist Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add an interactive Bubble Tea TUI and paste/pipe-able tracklist sources to `go-ytb-slicer`, while keeping the existing `-file`/`-list` CLI unchanged.

**Architecture:** The pure engine (`parser`, `slicer`, `ffmpeg`) stays untouched except for one additive quiet FFmpeg runner. `main.go` dispatches to either the existing CLI path or a new `tui` package. Tracklist input is generalized to file / stdin / inline string, all funneled through the existing `parser.Parse(io.Reader)`.

**Tech Stack:** Go 1.25.5 stdlib, `charmbracelet/bubbletea` + `bubbles` + `lipgloss` (all pure Go, no cgo), FFmpeg via `os/exec`.

## Global Constraints

- Go version floor: **1.25.5** (per `go.mod`).
- **Pure Go, zero cgo / C dependencies.** New deps must be pure Go (bubbletea/bubbles/lipgloss qualify).
- Must **cross-compile from Windows to Linux** (`GOOS=linux GOARCH=amd64`).
- Prefer standard library where practical (project convention).
- Output filenames stay sanitized for Windows-illegal chars (already handled in `slicer.Sanitize` — do not regress).
- Module path: `github.com/arizmuajianisan/go-ytb-slicer`.
- Existing tests must remain green; new code follows the repo's table-driven, stdlib-`testing` style (no third-party assertion libraries).

---

### Task 1: Quiet FFmpeg runner (`CaptureRunner`)

A runner that captures FFmpeg's stderr into the returned error instead of streaming it to `os.Stderr` (which would corrupt the TUI alt-screen). Implements the existing `ffmpeg.Runner` interface so `slicer.Slice` uses it unchanged.

**Files:**
- Create: `ffmpeg/capture.go`
- Test: `ffmpeg/capture_test.go`

**Interfaces:**
- Consumes: existing `ffmpeg.Runner` interface (`Run(ctx context.Context, ffmpegPath string, args []string) error`).
- Produces: `ffmpeg.CaptureRunner` struct implementing `Runner`; used later by `tui`.

- [ ] **Step 1: Write the failing test**

```go
// ffmpeg/capture_test.go
package ffmpeg

import (
	"context"
	"os"
	"strings"
	"testing"
)

// TestHelperProcess is not a real test. It is re-executed as a subprocess to
// simulate ffmpeg writing to stderr and exiting non-zero. It only acts when the
// last CLI arg is the sentinel "emit-stderr"; otherwise it is a no-op so normal
// test runs ignore it.
func TestHelperProcess(t *testing.T) {
	if len(os.Args) == 0 || os.Args[len(os.Args)-1] != "emit-stderr" {
		return
	}
	os.Stderr.WriteString("boom: bad input\n")
	os.Exit(1)
}

func TestCaptureRunnerCapturesStderr(t *testing.T) {
	err := CaptureRunner{}.Run(
		context.Background(),
		os.Args[0], // re-invoke this test binary as a fake ffmpeg
		[]string{"-test.run=TestHelperProcess", "--", "emit-stderr"},
	)
	if err == nil {
		t.Fatal("expected error from non-zero exit")
	}
	if !strings.Contains(err.Error(), "boom: bad input") {
		t.Errorf("error should include captured stderr, got: %v", err)
	}
}

func TestCaptureRunnerSuccess(t *testing.T) {
	err := CaptureRunner{}.Run(
		context.Background(),
		os.Args[0],
		[]string{"-test.run=TestHelperProcess"}, // no sentinel -> helper is a no-op, exit 0
	)
	if err != nil {
		t.Errorf("expected nil error on success, got %v", err)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./ffmpeg/ -run CaptureRunner -v`
Expected: FAIL — `undefined: CaptureRunner`.

- [ ] **Step 3: Write minimal implementation**

```go
// ffmpeg/capture.go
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
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./ffmpeg/ -v`
Expected: PASS (all ffmpeg tests, including the two new ones).

- [ ] **Step 5: Commit**

```bash
git add ffmpeg/capture.go ffmpeg/capture_test.go
git commit -m "feat(ffmpeg): add CaptureRunner that folds stderr into errors"
```

---

### Task 2: Tracklist source resolver

A helper that turns the three tracklist sources (file / `-` stdin / inline text) into an `io.ReadCloser`, enforcing mutual exclusivity. Lives in `package main`. Added now, wired into `run()` in Task 6.

**Files:**
- Modify: `main.go` (add `resolveTracklist` + imports `io`, `strings`)
- Test: `main_test.go`

**Interfaces:**
- Consumes: `os.Open`, `io.NopCloser`, `strings.NewReader`.
- Produces: `func resolveTracklist(listPath, listText string, stdin io.Reader) (io.ReadCloser, error)`. Caller owns closing the returned reader. Consumed by `run()` in Task 6.

- [ ] **Step 1: Write the failing test**

```go
// main_test.go
package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readAllClose(t *testing.T, rc io.ReadCloser) string {
	t.Helper()
	defer rc.Close()
	b, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	return string(b)
}

func TestResolveTracklistInline(t *testing.T) {
	rc, err := resolveTracklist("", "00:00 Song", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := readAllClose(t, rc); got != "00:00 Song" {
		t.Errorf("got %q", got)
	}
}

func TestResolveTracklistStdin(t *testing.T) {
	rc, err := resolveTracklist("-", "", strings.NewReader("00:00 Song"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := readAllClose(t, rc); got != "00:00 Song" {
		t.Errorf("got %q", got)
	}
}

func TestResolveTracklistFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "list.txt")
	if err := os.WriteFile(path, []byte("00:00 Song"), 0o644); err != nil {
		t.Fatal(err)
	}
	rc, err := resolveTracklist(path, "", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := readAllClose(t, rc); got != "00:00 Song" {
		t.Errorf("got %q", got)
	}
}

func TestResolveTracklistMutuallyExclusive(t *testing.T) {
	if _, err := resolveTracklist("list.txt", "00:00 Song", nil); err == nil {
		t.Fatal("expected error when both -list and -list-text are set")
	}
}

func TestResolveTracklistNone(t *testing.T) {
	if _, err := resolveTracklist("", "", nil); err == nil {
		t.Fatal("expected error when no tracklist source is provided")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test . -run ResolveTracklist -v`
Expected: FAIL — `undefined: resolveTracklist`.

- [ ] **Step 3: Write minimal implementation**

Add to `main.go` (and add `"io"` and `"strings"` to the import block):

```go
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
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test . -run ResolveTracklist -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add main.go main_test.go
git commit -m "feat: resolve tracklist from file, stdin, or inline text"
```

---

### Task 3: TUI pure helpers (`stripQuotes`, `validate`)

Pure, terminal-free helpers the TUI relies on: strip surrounding quotes from a dragged path, and validate the form inputs. No Bubble Tea dependency yet — fully unit-testable.

**Files:**
- Create: `tui/validate.go`
- Test: `tui/validate_test.go`

**Interfaces:**
- Consumes: `parser.Parse` (from `github.com/arizmuajianisan/go-ytb-slicer/parser`).
- Produces:
  - `func stripQuotes(s string) string`
  - `func validate(audioPath, tracklistText string) (cleanPath string, err error)` — returns the quote-stripped, trimmed audio path on success; a user-facing error otherwise. Consumed by the model in Task 5.

- [ ] **Step 1: Write the failing test**

```go
// tui/validate_test.go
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
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./tui/ -v`
Expected: FAIL — package/functions undefined (`stripQuotes`, `validate`).

- [ ] **Step 3: Write minimal implementation**

```go
// tui/validate.go
package tui

import (
	"fmt"
	"os"
	"strings"

	"github.com/arizmuajianisan/go-ytb-slicer/parser"
)

// stripQuotes removes a single matching pair of surrounding single or double
// quotes. Terminals often wrap a dragged file path in quotes.
func stripQuotes(s string) string {
	if len(s) >= 2 {
		first, last := s[0], s[len(s)-1]
		if (first == '"' && last == '"') || (first == '\'' && last == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

// validate cleans and checks the form inputs. On success it returns the
// quote-stripped, trimmed audio path. On failure it returns a user-facing error
// describing the first problem found.
func validate(audioPath, tracklistText string) (string, error) {
	path := stripQuotes(strings.TrimSpace(audioPath))
	if path == "" {
		return "", fmt.Errorf("audio file is required")
	}
	fi, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("audio file %q: %v", path, err)
	}
	if fi.IsDir() {
		return "", fmt.Errorf("audio file %q is a directory", path)
	}
	if strings.TrimSpace(tracklistText) == "" {
		return "", fmt.Errorf("tracklist is empty")
	}
	if _, err := parser.Parse(strings.NewReader(tracklistText)); err != nil {
		return "", fmt.Errorf("tracklist: %v", err)
	}
	return path, nil
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./tui/ -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add tui/validate.go tui/validate_test.go
git commit -m "feat(tui): add stripQuotes and validate helpers"
```

---

### Task 4: TUI model, focus cycling, and view

The Bubble Tea `model`: three fields (audio `textinput`, tracklist `textarea`, output `textinput`), `Tab`/`Shift+Tab` focus cycling, `Ctrl+C`/`Esc` quit, and a `View`. Slicing wiring comes in Task 5. This task adds the Bubble Tea dependencies.

**Files:**
- Create: `tui/tui.go`
- Test: `tui/tui_test.go`
- Modify: `go.mod`, `go.sum` (via `go get`)

**Interfaces:**
- Consumes: `stripQuotes`/`validate` (Task 3); bubbletea/bubbles/lipgloss.
- Produces:
  - field constants `fieldAudio`, `fieldTracklist`, `fieldOutput`, `fieldCount`
  - `state` type with `stateEditing`, `stateSlicing`, `stateDone`
  - `type model struct { ... }` with fields: `ctx context.Context`, `ffmpegPath string`, `audio textinput.Model`, `tracklist textarea.Model`, `output textinput.Model`, `focus int`, `state state`, `errMsg string`, `progress []string`, `progCh chan tea.Msg`
  - `func newModel(ctx context.Context, ffmpegPath string) model`
  - methods `Init() tea.Cmd`, `Update(tea.Msg) (tea.Model, tea.Cmd)`, `View() string`, and `func (m *model) focusField(i int)`
  - message types (declared here, used in Task 5): `type progressMsg string`, `type doneMsg struct{ err error }`

- [ ] **Step 1: Add dependencies**

Run:
```bash
go get github.com/charmbracelet/bubbletea@latest
go get github.com/charmbracelet/bubbles@latest
go get github.com/charmbracelet/lipgloss@latest
go mod tidy
```
Expected: `go.mod`/`go.sum` updated with the three (pure-Go) modules.

- [ ] **Step 2: Write the failing test**

```go
// tui/tui_test.go
package tui

import (
	"context"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func newTestModel() model { return newModel(context.Background(), "ffmpeg") }

func TestInitialFocusIsAudio(t *testing.T) {
	if m := newTestModel(); m.focus != fieldAudio {
		t.Fatalf("focus = %d, want fieldAudio", m.focus)
	}
}

func TestTabCyclesForward(t *testing.T) {
	m := newTestModel()
	want := []int{fieldTracklist, fieldOutput, fieldAudio}
	var cur tea.Model = m
	for i, w := range want {
		next, _ := cur.Update(tea.KeyMsg{Type: tea.KeyTab})
		cur = next
		if got := cur.(model).focus; got != w {
			t.Errorf("after %d tabs focus = %d, want %d", i+1, got, w)
		}
	}
}

func TestShiftTabWrapsToOutput(t *testing.T) {
	m := newTestModel()
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	if got := next.(model).focus; got != fieldOutput {
		t.Errorf("focus = %d, want fieldOutput", got)
	}
}

func TestCtrlCQuits(t *testing.T) {
	m := newTestModel()
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Fatal("expected a quit command")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Errorf("command did not produce tea.QuitMsg")
	}
}

func TestViewMentionsHelp(t *testing.T) {
	if v := newTestModel().View(); v == "" {
		t.Fatal("expected non-empty view")
	}
}
```

- [ ] **Step 3: Run test to verify it fails**

Run: `go test ./tui/ -run 'Focus|Tab|CtrlC|View' -v`
Expected: FAIL — `newModel`/`model` fields undefined.

- [ ] **Step 4: Write minimal implementation**

```go
// tui/tui.go
package tui

import (
	"context"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	fieldAudio = iota
	fieldTracklist
	fieldOutput
	fieldCount
)

type state int

const (
	stateEditing state = iota
	stateSlicing
	stateDone
)

// progressMsg carries one formatted slicer log line into the update loop.
type progressMsg string

// doneMsg signals that slicing finished; err is nil on success.
type doneMsg struct{ err error }

type model struct {
	ctx        context.Context
	ffmpegPath string

	audio     textinput.Model
	tracklist textarea.Model
	output    textinput.Model
	focus     int

	state    state
	errMsg   string
	progress []string
	progCh   chan tea.Msg
}

func newModel(ctx context.Context, ffmpegPath string) model {
	audio := textinput.New()
	audio.Placeholder = "path to .mp3 (drag the file here)"
	audio.Focus()

	ta := textarea.New()
	ta.Placeholder = "00:00 1. First Song\n03:26 - 2. Second Song"
	ta.ShowLineNumbers = false

	out := textinput.New()
	out.SetValue(".")

	return model{
		ctx:        ctx,
		ffmpegPath: ffmpegPath,
		audio:      audio,
		tracklist:  ta,
		output:     out,
		focus:      fieldAudio,
		state:      stateEditing,
	}
}

func (m model) Init() tea.Cmd { return textinput.Blink }

// focusField moves focus to field i (mod fieldCount) and updates blur state.
func (m *model) focusField(i int) {
	m.focus = ((i % fieldCount) + fieldCount) % fieldCount
	m.audio.Blur()
	m.tracklist.Blur()
	m.output.Blur()
	switch m.focus {
	case fieldAudio:
		m.audio.Focus()
	case fieldTracklist:
		m.tracklist.Focus()
	case fieldOutput:
		m.output.Focus()
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			return m, tea.Quit
		case tea.KeyTab:
			if m.state == stateEditing {
				m.focusField(m.focus + 1)
				return m, nil
			}
		case tea.KeyShiftTab:
			if m.state == stateEditing {
				m.focusField(m.focus - 1)
				return m, nil
			}
		case tea.KeyCtrlS:
			if m.state == stateEditing {
				return m.startSlicing()
			}
		}
	case progressMsg:
		m.progress = append(m.progress, string(msg))
		return m, waitForProgress(m.progCh)
	case doneMsg:
		m.state = stateDone
		if msg.err != nil {
			m.errMsg = msg.err.Error()
		}
		return m, nil
	}

	if m.state == stateEditing {
		var cmd tea.Cmd
		switch m.focus {
		case fieldAudio:
			m.audio, cmd = m.audio.Update(msg)
		case fieldTracklist:
			m.tracklist, cmd = m.tracklist.Update(msg)
		case fieldOutput:
			m.output, cmd = m.output.Update(msg)
		}
		return m, cmd
	}
	return m, nil
}

var (
	titleStyle = lipgloss.NewStyle().Bold(true)
	labelStyle = lipgloss.NewStyle().Bold(true)
	errStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
	okStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
	helpStyle  = lipgloss.NewStyle().Faint(true)
)

func (m model) View() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("go-ytb-slicer") + "\n\n")
	b.WriteString(labelStyle.Render("Audio file") + "  (drag the file here)\n")
	b.WriteString(m.audio.View() + "\n\n")
	b.WriteString(labelStyle.Render("Tracklist") + "  (paste; blank lines ok)\n")
	b.WriteString(m.tracklist.View() + "\n\n")
	b.WriteString(labelStyle.Render("Output dir") + "\n")
	b.WriteString(m.output.View() + "\n\n")

	if m.errMsg != "" {
		b.WriteString(errStyle.Render("error: "+m.errMsg) + "\n\n")
	}

	switch m.state {
	case stateEditing:
		b.WriteString(helpStyle.Render("Tab/Shift+Tab: move · Ctrl+S: slice · Ctrl+C: quit"))
	case stateSlicing, stateDone:
		for _, line := range m.progress {
			b.WriteString(line + "\n")
		}
		if m.state == stateDone {
			if m.errMsg == "" {
				b.WriteString(okStyle.Render("Done! Press Ctrl+C to quit."))
			} else {
				b.WriteString(helpStyle.Render("Press Ctrl+C to quit."))
			}
		}
	}
	return b.String()
}
```

Note: `startSlicing` and `waitForProgress` are referenced here but implemented in Task 5. To keep this task compiling and testable on its own, add temporary stubs at the bottom of `tui.go`:

```go
// Temporary stubs — replaced in Task 5.
func (m model) startSlicing() (tea.Model, tea.Cmd) { return m, nil }
func waitForProgress(ch chan tea.Msg) tea.Cmd       { return nil }
```

- [ ] **Step 5: Run test to verify it passes**

Run: `go test ./tui/ -v`
Expected: PASS (validate tests from Task 3 + new model tests).

- [ ] **Step 6: Commit**

```bash
git add go.mod go.sum tui/tui.go tui/tui_test.go
git commit -m "feat(tui): add Bubble Tea form model with focus cycling"
```

---

### Task 5: TUI slicing progress wiring

Replace the Task 4 stubs with real slicing: on `Ctrl+S`, validate, then run `slicer.Slice` in a goroutine using `ffmpeg.CaptureRunner`, streaming `Logf` lines back as `progressMsg` and finishing with `doneMsg`. Add the `Run` entry point.

**Files:**
- Modify: `tui/tui.go` (replace stubs; add `Run`)
- Test: `tui/tui_test.go` (add progress/validation-state tests)

**Interfaces:**
- Consumes: `validate` (Task 3), `ffmpeg.CaptureRunner` (Task 1), `slicer.Slice`/`slicer.Options`, `parser.Parse`.
- Produces:
  - `func (m model) startSlicing() (tea.Model, tea.Cmd)` — real implementation
  - `func waitForProgress(ch chan tea.Msg) tea.Cmd`
  - `func Run(ctx context.Context, ffmpegPath string) error` — consumed by `main.go` in Task 6.

- [ ] **Step 1: Write the failing test**

Add to `tui/tui_test.go`:

```go
import "errors" // add to the existing import block

func TestCtrlSInvalidStaysEditingWithError(t *testing.T) {
	m := newTestModel() // audio path empty -> validation fails
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	mm := next.(model)
	if mm.state != stateEditing {
		t.Errorf("state = %v, want stateEditing", mm.state)
	}
	if mm.errMsg == "" {
		t.Error("expected an error message on invalid submit")
	}
	if cmd != nil {
		t.Error("expected no command on validation failure")
	}
}

func TestProgressMsgAppends(t *testing.T) {
	m := newTestModel()
	m.progCh = make(chan tea.Msg, 1)
	next, _ := m.Update(progressMsg("[1/2] a.mp3"))
	got := next.(model).progress
	if len(got) != 1 || got[0] != "[1/2] a.mp3" {
		t.Errorf("progress = %v, want one line", got)
	}
}

func TestDoneMsgSuccess(t *testing.T) {
	next, _ := newTestModel().Update(doneMsg{err: nil})
	mm := next.(model)
	if mm.state != stateDone || mm.errMsg != "" {
		t.Errorf("state=%v errMsg=%q, want done/no-error", mm.state, mm.errMsg)
	}
}

func TestDoneMsgFailure(t *testing.T) {
	next, _ := newTestModel().Update(doneMsg{err: errors.New("boom")})
	mm := next.(model)
	if mm.state != stateDone || mm.errMsg != "boom" {
		t.Errorf("state=%v errMsg=%q, want done/boom", mm.state, mm.errMsg)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./tui/ -run 'CtrlSInvalid|Progress|Done' -v`
Expected: FAIL — with the Task 4 stub, `TestCtrlSInvalidStaysEditingWithError` fails (stub returns no error message and takes no validation path).

- [ ] **Step 3: Write the implementation**

Remove the temporary stubs from `tui.go` and add the real implementations plus `Run`. Extend the imports with `fmt`, and the project `ffmpeg`, `parser`, and `slicer` packages:

```go
import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/arizmuajianisan/go-ytb-slicer/ffmpeg"
	"github.com/arizmuajianisan/go-ytb-slicer/parser"
	"github.com/arizmuajianisan/go-ytb-slicer/slicer"
)
```

```go
// startSlicing validates the form, then kicks off slicing in a goroutine that
// streams progress back over m.progCh. On validation failure it stays in the
// editing state and shows the error.
func (m model) startSlicing() (tea.Model, tea.Cmd) {
	cleanPath, err := validate(m.audio.Value(), m.tracklist.Value())
	if err != nil {
		m.errMsg = err.Error()
		return m, nil
	}
	m.errMsg = ""
	m.state = stateSlicing
	m.audio.Blur()
	m.tracklist.Blur()
	m.output.Blur()

	// Already validated above, so this parse cannot fail.
	tracks, _ := parser.Parse(strings.NewReader(m.tracklist.Value()))

	outDir := strings.TrimSpace(m.output.Value())
	if outDir == "" {
		outDir = "."
	}

	ch := make(chan tea.Msg, 16)
	m.progCh = ch

	ctx := m.ctx
	ffmpegPath := m.ffmpegPath
	go func() {
		err := slicer.Slice(ctx, slicer.Options{
			InputPath:  cleanPath,
			OutputDir:  outDir,
			FFmpegPath: ffmpegPath,
			Runner:     ffmpeg.CaptureRunner{},
			Logf:       func(f string, a ...any) { ch <- progressMsg(fmt.Sprintf(f, a...)) },
		}, tracks)
		ch <- doneMsg{err: err}
	}()

	return m, waitForProgress(ch)
}

// waitForProgress blocks on the channel and delivers the next message to Update.
func waitForProgress(ch chan tea.Msg) tea.Cmd {
	return func() tea.Msg { return <-ch }
}

// Run launches the interactive TUI. ffmpegPath must already be resolved.
func Run(ctx context.Context, ffmpegPath string) error {
	p := tea.NewProgram(newModel(ctx, ffmpegPath), tea.WithAltScreen())
	_, err := p.Run()
	return err
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./tui/ -v`
Expected: PASS (all tui tests).

- [ ] **Step 5: Commit**

```bash
git add tui/tui.go tui/tui_test.go
git commit -m "feat(tui): wire slicing with live progress via CaptureRunner"
```

---

### Task 6: Dispatch CLI vs TUI in `main.go`

Rewrite `run()` to add `-tui` and `-list-text` flags, launch the TUI when no CLI inputs are given (or `-tui` is set), and use `resolveTracklist` on the CLI path. FFmpeg is resolved before the TUI starts so its "locating/downloading" logs print normally.

**Files:**
- Modify: `main.go`

**Interfaces:**
- Consumes: `resolveTracklist` (Task 2), `tui.Run` (Task 5), existing `ffmpeg.Ensure`, `parser.Parse`, `slicer.Slice`.
- Produces: final `run()` behavior. No new exported symbols.

- [ ] **Step 1: Write the implementation**

Replace the body of `run()` in `main.go` with the following (keep `main()` and the `version` var as-is; ensure the import block includes `"context"`, `"flag"`, `"fmt"`, `"io"`, `"os"`, `"strings"`, plus `ffmpeg`, `parser`, `slicer`, and the new `github.com/arizmuajianisan/go-ytb-slicer/tui`):

```go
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
```

- [ ] **Step 2: Verify it builds and existing tests pass**

Run: `go build ./... && go test ./...`
Expected: builds clean; all tests PASS.

- [ ] **Step 3: Smoke-test the CLI paths (no TUI needed)**

Run (stdin source):
```bash
printf '00:00 1. One\n05:00 2. Two\n' | go run . -file song.mp3 -list -
```
Expected: locates ffmpeg and writes two files (or a clear ffmpeg error if `song.mp3` is absent) — importantly, no flag/parse error, confirming stdin wiring.

Run (mutually-exclusive guard):
```bash
go run . -file song.mp3 -list a.txt -list-text "00:00 x"
```
Expected: exits non-zero with `error: -list and -list-text are mutually exclusive`.

- [ ] **Step 4: Commit**

```bash
git add main.go
git commit -m "feat: launch TUI by default and support -list-text/-list -"
```

---

### Task 7: Update documentation

Document the new invocation modes in `README.md` and `CLAUDE.md`.

**Files:**
- Modify: `README.md`
- Modify: `CLAUDE.md`

**Interfaces:** none (docs only).

- [ ] **Step 1: Update `CLAUDE.md` usage section**

In the "Usage Interface" section, add below the existing flag docs:

```markdown
### Interactive TUI

Running with no arguments (or `-tui`) launches an interactive terminal UI:

    go-ytb-slicer

Drag the audio file onto the terminal to fill the path, paste the tracklist,
set an optional output dir, then press Ctrl+S to slice. Ctrl+C quits.

### Pasting / piping the tracklist (CLI)

- `-list <file>` — read the tracklist from a file (as before).
- `-list -`      — read the tracklist from stdin (pipe or paste).
- `-list-text "<inline>"` — pass the tracklist inline. Mutually exclusive with `-list`.
```

- [ ] **Step 2: Update `README.md`**

Add an equivalent "Interactive TUI" subsection and the three tracklist-source bullets to the usage documentation in `README.md`, matching the file's existing heading style.

- [ ] **Step 3: Commit**

```bash
git add README.md CLAUDE.md
git commit -m "docs: document TUI and paste/pipe tracklist sources"
```

---

### Task 8: Full verification & cross-compile check

Confirm the whole build is green and still cross-compiles to Linux (a project constraint).

**Files:** none.

- [ ] **Step 1: Run the full test suite**

Run: `go test ./...`
Expected: all packages PASS.

- [ ] **Step 2: Build the Windows binary**

Run: `go build -o go-ytb-slicer.exe .`
Expected: builds with no errors.

- [ ] **Step 3: Verify Linux cross-compile (pure-Go / no cgo)**

Run:
```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o /tmp/go-ytb-slicer .
```
Expected: builds cleanly, proving no cgo crept in via the TUI deps.

- [ ] **Step 4: Manual TUI smoke test (human-driven)**

Run: `go run .`
Expected: the form renders; Tab moves between fields; pasting a path and tracklist then Ctrl+S starts slicing with live `[i/n]` progress; Ctrl+C restores the terminal cleanly.

- [ ] **Step 5: Commit any final touch-ups**

```bash
git commit --allow-empty -m "chore: verify TUI + paste tracklist feature complete"
```

---

## Self-Review

**Spec coverage:**
- TUI-only, pure Go → Tasks 4/5/8 (deps are pure Go; cross-compile checked in Task 8). ✓
- Bubble Tea framework → Task 4. ✓
- Auto invocation (no args/`-tui` → TUI; flags → CLI) → Task 6. ✓
- CLI paste: `-list -` stdin + `-list-text` inline, keep `-list <file>` → Tasks 2 & 6. ✓
- Single-screen form (audio/tracklist/output + live progress) → Tasks 4 & 5. ✓
- Drag-to-paste path with quote stripping → Task 3 (`stripQuotes`), surfaced in `validate`/`startSlicing`. ✓
- Quiet runner so ffmpeg stderr doesn't corrupt the TUI → Task 1, used in Task 5. ✓
- Progress via `Logf` → channel → `tea.Msg` → Task 5. ✓
- Inline validation errors, no panics → Tasks 3 & 5. ✓
- Tests: resolver, quiet runner, model via synthesized messages → Tasks 1, 2, 3, 4, 5. ✓
- Docs update → Task 7. ✓
- Engine unchanged apart from additive runner → confirmed (no edits to parser/slicer core). ✓

**Placeholder scan:** No TBD/TODO; every code step has concrete code. The only intentional stubs (Task 4) are explicitly replaced in Task 5. ✓

**Type consistency:** `resolveTracklist(string, string, io.Reader) (io.ReadCloser, error)`, `validate(string, string) (string, error)`, `stripQuotes(string) string`, `CaptureRunner{}.Run(...)`, `Run(context.Context, string) error`, `progressMsg`/`doneMsg`, and model field names are used identically across tasks. ✓
