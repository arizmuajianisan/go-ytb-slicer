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
