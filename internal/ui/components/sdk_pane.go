package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/iampierrot/androidctl/internal/android"
	"github.com/iampierrot/androidctl/internal/ui/styles"
)

const initialSDKBatch = 20
const loadMoreBatch = 15

// SDKPane represents the SDK Manager quadrant with virtualized scrolling and lazy loading
type SDKPane struct {
	Packages     []android.SDKPackage
	Filtered     []android.SDKPackage
	Filter       string
	Cursor       int
	ScrollOffset int
	LoadedLimit  int // Lazy load threshold
	IsActive     bool
	IsSyncing    bool // Background sync in progress
	Width        int
	Height       int
}

// NewSDKPane creates a new SDKPane
func NewSDKPane() SDKPane {
	return SDKPane{
		Cursor:       0,
		ScrollOffset: 0,
		LoadedLimit:  initialSDKBatch,
		IsSyncing:    false,
	}
}

// SetPackages updates package list and resets scroll & lazy loading
func (p *SDKPane) SetPackages(pkgs []android.SDKPackage) {
	p.Packages = pkgs
	p.LoadedLimit = initialSDKBatch
	p.ApplyFilter()
}

// AppendPackages progressively merges newly discovered packages from background stream
func (p *SDKPane) AppendPackages(newPkgs []android.SDKPackage) {
	seen := make(map[string]bool)
	for _, existing := range p.Packages {
		seen[existing.Path] = true
	}

	added := false
	for _, np := range newPkgs {
		if !seen[np.Path] {
			p.Packages = append(p.Packages, np)
			seen[np.Path] = true
			added = true
		}
	}

	if added {
		p.ApplyFilter()
	}
}

// ApplyFilter filters the package list by query and adjusts bounds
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

	total := len(p.Filtered)
	if p.LoadedLimit > total {
		p.LoadedLimit = total
	}
	if p.LoadedLimit < initialSDKBatch && total >= initialSDKBatch {
		p.LoadedLimit = initialSDKBatch
	}

	if p.Cursor >= total {
		p.Cursor = total - 1
	}
	if p.Cursor < 0 {
		p.Cursor = 0
	}
	p.adjustScroll()
}

// Next moves cursor down and lazy-loads more items if approaching limit
func (p *SDKPane) Next() {
	total := len(p.Filtered)
	if total == 0 {
		return
	}

	if p.Cursor < total-1 {
		p.Cursor++
		// Lazy-load more items when cursor gets close to currently loaded limit
		if p.Cursor >= p.LoadedLimit-3 && p.LoadedLimit < total {
			p.LoadedLimit += loadMoreBatch
			if p.LoadedLimit > total {
				p.LoadedLimit = total
			}
		}
	} else {
		p.Cursor = 0
	}

	p.adjustScroll()
}

// Prev moves cursor up
func (p *SDKPane) Prev() {
	total := len(p.Filtered)
	if total == 0 {
		return
	}

	if p.Cursor > 0 {
		p.Cursor--
	} else {
		p.Cursor = total - 1
		p.LoadedLimit = total
	}

	p.adjustScroll()
}

// PageDown scrolls down by page height
func (p *SDKPane) PageDown() {
	total := len(p.Filtered)
	if total == 0 {
		return
	}
	p.Cursor += 8
	if p.Cursor >= total {
		p.Cursor = total - 1
	}
	if p.Cursor >= p.LoadedLimit-3 && p.LoadedLimit < total {
		p.LoadedLimit += loadMoreBatch
		if p.LoadedLimit > total {
			p.LoadedLimit = total
		}
	}
	p.adjustScroll()
}

// PageUp scrolls up by page height
func (p *SDKPane) PageUp() {
	p.Cursor -= 8
	if p.Cursor < 0 {
		p.Cursor = 0
	}
	p.adjustScroll()
}

func (p *SDKPane) adjustScroll() {
	visibleRows := p.Height - 6
	if visibleRows < 1 {
		visibleRows = 1
	}

	if p.Cursor < p.ScrollOffset {
		p.ScrollOffset = p.Cursor
	} else if p.Cursor >= p.ScrollOffset+visibleRows {
		p.ScrollOffset = p.Cursor - visibleRows + 1
	}

	maxOffset := len(p.Filtered) - visibleRows
	if maxOffset < 0 {
		maxOffset = 0
	}
	if p.ScrollOffset > maxOffset {
		p.ScrollOffset = maxOffset
	}
	if p.ScrollOffset < 0 {
		p.ScrollOffset = 0
	}
}

// SelectedPackage returns highlighted package
func (p *SDKPane) SelectedPackage() *android.SDKPackage {
	if len(p.Filtered) == 0 || p.Cursor < 0 || p.Cursor >= len(p.Filtered) {
		return nil
	}
	return &p.Filtered[p.Cursor]
}

// View renders SDK Manager pane with virtualized scrolling & strict width clipping
func (p *SDKPane) View() string {
	boxStyle := styles.InactivePane
	if p.IsActive {
		boxStyle = styles.ActivePane
	}

	innerWidth := p.Width - 4
	if innerWidth < 15 {
		innerWidth = 15
	}

	var installedCount int
	for _, pkg := range p.Packages {
		if pkg.Installed {
			installedCount++
		}
	}

	totalItems := len(p.Filtered)
	loadedToShow := p.LoadedLimit
	if loadedToShow > totalItems {
		loadedToShow = totalItems
	}

	// Compact headers according to width
	syncIndicator := ""
	if p.IsSyncing {
		syncIndicator = styles.DescStyle.Render(" (syncing...)")
	}

	var header string
	if innerWidth < 38 {
		header = lipgloss.JoinHorizontal(lipgloss.Left,
			styles.TitleStyle.Render("📦 [2] SDK"),
			" ",
			styles.BadgeSuccess.Render(fmt.Sprintf("%d", installedCount)),
		)
	} else if innerWidth < 50 {
		header = lipgloss.JoinHorizontal(lipgloss.Left,
			styles.TitleStyle.Render("📦 [2] SDK Manager"),
			" ",
			styles.BadgeSuccess.Render(fmt.Sprintf("%d Inst", installedCount)),
			syncIndicator,
		)
	} else {
		header = lipgloss.JoinHorizontal(lipgloss.Left,
			styles.TitleStyle.Render("📦 [2] SDK Manager"),
			" ",
			styles.BadgeSuccess.Render(fmt.Sprintf("%d Installed", installedCount)),
			" ",
			styles.DescStyle.Render(fmt.Sprintf("[%d/%d]", p.Cursor+1, totalItems)),
			syncIndicator,
		)
	}
	header = styles.FitLine(header, innerWidth)

	var rows []string

	if totalItems == 0 {
		rows = append(rows,
			"",
			styles.MutedItemStyle.Render("No SDK packages found."),
			styles.DescStyle.Render("Press [i] to install."),
		)
	} else {
		visibleRows := p.Height - 6
		if visibleRows < 1 {
			visibleRows = 1
		}

		endIdx := p.ScrollOffset + visibleRows
		if endIdx > loadedToShow {
			endIdx = loadedToShow
		}

		for i := p.ScrollOffset; i < endIdx; i++ {
			pkg := p.Filtered[i]
			var icon string
			if pkg.Installed {
				icon = styles.BadgeSuccess.Render("✓")
			} else {
				icon = styles.DescStyle.Render("○")
			}

			// Clean, fixed-length category badge
			var catShort string
			switch pkg.Category {
			case android.CategoryPlatform:
				catShort = "Plat"
			case android.CategoryBuildTools:
				catShort = "Build"
			case android.CategoryPlatformTools:
				catShort = "Tools"
			case android.CategorySystemImage:
				catShort = "Images"
			case android.CategoryCmdlineTools:
				catShort = "CLI"
			case android.CategoryEmulator:
				catShort = "Emu"
			default:
				catShort = "Other"
			}
			catBadge := lipgloss.NewStyle().Foreground(styles.ColorCyan).Render(fmt.Sprintf("[%s]", catShort))

			// Calculate safe available width for package path
			availPathWidth := innerWidth - 16
			if availPathWidth < 6 {
				availPathWidth = 6
			}

			pkgPathClean := strings.ReplaceAll(strings.ReplaceAll(pkg.Path, "\r", ""), "\n", "")
			pathDisplay := styles.Truncate(pkgPathClean, availPathWidth)

			line := fmt.Sprintf("%s %s %s", icon, catBadge, pathDisplay)
			line = styles.FitLine(line, innerWidth-2)

			if i == p.Cursor && p.IsActive {
				rows = append(rows, styles.SelectedItemStyle.Render("▶ "+line))
			} else {
				rows = append(rows, styles.ItemStyle.Render("  "+line))
			}
		}

		// Scroll indicator if there's more to scroll
		if loadedToShow < totalItems && len(rows) < visibleRows {
			rows = append(rows, styles.DescStyle.Render(fmt.Sprintf("  ↓ Scroll for more (%d)...", totalItems-loadedToShow)))
		}
	}

	// Dynamic hints based on width
	var hints string
	if innerWidth < 40 {
		hints = lipgloss.JoinHorizontal(lipgloss.Left,
			styles.KeyStyle.Render("[i]"), styles.DescStyle.Render(" Add "),
			styles.KeyStyle.Render("[u]"), styles.DescStyle.Render(" Upd "),
			styles.KeyStyle.Render("[d]"), styles.DescStyle.Render(" Del"),
		)
	} else {
		hints = lipgloss.JoinHorizontal(lipgloss.Left,
			styles.KeyStyle.Render("[i]"), styles.DescStyle.Render(" Install  "),
			styles.KeyStyle.Render("[u]"), styles.DescStyle.Render(" Update  "),
			styles.KeyStyle.Render("[d]"), styles.DescStyle.Render(" Remove  "),
			styles.KeyStyle.Render("[PgDn]"), styles.DescStyle.Render(" More"),
		)
	}
	hints = styles.FitLine(hints, innerWidth)

	// Clamp rows to exact max height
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
