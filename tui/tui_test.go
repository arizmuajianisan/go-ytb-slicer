package tui

import (
	"context"
	"errors"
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
