package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/arizmuajianisan/go-ytb-slicer/parser"
	"github.com/arizmuajianisan/go-ytb-slicer/slicer"
)

// trackRow is a display-only view of one output-producing track, with its end
// time resolved from the following entry (or EOF for the last track).
type trackRow struct {
	Num     int           // 1-based output number
	Start   time.Duration // absolute start
	End     time.Duration // absolute end (valid unless ToEOF)
	ToEOF   bool          // last track, slices to end of file
	Title   string        // raw title (un-sanitized, for display)
	OutName string        // sanitized output filename
}

// Duration returns the track length, or 0 when it runs to EOF (unknown here).
func (t trackRow) Duration() time.Duration {
	if t.ToEOF {
		return 0
	}
	return t.End - t.Start
}

// buildRows leniently parses the tracklist buffer and resolves each real track's
// end time. End markers (Repeat/End) bound the previous track but produce no row.
// It never errors — malformed lines are skipped so the preview stays live while
// the user types.
func buildRows(text string) []trackRow {
	tracks := parser.ParseLenient(strings.NewReader(text))

	realCount := 0
	for _, t := range tracks {
		if !t.IsEnd {
			realCount++
		}
	}
	if realCount == 0 {
		return nil
	}
	width := len(fmt.Sprintf("%d", realCount))

	var rows []trackRow
	n := 0
	for i, t := range tracks {
		if t.IsEnd {
			continue
		}
		n++
		row := trackRow{Num: n, Start: t.Start, Title: t.Title}
		if i+1 < len(tracks) && tracks[i+1].Start > t.Start {
			row.End = tracks[i+1].Start
		} else if i+1 < len(tracks) {
			// Non-increasing timestamp: keep End == Start (zero-length) rather
			// than dropping the row, so the user sees the problem in the table.
			row.End = t.Start
		} else {
			row.ToEOF = true
		}
		row.OutName = fmt.Sprintf("%0*d - %s.mp3", width, n, slicer.Sanitize(t.Title))
		rows = append(rows, row)
	}
	return rows
}

// totalDuration sums the resolved durations of all rows. Rows running to EOF
// contribute nothing (unknown), so the result is a lower bound in that case.
func totalDuration(rows []trackRow) time.Duration {
	var sum time.Duration
	for _, r := range rows {
		sum += r.Duration()
	}
	return sum
}

// fmtDur formats a duration as MM:SS, or H:MM:SS once it reaches an hour.
func fmtDur(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	total := int(d.Seconds() + 0.5)
	h := total / 3600
	m := (total % 3600) / 60
	s := total % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}

// audioMeta is best-effort metadata about the selected input file.
type audioMeta struct {
	Exists bool
	Name   string
	Format string
	Size   string
}

// statAudio reads cheap filesystem metadata for the audio path. It never blocks
// on decoding; audio duration is derived from the tracklist elsewhere.
func statAudio(path string) audioMeta {
	path = stripQuotes(strings.TrimSpace(path))
	if path == "" {
		return audioMeta{}
	}
	fi, err := os.Stat(path)
	if err != nil || fi.IsDir() {
		return audioMeta{Name: filepath.Base(path)}
	}
	format := strings.TrimPrefix(strings.ToUpper(filepath.Ext(path)), ".")
	if format == "" {
		format = "—"
	}
	return audioMeta{
		Exists: true,
		Name:   filepath.Base(path),
		Format: format,
		Size:   humanSize(fi.Size()),
	}
}

// humanSize renders a byte count with a binary unit suffix.
func humanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for x := n / unit; x >= unit; x /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}

// waveform renders a deterministic pseudo-waveform of the given cell width,
// seeded by the track title so each track has a stable, distinct shape. It is
// decorative only — no real audio analysis is performed.
func waveform(seed string, width int) string {
	if width <= 0 {
		return ""
	}
	bars := []rune("▁▂▃▄▅▆▇█")
	// FNV-1a over the title for a stable seed.
	var h uint32 = 2166136261
	for _, r := range seed {
		h ^= uint32(r)
		h *= 16777619
	}
	var b strings.Builder
	for i := 0; i < width; i++ {
		h ^= h << 13
		h ^= h >> 17
		h ^= h << 5
		b.WriteRune(bars[h%uint32(len(bars))])
	}
	return b.String()
}
