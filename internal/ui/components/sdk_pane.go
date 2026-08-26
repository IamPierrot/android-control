package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/iampierrot/androidctl/internal/android"
	"github.com/iampierrot/androidctl/internal/config"
	"github.com/iampierrot/androidctl/internal/ui/styles"
)

// SDKPane represents the SDK Manager quadrant with virtualized scrolling, lazy loading, and live search/filter
type SDKPane struct {
	Packages     []android.SDKPackage
	Filtered     []android.SDKPackage
	Filter       string
	FilterInput  textinput.Model
	IsFiltering  bool
	Cursor       int
	ScrollOffset int
	LoadedLimit  int // Lazy load threshold
	IsActive     bool
	IsSyncing    bool // Background sync in progress
	Width        int
	Height       int
}

// NewSDKPane creates a new SDKPane with interactive filter input
func NewSDKPane() SDKPane {
	ti := textinput.New()
	ti.Placeholder = "type package name, category or API..."
	ti.Prompt = "🔍 "
	ti.PromptStyle = lipgloss.NewStyle().Foreground(styles.ColorSecondary)
	ti.TextStyle = lipgloss.NewStyle().Foreground(styles.ColorPrimary)
	ti.CharLimit = 48

	return SDKPane{
		Cursor:       0,
		ScrollOffset: 0,
		LoadedLimit:  config.InitialSDKBatch,
		IsSyncing:    false,
		FilterInput:  ti,
		IsFiltering:  false,
	}
}

// StartFilter activates interactive search input mode
func (p *SDKPane) StartFilter() {
	p.IsFiltering = true
	p.FilterInput.Focus()
	p.FilterInput.SetValue(p.Filter)
}

// StopFilter deactivates interactive search input mode
func (p *SDKPane) StopFilter(clear bool) {
	p.IsFiltering = false
	p.FilterInput.Blur()
	if clear {
		p.Filter = ""
		p.FilterInput.SetValue("")
		p.ApplyFilter()
	}
}

// UpdateFilter handles key input when typing into filter bar
func (p *SDKPane) UpdateFilter(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	p.FilterInput, cmd = p.FilterInput.Update(msg)
	p.Filter = p.FilterInput.Value()
	p.ApplyFilter()
	return cmd
}

// CanonicalPackageKey returns normalized unique key for deduplicating packages
func CanonicalPackageKey(path string) string {
	k := strings.ToLower(strings.TrimSpace(path))
	k = strings.ReplaceAll(k, "/", ";")
	return k
}

// SetPackages updates package list, performs deep deduplication, and preserves installed states
func (p *SDKPane) SetPackages(pkgs []android.SDKPackage) {
	pkgMap := make(map[string]android.SDKPackage)
	var orderedKeys []string

	// First record existing packages
	for _, existing := range p.Packages {
		key := CanonicalPackageKey(existing.Path)
		if _, exists := pkgMap[key]; !exists {
			orderedKeys = append(orderedKeys, key)
		}
		pkgMap[key] = existing
	}

	// Merge incoming packages
	for _, incoming := range pkgs {
		key := CanonicalPackageKey(incoming.Path)
		if existing, exists := pkgMap[key]; exists {
			// Merge fields: prioritize Installed status and location
			if incoming.Installed {
				existing.Installed = true
				if incoming.Location != "" {
					existing.Location = incoming.Location
				}
				if incoming.Size != "" {
					existing.Size = incoming.Size
				}
			}
			if existing.Description == "" && incoming.Description != "" {
				existing.Description = incoming.Description
			}
			if (existing.Version == "" || existing.Version == "Latest") && incoming.Version != "" {
				existing.Version = incoming.Version
			}
			pkgMap[key] = existing
		} else {
			orderedKeys = append(orderedKeys, key)
			pkgMap[key] = incoming
		}
	}

	var merged []android.SDKPackage
	for _, k := range orderedKeys {
		item := pkgMap[k]
		// Standardize displayed path format
		item.Path = strings.ReplaceAll(item.Path, "/", ";")
		merged = append(merged, item)
	}

	p.Packages = merged
	p.LoadedLimit = config.InitialSDKBatch
	p.ApplyFilter()
}

// AppendPackages progressively merges newly discovered packages from background stream
func (p *SDKPane) AppendPackages(newPkgs []android.SDKPackage) {
	pkgMap := make(map[string]int)
	for i, existing := range p.Packages {
		key := CanonicalPackageKey(existing.Path)
		pkgMap[key] = i
	}

	added := false
	for _, np := range newPkgs {
		key := CanonicalPackageKey(np.Path)
		np.Path = strings.ReplaceAll(np.Path, "/", ";")
		if idx, exists := pkgMap[key]; exists {
			// Update existing item if incoming is marked installed
			if np.Installed && !p.Packages[idx].Installed {
				p.Packages[idx].Installed = true
				if np.Location != "" {
					p.Packages[idx].Location = np.Location
				}
				added = true
			}
		} else {
			p.Packages = append(p.Packages, np)
			pkgMap[key] = len(p.Packages) - 1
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
		query := strings.ToLower(strings.TrimSpace(p.Filter))
		var res []android.SDKPackage
		for _, pkg := range p.Packages {
			if strings.Contains(strings.ToLower(pkg.Path), query) ||
				strings.Contains(strings.ToLower(pkg.Description), query) ||
				strings.Contains(strings.ToLower(string(pkg.Category)), query) ||
				strings.Contains(strings.ToLower(pkg.Version), query) {
				res = append(res, pkg)
			}
		}
		p.Filtered = res
	}

	total := len(p.Filtered)
	if p.LoadedLimit > total {
		p.LoadedLimit = total
	}
	if p.LoadedLimit < config.InitialSDKBatch && total >= config.InitialSDKBatch {
		p.LoadedLimit = config.InitialSDKBatch
	}

	if p.Cursor >= total {
		p.Cursor = max(total-1, 0)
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
			p.LoadedLimit += config.LoadMoreBatch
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
		p.LoadedLimit += config.LoadMoreBatch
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
	if p.IsFiltering || p.Filter != "" {
		visibleRows -= 2
	}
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

// View renders SDK Manager pane with virtualized scrolling, live filter bar & strict width clipping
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
	loadedToShow := min(p.LoadedLimit, totalItems)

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

	// Render interactive Search/Filter bar if active or non-empty
	var filterBar string
	if p.IsFiltering || p.Filter != "" {
		p.FilterInput.Width = max(innerWidth-18, 10)
		filterBar = p.FilterInput.View()
		if !p.IsFiltering && p.Filter != "" {
			filterBar = fmt.Sprintf("🔍 Filter: %s %s", styles.SecondaryStyle.Render(p.Filter), styles.DescStyle.Render("[Esc: Clear]"))
		}
		filterBar = styles.FitLine(filterBar, innerWidth)
	}

	if totalItems == 0 {
		if p.Filter != "" {
			rows = append(rows,
				"",
				styles.MutedItemStyle.Render(fmt.Sprintf("No packages matching \"%s\".", styles.Truncate(p.Filter, 20))),
				styles.DescStyle.Render("Press [Esc] to clear search."),
			)
		} else {
			rows = append(rows,
				"",
				styles.MutedItemStyle.Render("No SDK packages found."),
				styles.DescStyle.Render("Press [i] to install."),
			)
		}
	} else {
		visibleRows := p.Height - 6
		if filterBar != "" {
			visibleRows -= 2
		}
		if visibleRows < 1 {
			visibleRows = 1
		}

		endIdx := min(p.ScrollOffset+visibleRows, loadedToShow)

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

	// Dynamic hints based on width & search state
	var hints string
	if p.IsFiltering {
		hints = lipgloss.JoinHorizontal(lipgloss.Left,
			styles.KeyStyle.Render("[Enter]"), styles.DescStyle.Render(" Confirm  "),
			styles.KeyStyle.Render("[Esc]"), styles.DescStyle.Render(" Clear"),
		)
	} else if innerWidth < 45 {
		hints = lipgloss.JoinHorizontal(lipgloss.Left,
			styles.KeyStyle.Render("[i]"), styles.DescStyle.Render(" Add "),
			styles.KeyStyle.Render("[/]"), styles.DescStyle.Render(" Find "),
			styles.KeyStyle.Render("[d]"), styles.DescStyle.Render(" Del"),
		)
	} else {
		hints = lipgloss.JoinHorizontal(lipgloss.Left,
			styles.KeyStyle.Render("[i]"), styles.DescStyle.Render(" Install  "),
			styles.KeyStyle.Render("[/]"), styles.DescStyle.Render(" Filter  "),
			styles.KeyStyle.Render("[u]"), styles.DescStyle.Render(" Update  "),
			styles.KeyStyle.Render("[d]"), styles.DescStyle.Render(" Remove"),
		)
	}
	hints = styles.FitLine(hints, innerWidth)

	// Build inner content
	var contentElements []string
	contentElements = append(contentElements, header, "")
	if filterBar != "" {
		contentElements = append(contentElements, filterBar, "")
	}
	contentElements = append(contentElements, strings.Join(rows, "\n"), "", hints)

	content := lipgloss.JoinVertical(lipgloss.Left, contentElements...)

	return boxStyle.
		Width(p.Width).
		MaxWidth(p.Width).
		Height(p.Height).
		MaxHeight(p.Height).
		Render(content)
}
