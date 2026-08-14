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
