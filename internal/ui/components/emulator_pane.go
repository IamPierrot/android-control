package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/iampierrot/androidctl/internal/android"
	"github.com/iampierrot/androidctl/internal/ui/styles"
)

// EmulatorPane represents the Emulator Manager quadrant
type EmulatorPane struct {
	Emulators []android.EmulatorInstance
	AVDs      []android.AVDInfo
	Cursor    int
	IsActive  bool
	Width     int
	Height    int
}

// NewEmulatorPane creates a new EmulatorPane
func NewEmulatorPane() EmulatorPane {
	return EmulatorPane{
		Cursor: 0,
	}
}

// Next moves cursor down
func (p *EmulatorPane) Next() {
	total := len(p.AVDs)
	if total > 0 {
		p.Cursor = (p.Cursor + 1) % total
	}
}

// Prev moves cursor up
func (p *EmulatorPane) Prev() {
	total := len(p.AVDs)
	if total > 0 {
		p.Cursor = (p.Cursor - 1 + total) % total
	}
}

// SelectedAVD returns the currently highlighted AVD
func (p *EmulatorPane) SelectedAVD() *android.AVDInfo {
	if len(p.AVDs) == 0 || p.Cursor < 0 || p.Cursor >= len(p.AVDs) {
		return nil
	}
	return &p.AVDs[p.Cursor]
}

// View renders the Emulator Manager pane
func (p *EmulatorPane) View() string {
	boxStyle := styles.InactivePane
	if p.IsActive {
		boxStyle = styles.ActivePane
	}

	header := lipgloss.JoinHorizontal(lipgloss.Center,
		styles.TitleStyle.Render("📱 [1] Emulator Manager"),
		"  ",
		styles.BadgePurple.Render(fmt.Sprintf("%d Running / %d Total", len(p.Emulators), len(p.AVDs))),
	)

	var rows []string

	if len(p.AVDs) == 0 {
		rows = append(rows,
			"",
			styles.MutedItemStyle.Render("No Virtual Devices found."),
			styles.DescStyle.Render("Create an AVD in [3] AVD Manager to launch emulators."),
		)
	} else {
		for i, avd := range p.AVDs {
			statusIcon := "⚪"
			statusText := styles.DescStyle.Render("Stopped")
			if avd.IsRunning {
				statusIcon = "🟢"
				statusText = styles.BadgeSuccess.Render("RUNNING: " + avd.SerialPort)
			}

			line := fmt.Sprintf("%s %-20s %s (%s)", statusIcon, avd.Name, statusText, avd.Target)

			if i == p.Cursor && p.IsActive {
				rows = append(rows, styles.SelectedItemStyle.Width(p.Width-6).Render("▶ "+line))
			} else {
				rows = append(rows, styles.ItemStyle.Width(p.Width-6).Render("  "+line))
			}
		}
	}

	// Key hints at bottom of pane
	hints := lipgloss.JoinHorizontal(lipgloss.Left,
		styles.KeyStyle.Render("[s]"), styles.DescStyle.Render(" Start  "),
		styles.KeyStyle.Render("[k]"), styles.DescStyle.Render(" Stop  "),
		styles.KeyStyle.Render("[w]"), styles.DescStyle.Render(" Wipe Data  "),
		styles.KeyStyle.Render("[c]"), styles.DescStyle.Render(" Cold Boot"),
	)

	// Ensure height constraint
	maxLines := p.Height - 4
	if maxLines < 1 {
		maxLines = 1
	}
	if len(rows) > maxLines {
		rows = rows[:maxLines]
	}

	content := lipgloss.JoinVertical(lipgloss.Left,
		header,
		"",
		strings.Join(rows, "\n"),
		"",
		hints,
	)

	return boxStyle.
		Width(p.Width).
		Height(p.Height).
		Render(content)
}
