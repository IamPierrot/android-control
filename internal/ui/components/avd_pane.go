package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/iampierrot/androidctl/internal/android"
	"github.com/iampierrot/androidctl/internal/ui/styles"
)

// AVDPane represents the AVD Manager quadrant
type AVDPane struct {
	AVDs     []android.AVDInfo
	Cursor   int
	IsActive bool
	Width    int
	Height   int
}

// NewAVDPane creates a new AVDPane
func NewAVDPane() AVDPane {
	return AVDPane{
		Cursor: 0,
	}
}

// Next moves cursor down
func (p *AVDPane) Next() {
	total := len(p.AVDs)
	if total > 0 {
		p.Cursor = (p.Cursor + 1) % total
	}
}

// Prev moves cursor up
func (p *AVDPane) Prev() {
	total := len(p.AVDs)
	if total > 0 {
		p.Cursor = (p.Cursor - 1 + total) % total
	}
}

// SelectedAVD returns highlighted AVD
func (p *AVDPane) SelectedAVD() *android.AVDInfo {
	if len(p.AVDs) == 0 || p.Cursor < 0 || p.Cursor >= len(p.AVDs) {
		return nil
	}
	return &p.AVDs[p.Cursor]
}

// View renders AVD Manager pane
func (p *AVDPane) View() string {
	boxStyle := styles.InactivePane
	if p.IsActive {
		boxStyle = styles.ActivePane
	}

	header := lipgloss.JoinHorizontal(lipgloss.Center,
		styles.TitleStyle.Render("🤖 [3] AVD Manager (avdmanager)"),
		"  ",
		styles.BadgeInfo.Render(fmt.Sprintf("%d Devices", len(p.AVDs))),
	)

	var rows []string

	if len(p.AVDs) == 0 {
		rows = append(rows,
			"",
			styles.MutedItemStyle.Render("No Virtual Devices created yet."),
			styles.DescStyle.Render("Press [c] to create a new Android Virtual Device."),
		)
	} else {
		for i, avd := range p.AVDs {
			abiBadge := lipgloss.NewStyle().Foreground(styles.ColorSecondary).Render(fmt.Sprintf("[%s]", avd.TagABI))
			targetText := styles.DescStyle.Render(avd.Target)
			line := fmt.Sprintf("%-18s %s %s", avd.Name, abiBadge, targetText)

			if i == p.Cursor && p.IsActive {
				rows = append(rows, styles.SelectedItemStyle.Width(p.Width-6).Render("▶ "+line))
			} else {
				rows = append(rows, styles.ItemStyle.Width(p.Width-6).Render("  "+line))
			}
		}
	}

	// Key hints
	hints := lipgloss.JoinHorizontal(lipgloss.Left,
		styles.KeyStyle.Render("[c]"), styles.DescStyle.Render(" Create AVD  "),
		styles.KeyStyle.Render("[d]"), styles.DescStyle.Render(" Delete  "),
		styles.KeyStyle.Render("[s]"), styles.DescStyle.Render(" Launch  "),
		styles.KeyStyle.Render("[r]"), styles.DescStyle.Render(" Refresh"),
	)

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
