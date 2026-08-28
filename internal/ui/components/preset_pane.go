package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/iampierrot/androidctl/internal/android"
	"github.com/iampierrot/androidctl/internal/config"
	"github.com/iampierrot/androidctl/internal/ui/styles"
)

// PresetPane represents the Recommended Presets & Quick Setup quadrant
type PresetPane struct {
	Presets  []config.PresetProfile
	Packages []android.SDKPackage
	Cursor   int
	IsActive bool
	Width    int
	Height   int
}

// NewPresetPane creates an initialized PresetPane
func NewPresetPane() PresetPane {
	return PresetPane{
		Presets: config.LoadAllPresets(),
		Cursor:  0,
	}
}

// Next moves cursor down
func (p *PresetPane) Next() {
	total := len(p.Presets)
	if total > 0 {
		p.Cursor = (p.Cursor + 1) % total
	}
}

// Prev moves cursor up
func (p *PresetPane) Prev() {
	total := len(p.Presets)
	if total > 0 {
		p.Cursor = (p.Cursor - 1 + total) % total
	}
}

// SelectedPreset returns the highlighted preset profile
func (p *PresetPane) SelectedPreset() *config.PresetProfile {
	if len(p.Presets) == 0 || p.Cursor < 0 || p.Cursor >= len(p.Presets) {
		return nil
	}
	return &p.Presets[p.Cursor]
}

// ReloadPresets reloads presets from disk
func (p *PresetPane) ReloadPresets() {
	p.Presets = config.LoadAllPresets()
	if p.Cursor >= len(p.Presets) && len(p.Presets) > 0 {
		p.Cursor = len(p.Presets) - 1
	}
}

// CountInstalled returns the count of installed packages for a given preset
func (p *PresetPane) CountInstalled(preset config.PresetProfile) (installed int, total int) {
	total = len(preset.Packages)
	installedMap := make(map[string]bool)
	for _, pkg := range p.Packages {
		if pkg.Installed {
			canonical := strings.ToLower(strings.ReplaceAll(pkg.Path, "/", ";"))
			installedMap[canonical] = true
		}
	}

	for _, req := range preset.Packages {
		canonical := strings.ToLower(strings.ReplaceAll(req, "/", ";"))
		if installedMap[canonical] {
			installed++
		}
	}
	return installed, total
}

// View renders the Recommended Presets quadrant
func (p *PresetPane) View() string {
	boxStyle := styles.InactivePane
	if p.IsActive {
		boxStyle = styles.ActivePane
	}

	innerWidth := max(p.Width-4, 15)

	var header string
	if innerWidth < 40 {
		header = lipgloss.JoinHorizontal(lipgloss.Left,
			styles.TitleStyle.Render("⚡ [4] Presets"),
			" ",
			styles.BadgeSuccess.Render(fmt.Sprintf("%d", len(p.Presets))),
		)
	} else if innerWidth < 55 {
		header = lipgloss.JoinHorizontal(lipgloss.Left,
			styles.TitleStyle.Render("⚡ [4] Development Presets"),
			" ",
			styles.BadgeSuccess.Render(fmt.Sprintf("%d Stacks", len(p.Presets))),
		)
	} else {
		header = lipgloss.JoinHorizontal(lipgloss.Left,
			styles.TitleStyle.Render("⚡ [4] Development Presets & Quick Install"),
			"  ",
			styles.BadgeSuccess.Render(fmt.Sprintf("%d Presets Ready", len(p.Presets))),
		)
	}

	var rows []string

	for i, preset := range p.Presets {
		radio := "○"
		if i == p.Cursor {
			radio = "●"
		}

		instCount, totCount := p.CountInstalled(preset)
		var statusBadge string
		if instCount == totCount && totCount > 0 {
			statusBadge = lipgloss.NewStyle().Foreground(styles.ColorSuccess).Render("✓ Ready")
		} else {
			statusBadge = lipgloss.NewStyle().Foreground(styles.ColorSecondary).Render(fmt.Sprintf("%d/%d", instCount, totCount))
		}

		titleLen := 18
		if innerWidth < 45 {
			titleLen = 12
		}
		title := styles.Truncate(preset.Title, titleLen)

		availTagLen := innerWidth - titleLen - 14
		if availTagLen < 4 {
			availTagLen = 4
		}
		tag := styles.Truncate(preset.Tag, availTagLen)
		if preset.IsCustom {
			tag = styles.Truncate("[Custom] "+preset.Tag, availTagLen)
		}

		line := fmt.Sprintf("%s %-18s %-6s %s", radio, title, statusBadge, styles.DescStyle.Render(tag))
		line = styles.FitLine(line, innerWidth-2)

		if i == p.Cursor && p.IsActive {
			rows = append(rows, styles.SelectedItemStyle.Render("▶ "+line))
		} else {
			rows = append(rows, styles.ItemStyle.Render("  "+line))
		}
	}

	// Details box for currently selected preset
	selected := p.SelectedPreset()
	var detailRows []string
	if selected != nil && p.Height > 10 {
		instCount, totCount := p.CountInstalled(*selected)
		statusDesc := fmt.Sprintf("%d of %d SDK packages installed", instCount, totCount)
		if instCount == totCount && totCount > 0 {
			statusDesc = "✓ All SDK packages installed & ready"
		}

		storagePath := config.GetCustomPresetsFilePath()
		detailRows = append(detailRows,
			"",
			styles.DescStyle.Render(styles.Truncate("ℹ "+selected.Description, innerWidth-2)),
			lipgloss.JoinHorizontal(lipgloss.Left,
				styles.KeyStyle.Render("AVD: "), styles.DescStyle.Render(selected.AVDName),
				" • ",
				styles.KeyStyle.Render("Status: "), styles.DescStyle.Render(statusDesc),
			),
			styles.DescStyle.Render(styles.Truncate("📁 File: "+storagePath, innerWidth-2)),
		)
	}

	var hints string
	if innerWidth < 45 {
		hints = lipgloss.JoinHorizontal(lipgloss.Left,
			styles.KeyStyle.Render("[i]"), styles.DescStyle.Render(" Run "),
			styles.KeyStyle.Render("[+]"), styles.DescStyle.Render(" New "),
			styles.KeyStyle.Render("[e]"), styles.DescStyle.Render(" Exp "),
			styles.KeyStyle.Render("[m]"), styles.DescStyle.Render(" Imp"),
		)
	} else {
		hints = lipgloss.JoinHorizontal(lipgloss.Left,
			styles.KeyStyle.Render("[i/Enter]"), styles.DescStyle.Render(" Install  "),
			styles.KeyStyle.Render("[+]"), styles.DescStyle.Render(" New  "),
			styles.KeyStyle.Render("[e]"), styles.DescStyle.Render(" Export  "),
			styles.KeyStyle.Render("[m]"), styles.DescStyle.Render(" Import  "),
			styles.KeyStyle.Render("[d]"), styles.DescStyle.Render(" Delete"),
		)
	}
	hints = styles.FitLine(hints, innerWidth)
	header = styles.FitLine(header, innerWidth)

	allLines := append(rows, detailRows...)
	maxLines := max(p.Height-6, 1)
	if len(allLines) > maxLines {
		allLines = allLines[:maxLines]
	}

	content := lipgloss.JoinVertical(lipgloss.Left,
		header,
		"",
		strings.Join(allLines, "\n"),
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
