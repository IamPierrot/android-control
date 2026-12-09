package components

import (
	"github.com/iampierrot/androidctl/internal/ui/styles"
)

// StatusBar represents the bottom bar of the TUI
type StatusBar struct {
	ActivePaneTitle string
	Notification    string
}

// NewStatusBar creates a new StatusBar
func NewStatusBar() StatusBar {
	return StatusBar{
		Notification: "Ready",
	}
}

// View renders the status bar
func (b *StatusBar) View() string {
	return styles.DescStyle.Render(b.Notification)
}
