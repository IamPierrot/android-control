package styles

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/iampierrot/androidctl/internal/config"
)

var (
	ColorText, ColorDanger, ColorSecondary lipgloss.TerminalColor

	TextStyle, DangerStyle, TitleStyle, SubtitleStyle lipgloss.Style
	HeaderStyle, BadgeSuccess, BadgeDanger, BadgeInfo lipgloss.Style
	InactivePane, ActivePane, ModalBox                lipgloss.Style
	SelectedItemStyle, ItemStyle, MutedItemStyle      lipgloss.Style
	KeyStyle, DescStyle                               lipgloss.Style

	screenBackground lipgloss.Color
)

func init() {
	ApplyAppearance(config.DefaultAppearance())
}

// ApplyAppearance updates the styles used by the current Bubble Tea program.
func ApplyAppearance(appearance config.Appearance) {
	theme := themes[appearance.Theme]
	if theme.background == "" {
		theme = themes[config.ThemeCatppuccin]
	}
	color := func(pair lipgloss.AdaptiveColor) lipgloss.TerminalColor {
		if appearance.TerminalBackground {
			return pair
		}
		if appearance.Theme == config.ThemeLight {
			return lipgloss.Color(pair.Light)
		}
		return lipgloss.Color(pair.Dark)
	}

	screenBackground = ""
	ColorText = lipgloss.NoColor{}
	if !appearance.TerminalBackground {
		screenBackground = theme.background
		ColorText = theme.text
	}
	ColorSecondary = color(theme.success)
	ColorDanger = color(theme.danger)
	TextStyle = lipgloss.NewStyle().Foreground(ColorText)
	DangerStyle = lipgloss.NewStyle().Foreground(ColorDanger)
	TitleStyle = lipgloss.NewStyle().Foreground(color(theme.primary)).Bold(true)
	SubtitleStyle = lipgloss.NewStyle().Foreground(color(theme.muted))
	HeaderStyle = TitleStyle.Underline(true)
	BadgeSuccess = lipgloss.NewStyle().Foreground(ColorSecondary).Bold(true)
	BadgeDanger = DangerStyle.Bold(true)
	BadgeInfo = lipgloss.NewStyle().Foreground(color(theme.accent)).Bold(true)

	frame := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
	InactivePane = frame.BorderForeground(color(theme.border))
	ActivePane = frame.BorderForeground(color(theme.primary))
	ModalBox = frame.BorderForeground(color(theme.primary))

	SelectedItemStyle = TitleStyle
	ItemStyle = TextStyle
	MutedItemStyle = SubtitleStyle
	KeyStyle = lipgloss.NewStyle().Foreground(color(theme.accent)).Bold(true)
	DescStyle = SubtitleStyle
}

func PaintScreen(view string, width, height int) string {
	if screenBackground == "" || view == "" || width <= 0 || height <= 0 {
		return view
	}
	prefix, _, _ := strings.Cut(TextStyle.Background(screenBackground).Render(" "), " ")
	if prefix == "" { // Color is disabled.
		return view
	}
	const reset = "\x1b[0m"
	// Keep the canvas background after nested styles reset their foreground.
	full := lipgloss.Place(width, height, lipgloss.Left, lipgloss.Top, view)
	full = strings.ReplaceAll(full, reset, reset+prefix)
	return prefix + strings.ReplaceAll(full, "\n", reset+"\n"+prefix) + reset
}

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
