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

func (p *EmulatorPane) visibleAVDs() (start, end int) {
	return pageBounds(p.Cursor, len(p.AVDs), p.Height-3)
}

func (p *EmulatorPane) SelectRow(y int) {
	start, end := p.visibleAVDs()
	if index := start + y - 2; y >= 2 && index < end {
		p.Cursor = index
	}
}

// View renders the Emulator Manager pane with strict bounds
func (p *EmulatorPane) View() string {
	boxStyle := styles.InactivePane
	if p.IsActive {
		boxStyle = styles.ActivePane
	}

	innerWidth := p.Width - 4
	heading := paneHeading(innerWidth, "3  Devices", fmt.Sprintf("%d running", len(p.Emulators)), p.IsActive)
	rows := []string{heading}

	if len(p.AVDs) == 0 {
		rows = append(rows,
			styles.DescStyle.Render("No virtual devices yet."),
			styles.DescStyle.Render("Press c to create one."),
		)
	} else {
		start, end := p.visibleAVDs()
		for i := start; i < end; i++ {
			avd := p.AVDs[i]
			status := styles.DescStyle.Render("Stopped")
			if avd.IsRunning {
				status = styles.BadgeSuccess.Render("Running")
			}

			nameWidth := innerWidth - 2 - lipgloss.Width(status) - 2
			name := styles.Truncate(avd.Name, nameWidth)
			if innerWidth >= 42 {
				detail := avd.Target
				if avd.IsRunning && avd.SerialPort != "" {
					detail = avd.SerialPort
				}
				name = styles.Truncate(avd.Name, nameWidth/2) + "  " + styles.DescStyle.Render(detail)
			}
			name = lipgloss.NewStyle().Width(nameWidth).Render(styles.FitLine(name, nameWidth))
			rows = append(rows, paneRow(name+"  "+status, i == p.Cursor && p.IsActive))
		}
	}

	return boxStyle.
		Width(p.Width - 2).
		MaxWidth(p.Width).
		Height(p.Height - 2).
		MaxHeight(p.Height).
		Render(strings.Join(rows, "\n"))
}
