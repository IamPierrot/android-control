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

func (p *AVDPane) View() string {
	boxStyle := styles.InactivePane
	if p.IsActive {
		boxStyle = styles.ActivePane
	}

	innerWidth := max(p.Width-4, 15)

	var header string
	if innerWidth < 38 {
		header = lipgloss.JoinHorizontal(lipgloss.Left,
			styles.TitleStyle.Render("🤖 [4] AVDs"),
			" ",
			styles.BadgeInfo.Render(fmt.Sprintf("%d", len(p.AVDs))),
		)
	} else if innerWidth < 50 {
		header = lipgloss.JoinHorizontal(lipgloss.Left,
			styles.TitleStyle.Render("🤖 [4] AVD Manager"),
			" ",
			styles.BadgeInfo.Render(fmt.Sprintf("%d Dev", len(p.AVDs))),
		)
	} else {
		header = lipgloss.JoinHorizontal(lipgloss.Left,
			styles.TitleStyle.Render("🤖 [4] AVD Manager (avdmanager)"),
			"  ",
			styles.BadgeInfo.Render(fmt.Sprintf("%d Devices", len(p.AVDs))),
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
			abiText := avd.TagABI
			if strings.Contains(abiText, "x86_64") {
				abiText = "x86_64"
			} else if strings.Contains(abiText, "arm64") {
				abiText = "arm64"
			}
			abiBadge := lipgloss.NewStyle().Foreground(styles.ColorSecondary).Render(fmt.Sprintf("[%s]", abiText))

			cleanName := strings.ReplaceAll(strings.ReplaceAll(avd.Name, "\r", ""), "\n", "")
			cleanTarget := strings.ReplaceAll(strings.ReplaceAll(avd.Target, "\r", ""), "\n", "")

			nameLen := 14
			if innerWidth < 38 {
				nameLen = 10
			}
			displayName := styles.Truncate(cleanName, nameLen)

			availTargetLen := innerWidth - nameLen - len(abiText) - 7
			if availTargetLen < 4 {
				availTargetLen = 4
			}
			displayTarget := styles.Truncate(cleanTarget, availTargetLen)

			line := fmt.Sprintf("%-12s %s %s", displayName, abiBadge, styles.DescStyle.Render(displayTarget))
			line = styles.FitLine(line, innerWidth-2)

			if i == p.Cursor && p.IsActive {
				rows = append(rows, styles.SelectedItemStyle.Render("▶ "+line))
			} else {
				rows = append(rows, styles.ItemStyle.Render("  "+line))
			}
		}
	}

	var hints string
	if innerWidth < 38 {
		hints = lipgloss.JoinHorizontal(lipgloss.Left,
			styles.KeyStyle.Render("[c]"), styles.DescStyle.Render(" New "),
			styles.KeyStyle.Render("[d]"), styles.DescStyle.Render(" Del "),
			styles.KeyStyle.Render("[s]"), styles.DescStyle.Render(" Run"),
		)
	} else {
		hints = lipgloss.JoinHorizontal(lipgloss.Left,
			styles.KeyStyle.Render("[c]"), styles.DescStyle.Render(" Create AVD  "),
			styles.KeyStyle.Render("[d]"), styles.DescStyle.Render(" Delete  "),
			styles.KeyStyle.Render("[s]"), styles.DescStyle.Render(" Launch"),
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
