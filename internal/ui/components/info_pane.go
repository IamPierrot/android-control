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

// View renders Info pane
func (p *InfoPane) View() string {
	boxStyle := styles.InactivePane
	if p.IsActive {
		boxStyle = styles.ActivePane
	}

	header := lipgloss.JoinHorizontal(lipgloss.Center,
		styles.TitleStyle.Render("ℹ️  [4] Environment & Info"),
		"  ",
		styles.BadgeInfo.Render("Live Metrics"),
	)

	labelStyle := lipgloss.NewStyle().Bold(true).Foreground(styles.ColorCyan).Width(18)
	valStyle := lipgloss.NewStyle().Foreground(styles.ColorText)

	metricLabel := lipgloss.NewStyle().Bold(true).Foreground(styles.ColorSecondary).Width(18)

	truncate := func(s string, maxLen int) string {
		if len(s) > maxLen && maxLen > 3 {
			return s[:maxLen-3] + "..."
		}
		return s
	}

	maxValWidth := p.Width - 24
	if maxValWidth < 15 {
		maxValWidth = 15
	}

	rows := []string{
		fmt.Sprintf("%s %s", labelStyle.Render("Host OS:"), valStyle.Render(truncate(p.Info.OS, maxValWidth))),
		fmt.Sprintf("%s %s", labelStyle.Render("Install Path:"), styles.KeyStyle.Render(truncate(p.Info.InstallPath, maxValWidth))),
		fmt.Sprintf("%s %s", labelStyle.Render("ANDROID_HOME:"), valStyle.Render(truncate(p.Info.AndroidHome, maxValWidth))),
		fmt.Sprintf("%s %s", labelStyle.Render("ANDROID_AVD_HOME:"), valStyle.Render(truncate(p.Info.AndroidAvdHome, maxValWidth))),
		fmt.Sprintf("%s %s", labelStyle.Render("ANDROID_SDK_ROOT:"), valStyle.Render(truncate(p.Info.AndroidSdkRoot, maxValWidth))),
		fmt.Sprintf("%s %s", labelStyle.Render("Android CLI:"), valStyle.Render(truncate(p.Info.AndroidCliVer, maxValWidth))),
		fmt.Sprintf("%s %s", labelStyle.Render("Java Runtime:"), valStyle.Render(truncate(p.Info.JavaVersion, maxValWidth))),
		"",
		"Aggregated Stats (via Android CLI):",
		fmt.Sprintf("%s %s", metricLabel.Render("Installed SDKs:"), styles.BadgeSuccess.Render(fmt.Sprintf("%d packages", p.Info.InstalledSDKs))),
		fmt.Sprintf("%s %s", metricLabel.Render("Configured AVDs:"), styles.BadgeInfo.Render(fmt.Sprintf("%d devices", p.Info.TotalAVDs))),
		fmt.Sprintf("%s %s", metricLabel.Render("Active Emulators:"), styles.BadgePurple.Render(fmt.Sprintf("%d running", p.Info.ActiveEmus))),
		fmt.Sprintf("%s %s", metricLabel.Render("SDK Disk Size:"), valStyle.Render(p.Info.DiskUsage)),
	}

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
		lipgloss.JoinVertical(lipgloss.Left, rows...),
	)

	return boxStyle.
		Width(p.Width).
		Height(p.Height).
		Render(content)
}
