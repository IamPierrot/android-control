package components

import (
	"fmt"
	"strings"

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

	innerWidth := p.Width - 4
	heading := paneHeading(innerWidth, "1  Environment", "Local", p.IsActive)
	labelStyle := styles.SubtitleStyle.Width(9)
	row := func(label, value string) string {
		if value == "" {
			value = "—"
		}
		return styles.FitLine(labelStyle.Render(label)+styles.TextStyle.Render(value), innerWidth)
	}

	rows := []string{
		heading,
		row("SDK", fmt.Sprintf("%d installed", p.Info.InstalledSDKs)),
		row("Devices", fmt.Sprintf("%d running / %d", p.Info.ActiveEmus, p.Info.TotalAVDs)),
		row("Disk", p.Info.DiskUsage),
		row("Java", p.Info.JavaVersion),
		row("CLI", p.Info.AndroidCliVer),
		row("Host", p.Info.OS),
		row("SDK path", p.Info.InstallPath),
		row("AVD path", p.Info.AndroidAvdHome),
		row("SDK root", p.Info.AndroidSdkRoot),
	}

	content := strings.Join(rows[:min(len(rows), p.Height-2)], "\n")

	return boxStyle.
		Width(p.Width - 2).
		MaxWidth(p.Width).
		Height(p.Height - 2).
		MaxHeight(p.Height).
		Render(content)
}
