package tui

import "github.com/charmbracelet/lipgloss"

// Brand palette — derived from the go-ytb-slicer logo/header artwork.
// Dark navy ground, electric-blue + cyan accents, white text, blue-gray muted.
var (
	colBG       = lipgloss.Color("#0A0E1A") // near-black navy ground
	colPanel    = lipgloss.Color("#0E1524") // slightly lifted panel fill
	colBorder   = lipgloss.Color("#1E3A5F") // thin resting border
	colBorderHi = lipgloss.Color("#2E8BFF") // focused / active border (electric blue)
	colAccent   = lipgloss.Color("#2E8BFF") // electric blue — primary accent
	colCyan     = lipgloss.Color("#38D6FF") // cyan — secondary accent / waveform
	colText     = lipgloss.Color("#EAF1FF") // white primary text
	colMuted    = lipgloss.Color("#6B84A8") // blue-gray muted text
	colSelBG    = lipgloss.Color("#153A78") // selected-row fill
	colSuccess  = lipgloss.Color("#3FD07F") // green — ready / done (sparingly)
	colWarn     = lipgloss.Color("#FFB454") // amber — warnings (sparingly)
	colError    = lipgloss.Color("#FF5C6C") // red — errors only
)

// Reusable text styles.
var (
	styBrand       = lipgloss.NewStyle().Bold(true).Foreground(colText)
	styBrandAccent = lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	stySubtitle    = lipgloss.NewStyle().Foreground(colMuted)

	// Section titles inside panels: uppercase, cyan, bold.
	stySectionTitle = lipgloss.NewStyle().Bold(true).Foreground(colCyan)

	styText    = lipgloss.NewStyle().Foreground(colText)
	styMuted   = lipgloss.NewStyle().Foreground(colMuted)
	styAccent  = lipgloss.NewStyle().Foreground(colAccent)
	styCyan    = lipgloss.NewStyle().Foreground(colCyan)
	stySuccess = lipgloss.NewStyle().Foreground(colSuccess)
	styWarn    = lipgloss.NewStyle().Foreground(colWarn)
	styError   = lipgloss.NewStyle().Foreground(colError).Bold(true)

	// Selected tracklist row — strong blue highlight.
	stySelRow = lipgloss.NewStyle().Foreground(colText).Background(colSelBG).Bold(true)

	// Table header row.
	styTableHead = lipgloss.NewStyle().Foreground(colMuted).Bold(true)

	// Footer key + label.
	styKey      = lipgloss.NewStyle().Foreground(colCyan).Bold(true)
	styKeyLabel = lipgloss.NewStyle().Foreground(colMuted)

	// Primary action button (SLICE NOW).
	styActionReady = lipgloss.NewStyle().
			Bold(true).
			Foreground(colBG).
			Background(colAccent).
			Padding(0, 3)
	styActionDisabled = lipgloss.NewStyle().
				Bold(true).
				Foreground(colMuted).
				Background(colPanel).
				Padding(0, 3)
)

// panel returns a rounded, thin-bordered card of the given inner width.
// When focused the border switches to electric blue; otherwise a dim navy.
func panel(title, body string, width int, focused bool) string {
	border := colBorder
	if focused {
		border = colBorderHi
	}
	head := stySectionTitle.Render(title)
	content := head + "\n" + body
	inner := width - 2 // border adds one column on each side
	if inner < 4 {
		inner = 4
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(border).
		Padding(0, 1).
		Width(inner).
		Render(content)
}

// statusBadge renders the top-right state indicator (READY / SLICING / DONE …).
func statusBadge(label string, fg lipgloss.Color) string {
	return lipgloss.NewStyle().
		Bold(true).
		Foreground(colBG).
		Background(fg).
		Padding(0, 1).
		Render(label)
}
