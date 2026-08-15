// Package parser extracts timestamps and track titles from a tracklist file.
package parser

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Track is a single parsed tracklist entry, in source order.
type Track struct {
	Start  time.Duration // absolute offset from the start of the audio file
	Title  string        // raw title, un-sanitized
	IsEnd  bool          // end-marker line (e.g. "Repeat"/"End") — produces no output file
	Index  int           // track number from "N." if present, otherwise 0
	LineNo int           // 1-based source line number, for error messages
}

// endMarkers holds titles that mark the end timestamp of the previous track
// without producing an output file of their own. Matched case-insensitively
// against the whole trimmed title, so "Sunshine on Repeat" is a normal track.
var endMarkers = map[string]bool{
	"repeat": true,
	"end":    true,
}

// lineRe matches a tracklist line tolerant of delimiter variations:
//
//	group 1: timestamp   MM:SS or HH:MM:SS
//	optional dash delimiter (ascii hyphen, en-dash, em-dash)
//	group 2: optional track number ("N." or "N)")
//	group 3: title
var lineRe = regexp.MustCompile(`^\s*(\d{1,2}:\d{2}(?::\d{2})?)\s*[-–—]?\s*(?:(\d+)\s*[.)]\s*)?(.+?)\s*$`)

// ParseTimestamp converts "MM:SS" or "HH:MM:SS" into a time.Duration.
func ParseTimestamp(s string) (time.Duration, error) {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) != 2 && len(parts) != 3 {
		return 0, fmt.Errorf("invalid timestamp %q: want MM:SS or HH:MM:SS", s)
	}

	var hours, minutes, seconds int
	var err error
	if len(parts) == 3 {
		if hours, err = strconv.Atoi(parts[0]); err != nil || hours < 0 {
			return 0, fmt.Errorf("invalid hours in timestamp %q", s)
		}
		parts = parts[1:]
	}
	if minutes, err = strconv.Atoi(parts[0]); err != nil || minutes < 0 || minutes > 59 {
		return 0, fmt.Errorf("invalid minutes in timestamp %q", s)
	}
	if seconds, err = strconv.Atoi(parts[1]); err != nil || seconds < 0 || seconds > 59 {
		return 0, fmt.Errorf("invalid seconds in timestamp %q", s)
	}

	return time.Duration(hours)*time.Hour +
		time.Duration(minutes)*time.Minute +
		time.Duration(seconds)*time.Second, nil
}

// parseLine matches a single trimmed, non-blank tracklist line, returning the
// parsed Track and true on success. lineNo is recorded verbatim on the Track.
func parseLine(line string, lineNo int) (Track, bool) {
	m := lineRe.FindStringSubmatch(line)
	if m == nil {
		return Track{}, false
	}
	start, err := ParseTimestamp(m[1])
	if err != nil {
		return Track{}, false
	}
	index := 0
	if m[2] != "" {
		index, _ = strconv.Atoi(m[2]) // regexp guarantees digits
	}
	title := strings.TrimSpace(m[3])
	return Track{
		Start:  start,
		Title:  title,
		IsEnd:  endMarkers[strings.ToLower(title)],
		Index:  index,
		LineNo: lineNo,
	}, true
}

// Parse reads a tracklist and returns entries in source order, including
// end-marker entries (IsEnd == true). Blank lines are skipped.
func Parse(r io.Reader) ([]Track, error) {
	var tracks []Track
	scanner := bufio.NewScanner(r)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		t, ok := parseLine(line, lineNo)
		if !ok {
			return nil, fmt.Errorf("line %d: cannot parse %q", lineNo, line)
		}
		tracks = append(tracks, t)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(tracks) == 0 {
		return nil, fmt.Errorf("tracklist is empty")
	}
	return tracks, nil
}

// ParseLenient reads a tracklist and returns the entries it can parse, silently
// skipping blank and malformed lines. It never returns an error, making it
// suitable for building a live preview while the user is still typing. Each
// returned Track carries its 1-based source LineNo.
func ParseLenient(r io.Reader) []Track {
	var tracks []Track
	scanner := bufio.NewScanner(r)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if t, ok := parseLine(line, lineNo); ok {
			tracks = append(tracks, t)
		}
	}
	return tracks
}
