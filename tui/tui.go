package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/arizmuajianisan/go-ytb-slicer/ffmpeg"
	"github.com/arizmuajianisan/go-ytb-slicer/parser"
	"github.com/arizmuajianisan/go-ytb-slicer/slicer"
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

	width, height int // last known terminal size (0 until first WindowSizeMsg)
	selected      int // highlighted row in the tracklist table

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
	ta.Placeholder = "00:00 - 1. First Song\n03:26 - 2. Second Song\n07:42 - 3. Third Song"
	ta.ShowLineNumbers = false
	ta.SetHeight(defaultTracklistHeight)

	out := textinput.New()
	out.SetValue("./output")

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
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.layout()
		return m, nil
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
		case tea.KeyUp, tea.KeyDown:
			// While editing the tracklist, arrows drive the table selection
			// (and the right-hand preview) rather than the textarea cursor.
			if m.state == stateEditing && m.focus == fieldTracklist {
				m.moveSelection(msg.Type)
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

// rows returns the current live-parsed track table.
func (m model) rows() []trackRow { return buildRows(m.tracklist.Value()) }

// moveSelection nudges the highlighted table row up or down, clamped to range.
func (m *model) moveSelection(k tea.KeyType) {
	n := len(m.rows())
	if n == 0 {
		m.selected = 0
		return
	}
	if k == tea.KeyUp {
		m.selected--
	} else {
		m.selected++
	}
	if m.selected < 0 {
		m.selected = 0
	}
	if m.selected >= n {
		m.selected = n - 1
	}
}

// layout sizes the embedded input components to the current terminal width and
// active breakpoint. It is a no-op until the first WindowSizeMsg arrives.
func (m *model) layout() {
	if m.width == 0 {
		return
	}
	lw, cw, _ := columnWidths(m.width)
	inner := func(w int) int { // inner text width inside a padded, bordered panel
		x := w - 4
		if x < 8 {
			x = 8
		}
		return x
	}
	m.audio.Width = inner(lw)
	m.output.Width = inner(lw)
	m.tracklist.SetWidth(inner(cw))
	m.tracklist.SetHeight(tracklistHeight(m.height))
}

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
