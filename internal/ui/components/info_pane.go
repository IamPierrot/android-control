package components

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/iampierrot/androidctl/internal/android"
	"github.com/iampierrot/androidctl/internal/ui/styles"
)

// InfoPane represents the System Info & Status quadrant
type InfoPane struct {
	Info     android.SystemInfo
	IsActive bool
	Width    int
	Height   int
}

// NewInfoPane creates a new InfoPane
func NewInfoPane() InfoPane {
	return InfoPane{}
}

// View renders Info pane with strict bounds
func (p *InfoPane) View() string {
	boxStyle := styles.InactivePane
	if p.IsActive {
		boxStyle = styles.ActivePane
	}

	innerWidth := max(p.Width-4, 15)

	var header string
	if innerWidth < 38 {
		header = lipgloss.JoinHorizontal(lipgloss.Left,
			styles.TitleStyle.Render("ℹ️  [1] Info"),
			" ",
			styles.BadgeInfo.Render("Live"),
		)
	} else {
		header = lipgloss.JoinHorizontal(lipgloss.Left,
			styles.TitleStyle.Render("ℹ️  [1] Environment & Info"),
			"  ",
			styles.BadgeInfo.Render("Live Metrics"),
		)
	}

	labelW := 15
	if innerWidth < 38 {
		labelW = 12
	}
	labelStyle := lipgloss.NewStyle().Bold(true).Foreground(styles.ColorCyan).Width(labelW)
	valStyle := lipgloss.NewStyle().Foreground(styles.ColorText)
	metricLabel := lipgloss.NewStyle().Bold(true).Foreground(styles.ColorSecondary).Width(labelW)

	maxValWidth := max(innerWidth-labelW-2, 6)

	rows := []string{
		fmt.Sprintf("%s %s", labelStyle.Render("Host OS:"), valStyle.Render(styles.Truncate(p.Info.OS, maxValWidth))),
		fmt.Sprintf("%s %s", labelStyle.Render("Path:"), styles.KeyStyle.Render(styles.Truncate(p.Info.InstallPath, maxValWidth))),
		fmt.Sprintf("%s %s", labelStyle.Render("SDK_HOME:"), valStyle.Render(styles.Truncate(p.Info.AndroidHome, maxValWidth))),
		fmt.Sprintf("%s %s", labelStyle.Render("AVD_HOME:"), valStyle.Render(styles.Truncate(p.Info.AndroidAvdHome, maxValWidth))),
		fmt.Sprintf("%s %s", labelStyle.Render("SDK_ROOT:"), valStyle.Render(styles.Truncate(p.Info.AndroidSdkRoot, maxValWidth))),
		fmt.Sprintf("%s %s", labelStyle.Render("CLI Ver:"), valStyle.Render(styles.Truncate(p.Info.AndroidCliVer, maxValWidth))),
		fmt.Sprintf("%s %s", labelStyle.Render("Java:"), valStyle.Render(styles.Truncate(p.Info.JavaVersion, maxValWidth))),
		"",
		"Aggregated Stats:",
		fmt.Sprintf("%s %s", metricLabel.Render("Installed:"), styles.BadgeSuccess.Render(fmt.Sprintf("%d pkgs", p.Info.InstalledSDKs))),
		fmt.Sprintf("%s %s", metricLabel.Render("AVDs:"), styles.BadgeInfo.Render(fmt.Sprintf("%d devs", p.Info.TotalAVDs))),
		fmt.Sprintf("%s %s", metricLabel.Render("Emulators:"), styles.BadgePurple.Render(fmt.Sprintf("%d run", p.Info.ActiveEmus))),
		fmt.Sprintf("%s %s", metricLabel.Render("Disk Size:"), valStyle.Render(p.Info.DiskUsage)),
	}

	maxLines := max(p.Height-4, 1)
	if len(rows) > maxLines {
		rows = rows[:maxLines]
	}

	for i := range rows {
		rows[i] = styles.FitLine(rows[i], innerWidth)
	}

	header = styles.FitLine(header, innerWidth)

	content := lipgloss.JoinVertical(lipgloss.Left,
		header,
		"",
		lipgloss.JoinVertical(lipgloss.Left, rows...),
	)

	return boxStyle.
		Width(p.Width).
		MaxWidth(p.Width).
		Height(p.Height).
		MaxHeight(p.Height).
		Render(content)
}
