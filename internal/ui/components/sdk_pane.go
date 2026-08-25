package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/iampierrot/androidctl/internal/android"
	"github.com/iampierrot/androidctl/internal/ui/styles"
)

// SDKPane represents the SDK Manager quadrant
type SDKPane struct {
	Packages []android.SDKPackage
	Filtered []android.SDKPackage
	Filter   string
	Cursor   int
	IsActive bool
	Width    int
	Height   int
}

// NewSDKPane creates a new SDKPane
func NewSDKPane() SDKPane {
	return SDKPane{
		Cursor: 0,
	}
}

// SetPackages updates package list and re-filters
func (p *SDKPane) SetPackages(pkgs []android.SDKPackage) {
	p.Packages = pkgs
	p.ApplyFilter()
}

// ApplyFilter filters the package list by query
func (p *SDKPane) ApplyFilter() {
	if strings.TrimSpace(p.Filter) == "" {
		p.Filtered = p.Packages
	} else {
		query := strings.ToLower(p.Filter)
		var res []android.SDKPackage
		for _, pkg := range p.Packages {
			if strings.Contains(strings.ToLower(pkg.Path), query) ||
				strings.Contains(strings.ToLower(pkg.Description), query) ||
				strings.Contains(strings.ToLower(string(pkg.Category)), query) {
				res = append(res, pkg)
			}
		}
		p.Filtered = res
	}

	if p.Cursor >= len(p.Filtered) {
		p.Cursor = len(p.Filtered) - 1
	}
	if p.Cursor < 0 {
		p.Cursor = 0
	}
}

// Next moves cursor down
func (p *SDKPane) Next() {
	total := len(p.Filtered)
	if total > 0 {
		p.Cursor = (p.Cursor + 1) % total
	}
}

// Prev moves cursor up
func (p *SDKPane) Prev() {
	total := len(p.Filtered)
	if total > 0 {
		p.Cursor = (p.Cursor - 1 + total) % total
	}
}

// SelectedPackage returns highlighted package
func (p *SDKPane) SelectedPackage() *android.SDKPackage {
	if len(p.Filtered) == 0 || p.Cursor < 0 || p.Cursor >= len(p.Filtered) {
		return nil
	}
	return &p.Filtered[p.Cursor]
}

// View renders SDK Manager pane
func (p *SDKPane) View() string {
	boxStyle := styles.InactivePane
	if p.IsActive {
		boxStyle = styles.ActivePane
	}

	var installedCount int
	for _, pkg := range p.Packages {
		if pkg.Installed {
			installedCount++
		}
	}

	header := lipgloss.JoinHorizontal(lipgloss.Center,
		styles.TitleStyle.Render("📦 [2] SDK Manager (android.exe)"),
		"  ",
		styles.BadgeSuccess.Render(fmt.Sprintf("%d Installed", installedCount)),
	)

	var rows []string

	if len(p.Filtered) == 0 {
		rows = append(rows,
			"",
			styles.MutedItemStyle.Render("No SDK packages matched filter."),
			styles.DescStyle.Render("Press [i] to install custom package or [r] to refresh."),
		)
	} else {
		for i, pkg := range p.Filtered {
			var icon string
			if pkg.Installed {
				icon = styles.BadgeSuccess.Render("✓")
			} else {
				icon = styles.DescStyle.Render("○")
			}

			catBadge := lipgloss.NewStyle().Foreground(styles.ColorCyan).Render(fmt.Sprintf("[%s]", pkg.Category))
			line := fmt.Sprintf("%s %s %-32s", icon, catBadge, pkg.Path)

			if i == p.Cursor && p.IsActive {
				rows = append(rows, styles.SelectedItemStyle.Width(p.Width-6).Render("▶ "+line))
			} else {
				rows = append(rows, styles.ItemStyle.Width(p.Width-6).Render("  "+line))
			}
		}
	}

	// Key hints
	hints := lipgloss.JoinHorizontal(lipgloss.Left,
		styles.KeyStyle.Render("[i]"), styles.DescStyle.Render(" Install SDK  "),
		styles.KeyStyle.Render("[u]"), styles.DescStyle.Render(" Update  "),
		styles.KeyStyle.Render("[d]"), styles.DescStyle.Render(" Remove  "),
		styles.KeyStyle.Render("[/]"), styles.DescStyle.Render(" Filter"),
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
