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

func (p *PresetPane) visiblePresets() (start, end int) {
	limit := p.Height - 3
	if p.Height >= 10 {
		limit -= 2
	}
	if p.Height >= 14 {
		limit--
	}
	return pageBounds(p.Cursor, len(p.Presets), limit)
}

func (p *PresetPane) SelectRow(y int) {
	start, end := p.visiblePresets()
	if index := start + y - 2; y >= 2 && index < end {
		p.Cursor = index
	}
}

// View renders the Recommended Presets quadrant
func (p *PresetPane) View() string {
	boxStyle := styles.InactivePane
	if p.IsActive {
		boxStyle = styles.ActivePane
	}

	innerWidth := p.Width - 4
	heading := paneHeading(innerWidth, "4  Presets", fmt.Sprintf("%d stacks", len(p.Presets)), p.IsActive)
	rows := []string{heading}

	start, end := p.visiblePresets()
	for i := start; i < end; i++ {
		preset := p.Presets[i]
		instCount, totCount := p.CountInstalled(preset)
		progress := styles.DescStyle.Render(fmt.Sprintf("%d/%d", instCount, totCount))
		if instCount == totCount && totCount > 0 {
			progress = styles.BadgeSuccess.Render("Ready")
		}

		nameWidth := innerWidth - 10
		title := preset.Title
		if preset.IsCustom {
			title = "* " + title
		}
		if innerWidth >= 56 && preset.Tag != "" {
			title = styles.Truncate(title, nameWidth/2) + "  " + styles.DescStyle.Render(preset.Tag)
		}
		title = lipgloss.NewStyle().Width(nameWidth).Render(styles.FitLine(title, nameWidth))
		rows = append(rows, paneRow(title+"  "+progress, i == p.Cursor && p.IsActive))
	}

	if selected := p.SelectedPreset(); selected != nil && p.Height >= 10 {
		rows = append(rows,
			styles.FitLine(styles.DescStyle.Render(selected.Description), innerWidth),
			styles.FitLine(styles.DescStyle.Render("Device: "+selected.AVDName), innerWidth),
		)
		if p.Height >= 14 {
			rows = append(rows, styles.FitLine(styles.DescStyle.Render(config.GetCustomPresetsFilePath()), innerWidth))
		}
	}

	return boxStyle.
		Width(p.Width - 2).
		MaxWidth(p.Width).
		Height(p.Height - 2).
		MaxHeight(p.Height).
		Render(strings.Join(rows, "\n"))
}
