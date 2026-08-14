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
