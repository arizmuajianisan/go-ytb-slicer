package ffmpeg

import (
	"strings"
	"testing"
	"time"
)

func TestBuildArgsNormal(t *testing.T) {
	args := BuildArgs("in.mp3", "out.mp3", 10*time.Second, 20*time.Second, false)
	got := strings.Join(args, " ")
	want := "-hide_banner -loglevel error -y -ss 10.000 -i in.mp3 -t 20.000 -c copy -map 0 out.mp3"
	if got != want {
		t.Errorf("BuildArgs normal:\n got: %s\nwant: %s", got, want)
	}
}

func TestBuildArgsToEOF(t *testing.T) {
	args := BuildArgs("in.mp3", "out.mp3", 90*time.Second, 0, true)
	got := strings.Join(args, " ")
	want := "-hide_banner -loglevel error -y -ss 90.000 -i in.mp3 -c copy -map 0 out.mp3"
	if got != want {
		t.Errorf("BuildArgs toEOF:\n got: %s\nwant: %s", got, want)
	}
	for _, a := range args {
		if a == "-t" {
			t.Error("toEOF args should not contain -t")
		}
	}
}

func TestFormatDuration(t *testing.T) {
	if got := formatDuration(3*time.Minute + 26*time.Second); got != "206.000" {
		t.Errorf("formatDuration = %q, want 206.000", got)
	}
}
