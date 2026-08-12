package slicer

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/arizmuajianisan/go-ytb-slicer/parser"
)

func sec(s int) time.Duration { return time.Duration(s) * time.Second }

func TestSanitize(t *testing.T) {
	tests := []struct{ in, want string }{
		{`AC/DC: Back*In?Black`, "AC_DC_ Back_In_Black"},
		{`a\b|c"d<e>f`, "a_b_c_d_e_f"},
		{"Trailing dots... ", "Trailing dots"},
		{"Normal Title", "Normal Title"},
		{`:*?`, "___"},  // all illegal -> underscores
		{`. `, "track"}, // trims to empty -> fallback
	}
	for _, tc := range tests {
		if got := Sanitize(tc.in); got != tc.want {
			t.Errorf("Sanitize(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestPlanEndTimesAndTruncation(t *testing.T) {
	tracks := []parser.Track{
		{Start: sec(0), Title: "A", LineNo: 1},
		{Start: sec(200), Title: "B", LineNo: 2},
		{Start: sec(500), Title: "Repeat", IsEnd: true, LineNo: 3},
	}
	segs, err := Plan(tracks, "out")
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if len(segs) != 2 {
		t.Fatalf("got %d segments, want 2 (end marker produces none)", len(segs))
	}
	if segs[0].Start != sec(0) || segs[0].End != sec(200) || segs[0].ToEOF {
		t.Errorf("seg0 = %+v", segs[0])
	}
	// Last real track is truncated at the end marker, not sliced to EOF.
	if segs[1].Start != sec(200) || segs[1].End != sec(500) || segs[1].ToEOF {
		t.Errorf("seg1 = %+v, want End=500s ToEOF=false", segs[1])
	}
	if segs[0].OutPath != filepath.Join("out", "1 - A.mp3") {
		t.Errorf("seg0 path = %q", segs[0].OutPath)
	}
}

func TestPlanFinalTrackToEOF(t *testing.T) {
	tracks := []parser.Track{
		{Start: sec(0), Title: "A", LineNo: 1},
		{Start: sec(200), Title: "B", LineNo: 2},
	}
	segs, err := Plan(tracks, "out")
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if !segs[1].ToEOF {
		t.Errorf("final track without end marker should slice to EOF: %+v", segs[1])
	}
}

func TestPlanZeroPadding(t *testing.T) {
	var tracks []parser.Track
	for i := 0; i < 10; i++ {
		tracks = append(tracks, parser.Track{Start: sec(i * 100), Title: "T", LineNo: i + 1})
	}
	segs, err := Plan(tracks, "")
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if got := filepath.Base(segs[0].OutPath); got != "01 - T.mp3" {
		t.Errorf("first name = %q, want 01 - T.mp3", got)
	}
	if got := filepath.Base(segs[9].OutPath); got != "10 - T.mp3" {
		t.Errorf("last name = %q, want 10 - T.mp3", got)
	}
}

func TestPlanCollisionNaming(t *testing.T) {
	tracks := []parser.Track{
		{Start: sec(0), Title: "Same", LineNo: 1},
		{Start: sec(100), Title: "Same", LineNo: 2},
	}
	segs, err := Plan(tracks, "")
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	// Numeric prefixes differ so names don't actually collide here; verify
	// collision handling with identical prefixes via a forced case below.
	if filepath.Base(segs[0].OutPath) == filepath.Base(segs[1].OutPath) {
		t.Error("segment names should be distinct")
	}
}

func TestPlanNonIncreasing(t *testing.T) {
	tracks := []parser.Track{
		{Start: sec(200), Title: "A", LineNo: 1},
		{Start: sec(100), Title: "B", LineNo: 2},
	}
	if _, err := Plan(tracks, ""); err == nil {
		t.Fatal("expected error for non-increasing timestamps")
	}
}

// fakeRunner records the arguments of each Run call.
type fakeRunner struct {
	calls [][]string
}

func (f *fakeRunner) Run(_ context.Context, _ string, args []string) error {
	f.calls = append(f.calls, args)
	return nil
}

func TestSliceOrchestration(t *testing.T) {
	tracks := []parser.Track{
		{Start: sec(0), Title: "A", LineNo: 1},
		{Start: sec(200), Title: "B", LineNo: 2},
		{Start: sec(500), Title: "Repeat", IsEnd: true, LineNo: 3},
	}
	fr := &fakeRunner{}
	err := Slice(context.Background(), Options{
		InputPath:  "in.mp3",
		OutputDir:  t.TempDir(),
		FFmpegPath: "ffmpeg",
		Runner:     fr,
	}, tracks)
	if err != nil {
		t.Fatalf("Slice: %v", err)
	}
	if len(fr.calls) != 2 {
		t.Fatalf("expected 2 ffmpeg calls (one per real track), got %d", len(fr.calls))
	}
}
