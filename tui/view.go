package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Layout sizing constants.
const (
	defaultTracklistHeight = 8  // textarea rows before the first resize
	minTracklistHeight     = 6  // never shrink the paste area below this
	maxTableRows           = 12 // visible rows in the tracklist table window
	gap                    = "  "

	// Breakpoints (terminal columns).
	bpWide   = 120 // three columns side by side
	bpMedium = 96  // left + center on top, preview below
)

// columnWidths returns the outer widths of the left/center/right panels for the
// current terminal width. Values already account for the two-space gaps so the
// three panels plus gaps sum to (roughly) the terminal width.
func columnWidths(w int) (left, center, right int) {
	if w <= 0 {
		w = 100
	}
	switch {
	case w >= bpWide:
		left, right = 32, 36
		center = w - left - right - 4 // two gaps
		if center < 32 {
			center = 32
		}
	case w >= bpMedium:
		left = 32
		center = w - left - 2 // one gap
		right = w             // full-width row of its own, below
	default:
		left, center, right = w, w, w
	}
	return
}

// tracklistHeight sizes the paste/edit textarea to the terminal height.
func tracklistHeight(h int) int {
	if h == 0 {
		return defaultTracklistHeight
	}
	n := h - 22 // header + meta + bottom section + footer overhead
	if n < minTracklistHeight {
		n = minTracklistHeight
	}
	if n > 14 {
		n = 14
	}
	return n
}

// View renders the whole application for the current state and terminal size.
func (m model) View() string {
	w := m.width
	if w == 0 {
		w = 100
	}
	header := m.headerView(w)
	footer := footerView(w)

	var body string
	if m.state == stateEditing {
		body = m.editView(w)
	} else {
		body = m.runView(w)
	}
	return lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
}

// ---- header -------------------------------------------------------------

// logoMark is a compact vinyl + waveform + scissors glyph echoing the brand art.
func logoMark() string {
	return styCyan.Render("◉") + styAccent.Render("▁▃▅▇") + styText.Render("✂")
}

func (m model) headerView(w int) string {
	brand := logoMark() + "  " + styBrand.Render("go-ytb-") + styBrandAccent.Render("slicer")
	subtitle := stySubtitle.Render("Slice compilation audio into single songs")
	left := lipgloss.JoinVertical(lipgloss.Left, brand, subtitle)

	label, col := m.status()
	badge := statusBadge(label, col)

	lw := lipgloss.Width(left)
	bw := lipgloss.Width(badge)
	pad := w - lw - bw - 2
	if pad < 1 {
		pad = 1
	}
	row := left + strings.Repeat(" ", pad) + badge
	rule := styMuted.Render(strings.Repeat("─", max(1, w-2)))
	return lipgloss.JoinVertical(lipgloss.Left, "", row, rule)
}

// status reports the top-right badge label and colour for the current model.
func (m model) status() (string, lipgloss.Color) {
	switch m.state {
	case stateSlicing:
		return "SLICING", colAccent
	case stateDone:
		if m.errMsg != "" {
			return "ERROR", colError
		}
		return "DONE", colSuccess
	}
	if m.ready() {
		return "READY", colSuccess
	}
	return "SET UP", colWarn
}

// ready reports whether the form has everything needed to slice.
func (m model) ready() bool {
	return statAudio(m.audio.Value()).Exists && len(m.rows()) > 0
}

// ---- editing view -------------------------------------------------------

func (m model) editView(w int) string {
	lw, cw, rw := columnWidths(w)
	left := m.leftColumn(lw)
	center := m.centerColumn(cw)
	right := m.rightColumn(rw)
	bottom := m.bottomSection(w)

	switch {
	case w >= bpWide:
		cols := lipgloss.JoinHorizontal(lipgloss.Top, left, gap, center, gap, right)
		return lipgloss.JoinVertical(lipgloss.Left, cols, "", bottom)
	case w >= bpMedium:
		top := lipgloss.JoinHorizontal(lipgloss.Top, left, gap, center)
		return lipgloss.JoinVertical(lipgloss.Left, top, "", right, "", bottom)
	default:
		return lipgloss.JoinVertical(lipgloss.Left, left, "", center, "", right, "", bottom)
	}
}

// leftColumn stacks the INPUT FILE and OUTPUT DIRECTORY panels.
func (m model) leftColumn(w int) string {
	inner := w - 4

	meta := statAudio(m.audio.Value())
	var fileBody strings.Builder
	fileBody.WriteString(m.audio.View() + "\n")
	if meta.Exists {
		fileBody.WriteString(stySuccess.Render("✓ ") + styText.Render(truncate(meta.Name, inner-2)) + "\n")
		fileBody.WriteString(metaRow("Format", meta.Format, inner) + "\n")
		fileBody.WriteString(metaRow("Size", meta.Size, inner))
		if n := len(m.rows()); n > 0 {
			fileBody.WriteString("\n" + metaRow("Tracks", fmt.Sprintf("%d", n), inner))
		}
	} else if strings.TrimSpace(m.audio.Value()) != "" {
		fileBody.WriteString(styError.Render("✗ file not found"))
	} else {
		fileBody.WriteString(styMuted.Render("drag the audio file here"))
	}
	filePanel := panel("INPUT FILE", fileBody.String(), w, m.focus == fieldAudio)

	var outBody strings.Builder
	outBody.WriteString(m.output.View() + "\n")
	out := strings.TrimSpace(m.output.Value())
	if out == "" {
		out = "."
	}
	outBody.WriteString(stySuccess.Render("✓ ") + styText.Render(truncate(out, inner-2)))
	outPanel := panel("OUTPUT DIRECTORY", outBody.String(), w, m.focus == fieldOutput)

	return lipgloss.JoinVertical(lipgloss.Left, filePanel, "", outPanel)
}

// centerColumn shows the live track table above the paste/edit area.
func (m model) centerColumn(w int) string {
	inner := w - 4
	rows := m.rows()
	sel := clampSel(m.selected, len(rows))

	table := m.tableView(rows, sel, inner)
	editHint := styMuted.Render("paste or edit tracklist below")
	body := table + "\n" + styMuted.Render(strings.Repeat("╌", inner)) + "\n" +
		editHint + "\n" + m.tracklist.View()
	return panel("TRACKLIST", body, w, m.focus == fieldTracklist)
}

// tableView renders the "# START TITLE" table with a scrolling window and a
// strong blue highlight on the selected row.
func (m model) tableView(rows []trackRow, sel, inner int) string {
	if len(rows) == 0 {
		return styMuted.Render("no tracks yet — paste a tracklist below")
	}
	head := styTableHead.Render(padRight("  #", 4) + padRight("START", 9) + "TITLE")

	// Windowed scroll so the selection stays visible.
	start := 0
	if len(rows) > maxTableRows {
		start = sel - maxTableRows/2
		if start < 0 {
			start = 0
		}
		if start > len(rows)-maxTableRows {
			start = len(rows) - maxTableRows
		}
	}
	end := min(start+maxTableRows, len(rows))

	var b strings.Builder
	b.WriteString(head + "\n")
	titleW := inner - 4 - 9
	if titleW < 6 {
		titleW = 6
	}
	for i := start; i < end; i++ {
		r := rows[i]
		numStr := padRight(fmt.Sprintf("%02d", r.Num), 4)
		startStr := padRight(fmtDur(r.Start), 9)
		titleStr := truncate(r.Title, titleW)
		if i == sel {
			line := padRight(numStr+startStr+titleStr, inner)
			b.WriteString(stySelRow.Render(line))
		} else {
			b.WriteString(styMuted.Render(numStr) + styAccent.Render(startStr) + styText.Render(titleStr))
		}
		if i < end-1 {
			b.WriteString("\n")
		}
	}
	if end < len(rows) {
		b.WriteString("\n" + styMuted.Render(fmt.Sprintf("  … %d more", len(rows)-end)))
	}
	return b.String()
}

// rightColumn shows the TRACK PREVIEW panel for the selected row.
func (m model) rightColumn(w int) string {
	inner := w - 4
	rows := m.rows()
	if len(rows) == 0 {
		return panel("TRACK PREVIEW", styMuted.Render("select a track to preview"), w, false)
	}
	r := rows[clampSel(m.selected, len(rows))]

	endStr := "EOF"
	durStr := "to end"
	if !r.ToEOF {
		endStr = fmtDur(r.End)
		durStr = fmtDur(r.Duration())
	}

	var b strings.Builder
	b.WriteString(styAccent.Render(fmt.Sprintf("TRACK %02d", r.Num)) + "\n")
	b.WriteString(styText.Bold(true).Render(truncate(r.Title, inner)) + "\n\n")
	b.WriteString(metaRow("Start", fmtDur(r.Start), inner) + "\n")
	b.WriteString(metaRow("End", endStr, inner) + "\n")
	b.WriteString(metaRow("Duration", durStr, inner) + "\n\n")
	b.WriteString(styCyan.Render(waveform(r.Title, min(inner, 24))) + "\n\n")
	b.WriteString(styMuted.Render("→ ") + styText.Render(truncate(r.OutName, inner-2)))
	return panel("TRACK PREVIEW", b.String(), w, false)
}

// ---- bottom section -----------------------------------------------------

func (m model) bottomSection(w int) string {
	rows := m.rows()

	// Two side-by-side panels when wide enough, else stacked.
	var out string
	if w >= bpMedium {
		half := (w - 2) / 2
		outPanel := panel("OUTPUT PREVIEW", m.outputPreviewBody(rows, half-4), half, false)
		logPanel := panel("STATUS", m.logBody(rows, w-half-2-4), w-half-2, false)
		out = lipgloss.JoinHorizontal(lipgloss.Top, outPanel, gap, logPanel)
	} else {
		outPanel := panel("OUTPUT PREVIEW", m.outputPreviewBody(rows, w-4), w, false)
		logPanel := panel("STATUS", m.logBody(rows, w-4), w, false)
		out = lipgloss.JoinVertical(lipgloss.Left, outPanel, "", logPanel)
	}

	// Totals line + primary action, right-aligned action.
	totals := styMuted.Render(fmt.Sprintf("Total tracks: %s   Total duration: %s",
		styText.Render(fmt.Sprintf("%d", len(rows))),
		styText.Render(fmtDur(totalDuration(rows)))))
	action := m.actionButton()
	tw := lipgloss.Width(totals)
	aw := lipgloss.Width(action)
	pad := w - tw - aw - 2
	if pad < 1 {
		pad = 1
	}
	actionRow := totals + strings.Repeat(" ", pad) + action

	return lipgloss.JoinVertical(lipgloss.Left, out, "", actionRow)
}

// outputPreviewBody lists the files that would be written, with durations.
func (m model) outputPreviewBody(rows []trackRow, inner int) string {
	if len(rows) == 0 {
		return styMuted.Render("output files appear here once tracks are detected")
	}
	max := 6
	var b strings.Builder
	nameW := inner - 8
	if nameW < 8 {
		nameW = 8
	}
	for i, r := range rows {
		if i >= max {
			b.WriteString(styMuted.Render(fmt.Sprintf("… and %d more", len(rows)-max)))
			break
		}
		dur := "—"
		if !r.ToEOF {
			dur = fmtDur(r.Duration())
		}
		name := padRight(truncate(r.OutName, nameW), nameW)
		b.WriteString(styText.Render(name) + " " + styCyan.Render(dur))
		if i < len(rows)-1 && i < max-1 {
			b.WriteString("\n")
		}
	}
	return b.String()
}

// logBody renders the status/log lines for the editing state.
func (m model) logBody(rows []trackRow, inner int) string {
	meta := statAudio(m.audio.Value())
	var lines []string
	if meta.Exists {
		lines = append(lines, logLine("INFO", "Loaded "+truncate(meta.Name, inner-8), colCyan))
	} else {
		lines = append(lines, logLine("WAIT", "waiting for an audio file", colWarn))
	}
	if n := len(rows); n > 0 {
		lines = append(lines, logLine("INFO", fmt.Sprintf("%d tracks detected", n), colCyan))
	} else {
		lines = append(lines, logLine("WAIT", "waiting for a tracklist", colWarn))
	}
	if m.errMsg != "" {
		lines = append(lines, logLine("ERR ", truncate(m.errMsg, inner-8), colError))
	} else if m.ready() {
		lines = append(lines, logLine("READY", "Ready to slice — press Ctrl+S", colSuccess))
	}
	return strings.Join(lines, "\n")
}

// actionButton renders the prominent primary action.
func (m model) actionButton() string {
	text := "✂  SLICE NOW   Ctrl+S"
	if m.ready() {
		return styActionReady.Render(text)
	}
	return styActionDisabled.Render(text)
}

// ---- running / done view ------------------------------------------------

func (m model) runView(w int) string {
	inner := w - 4
	var b strings.Builder
	head := "Slicing…"
	if m.state == stateDone {
		if m.errMsg == "" {
			head = stySuccess.Render("✓ Slicing complete")
		} else {
			head = styError.Render("✗ Slicing failed")
		}
	} else {
		head = styAccent.Render("✂ " + head)
	}
	b.WriteString(head + "\n\n")

	// Show the tail of the progress log.
	start := 0
	if len(m.progress) > 14 {
		start = len(m.progress) - 14
	}
	for _, line := range m.progress[start:] {
		b.WriteString(styMuted.Render(truncate(line, inner)) + "\n")
	}

	if m.errMsg != "" {
		b.WriteString("\n" + styError.Render(truncate("error: "+m.errMsg, inner)))
	}
	if m.state == stateDone {
		b.WriteString("\n" + styMuted.Render("Press Ctrl+C to quit."))
	}
	return panel("SLICE", b.String(), w, true)
}

// ---- footer -------------------------------------------------------------

func footerView(w int) string {
	pairs := [][2]string{
		{"Tab/⇧Tab", "Move"},
		{"↑/↓", "Select"},
		{"Enter", "Edit"},
		{"Ctrl+S", "Slice"},
		{"Ctrl+C", "Quit"},
	}
	var parts []string
	for _, p := range pairs {
		parts = append(parts, styKey.Render(p[0])+" "+styKeyLabel.Render(p[1]))
	}
	bar := strings.Join(parts, styMuted.Render("  ·  "))
	rule := styMuted.Render(strings.Repeat("─", max(1, w-2)))
	return lipgloss.JoinVertical(lipgloss.Left, rule, bar)
}

// ---- small helpers ------------------------------------------------------

// metaRow renders a "Label      value" row with the label left, value indented.
func metaRow(label, value string, width int) string {
	lw := 9
	return styMuted.Render(padRight(label, lw)) + styText.Render(value)
}

// logLine renders "[TAG] message" with a coloured tag.
func logLine(tag, msg string, col lipgloss.Color) string {
	t := lipgloss.NewStyle().Foreground(col).Bold(true).Render("[" + strings.TrimSpace(tag) + "]")
	return t + " " + styMuted.Render(msg)
}

// clampSel bounds an index to [0, n-1], returning 0 when n == 0.
func clampSel(i, n int) int {
	if n == 0 {
		return 0
	}
	if i < 0 {
		return 0
	}
	if i >= n {
		return n - 1
	}
	return i
}

// padRight pads (or truncates) s to n display columns.
func padRight(s string, n int) string {
	w := lipgloss.Width(s)
	if w > n {
		return truncate(s, n)
	}
	return s + strings.Repeat(" ", n-w)
}

// truncate shortens s to at most n display columns, adding an ellipsis.
func truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= n {
		return s
	}
	if n == 1 {
		return "…"
	}
	var b strings.Builder
	w := 0
	for _, r := range s {
		rw := lipgloss.Width(string(r))
		if w+rw > n-1 {
			break
		}
		b.WriteRune(r)
		w += rw
	}
	return b.String() + "…"
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
