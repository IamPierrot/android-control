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

// View renders the Emulator Manager pane with strict bounds
func (p *EmulatorPane) View() string {
	boxStyle := styles.InactivePane
	if p.IsActive {
		boxStyle = styles.ActivePane
	}

	innerWidth := max(p.Width-4, 15)

	var header string
	if innerWidth < 40 {
		header = lipgloss.JoinHorizontal(lipgloss.Left,
			styles.TitleStyle.Render("📱 [3] Devices"),
			" ",
			styles.BadgePurple.Render(fmt.Sprintf("%d", len(p.AVDs))),
		)
	} else if innerWidth < 55 {
		header = lipgloss.JoinHorizontal(lipgloss.Left,
			styles.TitleStyle.Render("📱 [3] Devices & Emulators"),
			" ",
			styles.BadgePurple.Render(fmt.Sprintf("%d Run • %d Dev", len(p.Emulators), len(p.AVDs))),
		)
	} else {
		header = lipgloss.JoinHorizontal(lipgloss.Left,
			styles.TitleStyle.Render("📱 [3] Virtual Devices & Emulators"),
			"  ",
			styles.BadgePurple.Render(fmt.Sprintf("%d Running • %d Configured", len(p.Emulators), len(p.AVDs))),
		)
	}

	var rows []string

	if len(p.AVDs) == 0 {
		rows = append(rows,
			"",
			styles.MutedItemStyle.Render("No Virtual Devices created yet."),
			styles.DescStyle.Render("Press [c] to create a new AVD."),
		)
	} else {
		for i, avd := range p.AVDs {
			statusIcon := "⚪"
			statusText := "STOPPED"
			if avd.IsRunning {
				statusIcon = "🟢"
				statusText = "RUN:" + avd.SerialPort
			}

			cleanName := strings.ReplaceAll(strings.ReplaceAll(avd.Name, "\r", ""), "\n", "")
			cleanTarget := strings.ReplaceAll(strings.ReplaceAll(avd.Target, "\r", ""), "\n", "")

			nameLen := 15
			if innerWidth < 38 {
				nameLen = 10
			}
			displayName := styles.Truncate(cleanName, nameLen)

			availTargetLen := innerWidth - nameLen - len(statusText) - 8
			if availTargetLen < 4 {
				availTargetLen = 4
			}
			displayTarget := styles.Truncate(cleanTarget, availTargetLen)

			line := fmt.Sprintf("%s %-15s %-10s %s", statusIcon, displayName, statusText, styles.DescStyle.Render(displayTarget))
			line = styles.FitLine(line, innerWidth-2)

			if i == p.Cursor && p.IsActive {
				rows = append(rows, styles.SelectedItemStyle.Render("▶ "+line))
			} else {
				rows = append(rows, styles.ItemStyle.Render("  "+line))
			}
		}
	}

	var hints string
	if innerWidth < 45 {
		hints = lipgloss.JoinHorizontal(lipgloss.Left,
			styles.KeyStyle.Render("[s]"), styles.DescStyle.Render(" Run "),
			styles.KeyStyle.Render("[k]"), styles.DescStyle.Render(" Stop "),
			styles.KeyStyle.Render("[c]"), styles.DescStyle.Render(" New "),
			styles.KeyStyle.Render("[d]"), styles.DescStyle.Render(" Del"),
		)
	} else {
		hints = lipgloss.JoinHorizontal(lipgloss.Left,
			styles.KeyStyle.Render("[s]"), styles.DescStyle.Render(" Launch  "),
			styles.KeyStyle.Render("[k]"), styles.DescStyle.Render(" Stop  "),
			styles.KeyStyle.Render("[c]"), styles.DescStyle.Render(" Create AVD  "),
			styles.KeyStyle.Render("[d]"), styles.DescStyle.Render(" Delete  "),
			styles.KeyStyle.Render("[w]"), styles.DescStyle.Render(" Wipe"),
		)
	}
	hints = styles.FitLine(hints, innerWidth)
	header = styles.FitLine(header, innerWidth)

	maxLines := max(p.Height-6, 1)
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
		MaxWidth(p.Width).
		Height(p.Height).
		MaxHeight(p.Height).
		Render(content)
}
