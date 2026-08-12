package parser

import (
	"strings"
	"testing"
	"time"
)

func sec(s int) time.Duration { return time.Duration(s) * time.Second }

func TestParseTimestamp(t *testing.T) {
	tests := []struct {
		in      string
		want    time.Duration
		wantErr bool
	}{
		{"00:00", 0, false},
		{"03:26", 3*time.Minute + 26*time.Second, false},
		{"31:50", 31*time.Minute + 50*time.Second, false},
		{"1:02:03", time.Hour + 2*time.Minute + 3*time.Second, false},
		{" 05:09 ", 5*time.Minute + 9*time.Second, false},
		{"61:00", 0, true},   // minutes > 59
		{"05:60", 0, true},   // seconds > 59
		{"5", 0, true},       // not enough parts
		{"1:2:3:4", 0, true}, // too many parts
		{"aa:bb", 0, true},
		{"", 0, true},
	}
	for _, tc := range tests {
		got, err := ParseTimestamp(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Errorf("ParseTimestamp(%q): expected error, got %v", tc.in, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseTimestamp(%q): unexpected error %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("ParseTimestamp(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestParseVariants(t *testing.T) {
	input := strings.Join([]string{
		"00:00 1. Stay Spot",          // space + numbering
		"03:26 - 2. Good Day Loop",    // dash + numbering
		"06:28 3. Sunshine on Repeat", // "Repeat" as substring, not end marker
		"09:36 Weekend Frequency",     // no numbering
		"",                            // blank line skipped
		"12:40 – 5. Neon Daydream",    // en-dash delimiter
		"31:50 Repeat",                // end marker
	}, "\n")

	tracks, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(tracks) != 6 {
		t.Fatalf("got %d tracks, want 6", len(tracks))
	}

	want := []Track{
		{Start: sec(0), Title: "Stay Spot", Index: 1, IsEnd: false},
		{Start: sec(206), Title: "Good Day Loop", Index: 2, IsEnd: false},
		{Start: sec(388), Title: "Sunshine on Repeat", Index: 3, IsEnd: false},
		{Start: sec(576), Title: "Weekend Frequency", Index: 0, IsEnd: false},
		{Start: sec(760), Title: "Neon Daydream", Index: 5, IsEnd: false},
		{Start: sec(1910), Title: "Repeat", Index: 0, IsEnd: true},
	}
	for i, w := range want {
		g := tracks[i]
		if g.Start != w.Start || g.Title != w.Title || g.Index != w.Index || g.IsEnd != w.IsEnd {
			t.Errorf("track %d = %+v, want Start=%v Title=%q Index=%d IsEnd=%v",
				i, g, w.Start, w.Title, w.Index, w.IsEnd)
		}
	}
}

func TestParseEndMarkerEnd(t *testing.T) {
	tracks, err := Parse(strings.NewReader("00:00 1. Only Track\n05:00 End"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !tracks[1].IsEnd {
		t.Errorf("expected 'End' to be an end marker")
	}
}

func TestParseMalformedLine(t *testing.T) {
	_, err := Parse(strings.NewReader("00:00 1. Good\nnot a timestamp line"))
	if err == nil {
		t.Fatal("expected error on malformed line")
	}
	if !strings.Contains(err.Error(), "line 2") {
		t.Errorf("error should cite line 2, got: %v", err)
	}
}

func TestParseEmpty(t *testing.T) {
	if _, err := Parse(strings.NewReader("\n  \n")); err == nil {
		t.Fatal("expected error on empty tracklist")
	}
}
