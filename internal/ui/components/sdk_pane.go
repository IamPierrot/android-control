package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/iampierrot/androidctl/internal/android"
	"github.com/iampierrot/androidctl/internal/ui/styles"
)

type PackageScope int

const (
	AllPackages PackageScope = iota
	InstalledPackages
	AvailablePackages
)

type SDKPane struct {
	Packages     []android.SDKPackage
	Filtered     []android.SDKPackage
	Scope        PackageScope
	GroupTitle   string
	group        map[string]bool
	Filter       string
	FilterInput  textinput.Model
	IsFiltering  bool
	Cursor       int
	ScrollOffset int
	IsActive     bool
	IsSyncing    bool
	Width        int
	Height       int
}

func NewSDKPane() SDKPane {
	input := textinput.New()
	input.Prompt = ""
	input.Placeholder = "Search packages"
	input.CharLimit = 100
	return SDKPane{FilterInput: input}
}

func (p *SDKPane) StartFilter() tea.Cmd {
	p.IsFiltering = true
	return p.FilterInput.Focus()
}

func (p *SDKPane) StopFilter(clear bool) {
	p.IsFiltering = false
	p.FilterInput.Blur()
	if clear {
		p.Filter = ""
		p.FilterInput.SetValue("")
		p.applyFilter()
	}
}

func (p *SDKPane) UpdateFilter(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	p.FilterInput, cmd = p.FilterInput.Update(msg)
	if query := p.FilterInput.Value(); query != p.Filter {
		p.Filter = query
		p.applyFilter()
	}
	return cmd
}

func CanonicalPackageKey(path string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(path), "/", ";"))
}

func (p *SDKPane) SetPackages(packages []android.SDKPackage) {
	p.Packages = make([]android.SDKPackage, 0, len(packages))
	indices := make(map[string]int, len(packages))
	for _, pkg := range packages {
		pkg.Path = strings.ReplaceAll(pkg.Path, "/", ";")
		key := CanonicalPackageKey(pkg.Path)
		if index, found := indices[key]; found {
			existing := &p.Packages[index]
			if pkg.Installed {
				existing.Installed = true
				if pkg.Location != "" {
					existing.Location = pkg.Location
				}
				if pkg.Size != "" {
					existing.Size = pkg.Size
				}
			}
			if existing.Description == "" {
				existing.Description = pkg.Description
			}
			if existing.Version == "" || existing.Version == "Latest" {
				existing.Version = pkg.Version
			}
			continue
		}
		indices[key] = len(p.Packages)
		p.Packages = append(p.Packages, pkg)
	}
	p.applyFilter()
}

func (p *SDKPane) SetScope(scope PackageScope) {
	p.Scope = scope
	p.applyFilter()
}

func (p *SDKPane) SetGroup(title string, paths []string) {
	p.GroupTitle = title
	p.group = make(map[string]bool, len(paths))
	for _, path := range paths {
		p.group[CanonicalPackageKey(path)] = true
	}
	p.applyFilter()
}

func (p *SDKPane) applyFilter() {
	selectedKey := ""
	if selected := p.SelectedPackage(); selected != nil {
		selectedKey = CanonicalPackageKey(selected.Path)
	}
	query := strings.ToLower(strings.TrimSpace(p.Filter))
	p.Filtered = make([]android.SDKPackage, 0, len(p.Packages))
	p.Cursor = 0
	for _, pkg := range p.Packages {
		key := CanonicalPackageKey(pkg.Path)
		if p.GroupTitle != "" && !p.group[key] {
			continue
		}
		if (p.Scope == InstalledPackages && !pkg.Installed) || (p.Scope == AvailablePackages && pkg.Installed) {
			continue
		}
		if query != "" &&
			!strings.Contains(strings.ToLower(pkg.Path), query) &&
			!strings.Contains(strings.ToLower(pkg.Description), query) &&
			!strings.Contains(strings.ToLower(string(pkg.Category)), query) &&
			!strings.Contains(strings.ToLower(pkg.Version), query) {
			continue
		}
		if key == selectedKey {
			p.Cursor = len(p.Filtered)
		}
		p.Filtered = append(p.Filtered, pkg)
	}
	p.Move(0)
}

func (p *SDKPane) Resize(width, height int) {
	p.Width, p.Height = width, height
	p.FilterInput.Width = max(1, width-15)
	p.Move(0)
}

func (p *SDKPane) Move(delta int) {
	p.Cursor = max(0, min(p.Cursor+delta, len(p.Filtered)-1))
	rows := p.PageSize()
	p.ScrollOffset = max(0, p.Cursor-rows+1, min(p.ScrollOffset, p.Cursor, len(p.Filtered)-rows))
}

func (p *SDKPane) PageSize() int {
	if p.Height >= 13 {
		return p.Height - 8
	}
	return max(1, p.Height-6)
}

func (p *SDKPane) SelectedPackage() *android.SDKPackage {
	if p.Cursor < 0 || p.Cursor >= len(p.Filtered) {
		return nil
	}
	return &p.Filtered[p.Cursor]
}

func (p SDKPane) View() string {
	box := styles.InactivePane
	if p.IsActive {
		box = styles.ActivePane
	}
	return box.Width(p.Width - 2).Height(p.Height - 2).Render(p.controls().View())
}

func (p *SDKPane) Click(x, y int) string {
	key := p.controls().KeyAt(x-2, y-1)
	var index int
	if _, err := fmt.Sscanf(key, "package:%d", &index); err == nil {
		p.Move(index - p.Cursor)
		return ""
	}
	return key
}

func (p SDKPane) controls() Controls {
	width := p.Width - 4
	screen := Controls{Width: width}
	title := "2  Packages"
	if p.GroupTitle != "" {
		title += " / " + p.GroupTitle
	}
	screen.Line(paneHeading(width, title, fmt.Sprintf("%d shown", len(p.Filtered)), p.IsActive))
	indicator := func(label string, scope PackageScope) string {
		if p.Scope == scope {
			return "*" + label
		}
		return label
	}
	screen.Buttons(
		Button{indicator("All", AllPackages), "scope-all"},
		Button{indicator("Installed", InstalledPackages), "scope-installed"},
		Button{indicator("Available", AvailablePackages), "scope-available"},
	)
	p.FilterInput.TextStyle = styles.TextStyle
	p.FilterInput.PlaceholderStyle = styles.DescStyle
	screen.Choice(styles.KeyStyle.Render("/ Search: ")+p.FilterInput.View(), "/")

	statusWidth := 11
	versionWidth := 0
	if width >= 52 && p.Height >= 13 {
		versionWidth = 13
	}
	nameWidth := width - statusWidth - versionWidth - 2
	tableRow := func(name, version, status string) string {
		name = lipgloss.NewStyle().Width(nameWidth).Render(styles.FitLine(name, nameWidth))
		if versionWidth > 0 {
			version = lipgloss.NewStyle().Width(versionWidth).Render(styles.FitLine(version, versionWidth))
		} else {
			version = ""
		}
		return name + version + status
	}
	if p.Height >= 13 {
		screen.Line(styles.DescStyle.Bold(true).Render("  " + tableRow("Package", "Version", "Status")))
	}

	end := min(p.ScrollOffset+p.PageSize(), len(p.Filtered))
	for i := p.ScrollOffset; i < end; i++ {
		pkg := p.Filtered[i]
		status := styles.DescStyle.Render("Available")
		if pkg.Installed {
			status = styles.BadgeSuccess.Render("Installed")
		}
		row := tableRow(styles.Truncate(pkg.Path, nameWidth), styles.Truncate(pkg.Version, versionWidth), status)
		screen.Choice(paneRow(row, i == p.Cursor && p.IsActive), fmt.Sprintf("package:%d", i))
	}
	if end == 0 {
		screen.Line(styles.DescStyle.Render("No matching packages."))
	}
	footerLines := 1
	if p.Height >= 13 {
		footerLines = 2
	}
	for len(screen.Lines) < p.Height-2-footerLines {
		screen.Line("")
	}
	detail := fmt.Sprintf("%d packages", len(p.Filtered))
	count := fmt.Sprintf("%d of %d", min(p.Cursor+1, len(p.Filtered)), len(p.Filtered))
	if pkg := p.SelectedPackage(); pkg != nil {
		detail = pkg.Path
		if pkg.Description != "" {
			detail += " · " + pkg.Description
		}
		if pkg.Version != "" {
			count += " · Version " + pkg.Version
		}
	}
	if footerLines == 2 {
		screen.Line(styles.TextStyle.Render(detail))
	}
	if p.IsSyncing {
		count += " · Syncing catalog…"
	}
	screen.Line(styles.DescStyle.Render(count))
	return screen
}
