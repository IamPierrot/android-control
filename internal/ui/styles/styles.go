package styles

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Palette defines modern, sleek Catppuccin Mocha / Tokyo Night inspired colors
var (
	// Colors
	ColorPrimary   = lipgloss.Color("#89b4fa") // Soft Blue
	ColorSecondary = lipgloss.Color("#a6e3a1") // Emerald Green
	ColorSuccess   = lipgloss.Color("#a6e3a1") // Success Green
	ColorAccent    = lipgloss.Color("#f9e2af") // Golden Yellow
	ColorDanger    = lipgloss.Color("#f38ba8") // Coral Red
	ColorPurple    = lipgloss.Color("#cba6f7") // Mauve / Purple
	ColorCyan      = lipgloss.Color("#89dceb") // Cyan
	ColorDarkBg    = lipgloss.Color("#181825") // Deep Dark Background
	ColorCardBg    = lipgloss.Color("#1e1e2e") // Surface / Card
	ColorBorder    = lipgloss.Color("#45475a") // Subtle Slate Border
	ColorBorderAct = lipgloss.Color("#89b4fa") // Active Focus Border
	ColorText      = lipgloss.Color("#cdd6f4") // Crisp White-ish Text
	ColorMuted     = lipgloss.Color("#6c7086") // Muted Subtext
	ColorHighlight = lipgloss.Color("#313244") // Highlight row

	// Text Styles
	TextStyle = lipgloss.NewStyle().
			Foreground(ColorText)

	DangerStyle = lipgloss.NewStyle().
			Foreground(ColorDanger)

	PrimaryStyle = lipgloss.NewStyle().
			Foreground(ColorPrimary)

	SecondaryStyle = lipgloss.NewStyle().
			Foreground(ColorSecondary)

	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorPrimary)

	SubtitleStyle = lipgloss.NewStyle().
			Foreground(ColorMuted)

	HeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#11111b")).
			Background(ColorPrimary).
			Padding(0, 1)

	BadgeSuccess = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#11111b")).
			Background(ColorSecondary).
			Padding(0, 1)

	BadgeDanger = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#11111b")).
			Background(ColorDanger).
			Padding(0, 1)

	BadgeInfo = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#11111b")).
			Background(ColorCyan).
			Padding(0, 1)

	BadgePurple = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#11111b")).
			Background(ColorPurple).
			Padding(0, 1)

	// Box / Panel Styles
	InactivePane = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorBorder).
			Background(ColorCardBg).
			Padding(0, 1)

	ActivePane = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorBorderAct).
			Background(ColorCardBg).
			Padding(0, 1)

	ModalBox = lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(ColorPurple).
			Background(ColorDarkBg).
			Padding(1, 2)

	// List / Selection Styles
	SelectedItemStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(ColorPrimary).
				Background(ColorHighlight)

	ItemStyle = lipgloss.NewStyle().
			Foreground(ColorText)

	MutedItemStyle = lipgloss.NewStyle().
			Foreground(ColorMuted)

	// Key Help Styles
	KeyStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorAccent)

	DescStyle = lipgloss.NewStyle().
			Foreground(ColorMuted)
)

// Truncate safely cuts a plain string so it does not exceed maxLen runes
func Truncate(s string, maxLen int) string {
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\n", "")
	s = strings.ReplaceAll(s, "\t", " ")
	s = strings.TrimSpace(s)

	if maxLen <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return string(runes[:maxLen])
	}
	return string(runes[:maxLen-2]) + ".."
}

// FitLine ensures a rendered line never exceeds maxWidth visual columns
func FitLine(line string, maxWidth int) string {
	line = strings.ReplaceAll(line, "\r", "")
	line = strings.ReplaceAll(line, "\n", "")

	if maxWidth <= 0 {
		return ""
	}

	w := lipgloss.Width(line)
	if w <= maxWidth {
		return line
	}

	// If line has ANSI escapes and is too wide, wrap/truncate with lipgloss style MaxWidth
	return lipgloss.NewStyle().MaxWidth(maxWidth).Render(line)
}
