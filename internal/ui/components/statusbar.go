package components

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/iampierrot/androidctl/internal/ui/styles"
)

// StatusBar represents the bottom bar of the TUI
type StatusBar struct {
	ActivePaneTitle string
	Notification    string
	Width           int
}

// NewStatusBar creates a new StatusBar
func NewStatusBar() StatusBar {
	return StatusBar{
		ActivePaneTitle: "Emulator Manager",
		Notification:    "Ready",
	}
}

// View renders the status bar
func (b *StatusBar) View() string {
	activeBadge := styles.HeaderStyle.Render(" Active: " + b.ActivePaneTitle + " ")

	hints := lipgloss.JoinHorizontal(lipgloss.Left,
		styles.KeyStyle.Render("Tab"), styles.DescStyle.Render(" Switch  "),
		styles.KeyStyle.Render("1-4"), styles.DescStyle.Render(" Pane  "),
		styles.KeyStyle.Render("r"), styles.DescStyle.Render(" Refresh  "),
		styles.KeyStyle.Render("?"), styles.DescStyle.Render(" Help  "),
		styles.KeyStyle.Render("q"), styles.DescStyle.Render(" Quit"),
	)

	notif := styles.SubtitleStyle.Render(b.Notification)

	gapWidth := b.Width - lipgloss.Width(activeBadge) - lipgloss.Width(hints) - lipgloss.Width(notif) - 4
	if gapWidth < 1 {
		gapWidth = 1
	}
	gap := lipgloss.NewStyle().Width(gapWidth).Render("")

	return lipgloss.JoinHorizontal(lipgloss.Center,
		activeBadge,
		" ",
		notif,
		gap,
		hints,
	)
}
