package app

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/iampierrot/androidctl/internal/ui/components"
	"github.com/iampierrot/androidctl/internal/ui/styles"
)

type paneBounds struct {
	id            PaneID
	x, y          int
	width, height int
}

type dashboardLayout struct {
	header, footer components.Controls
	panes          []paneBounds
	footerY        int
}

// Use the same rectangles for rendering, list sizes, and mouse coordinates.
func (m Model) dashboardLayout() dashboardLayout {
	header, footer := m.dashboardBars()
	layout := dashboardLayout{header: header, footer: footer, footerY: m.height - len(footer.Lines)}
	top := len(header.Lines)
	height := layout.footerY - top

	switch {
	case m.width >= 78 && height >= 17:
		left := (m.width - 1) * 38 / 100
		right := m.width - left - 1
		upper := height * 58 / 100
		lower := height - upper - 1
		layout.panes = []paneBounds{
			{PaneInfo, 0, top, left, upper},
			{PaneSDK, left + 1, top, right, upper},
			{PaneDevice, 0, top + upper + 1, left, lower},
			{PanePreset, left + 1, top + upper + 1, right, lower},
		}
	case m.width >= 36 && height >= 8:
		layout.panes = []paneBounds{{m.activePane, 0, top, m.width, height}}
	}
	return layout
}

func (m Model) View() string {
	return styles.PaintScreen(m.view(), m.width, m.height)
}

func (m Model) view() string {
	if m.quitting {
		return ""
	}
	if m.width < 36 || m.height < 12 {
		return styles.FitLine("Enlarge terminal to use androidctl", m.width)
	}
	if m.state == StateLoading {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
			styles.FitLine(m.loadingSpinner.View()+" Inspecting local Android SDK…", m.width))
	}
	layout := m.dashboardLayout()
	dashboard := m.dashboardTitle() + "\n" + styles.DescStyle.Render("Enlarge terminal to show the dashboard")
	if len(layout.panes) > 0 {
		body := m.paneView(layout.panes[0].id)
		if len(layout.panes) == 4 {
			top := lipgloss.JoinHorizontal(lipgloss.Top, body, " ", m.paneView(PaneSDK))
			bottom := lipgloss.JoinHorizontal(lipgloss.Top, m.paneView(PaneDevice), " ", m.paneView(PanePreset))
			body = lipgloss.JoinVertical(lipgloss.Left, top, "", bottom)
		}
		dashboard = lipgloss.JoinVertical(lipgloss.Left, layout.header.View(), body, layout.footer.View())
	}
	switch {
	case m.modal.Type != components.ModalNone:
		return overlay(dashboard, m.modal.View(), m.width, m.height, 1)
	case m.menu.mode != menuClosed:
		menu, _ := m.menuView()
		return overlay(dashboard, menu, m.width, m.height, 0)
	default:
		return dashboard
	}
}

func overlay(dashboard, dialog string, width, height, topInset int) string {
	canvas := lipgloss.Place(width, height, lipgloss.Left, lipgloss.Top, dashboard)
	lines := strings.Split(canvas, "\n")
	dialogWidth, dialogHeight := lipgloss.Size(dialog)
	left := max(0, width-dialogWidth) / 2
	top := topInset + max(0, height-topInset-dialogHeight)/2
	right := left + dialogWidth
	for i, line := range strings.Split(dialog, "\n") {
		y := top + i
		if y >= len(lines) {
			break
		}
		before := ansi.Cut(lines[y], 0, left)
		after := ansi.Cut(lines[y], right, width)
		// A wide character can straddle a dialog edge.
		lines[y] = before + strings.Repeat(" ", max(0, left-lipgloss.Width(before))) +
			line + strings.Repeat(" ", max(0, width-right-lipgloss.Width(after))) + after
	}
	return strings.Join(lines, "\n")
}

func (m Model) paneView(id PaneID) string {
	switch id {
	case PaneSDK:
		return m.sdkPane.View()
	case PaneDevice:
		return m.emulatorPane.View()
	case PanePreset:
		return m.presetPane.View()
	case PaneInfo:
		return m.infoPane.View()
	}
	return ""
}

func (m Model) dashboardTitle() string {
	title := m.statusBar.ActivePaneTitle
	if m.activePane == PaneSDK && m.sdkPane.GroupTitle != "" {
		title += "  /  " + m.sdkPane.GroupTitle
	}
	title = styles.TitleStyle.Render("androidctl") + "  /  " + styles.TextStyle.Render(title)
	theme := string(m.appearance.Theme)
	if gap := m.width - lipgloss.Width(title) - lipgloss.Width(theme); gap >= 3 && theme != "" {
		title += strings.Repeat(" ", gap) + styles.DescStyle.Render(theme)
	}
	return styles.FitLine(title, m.width)
}

func (m Model) dashboardBars() (header, footer components.Controls) {
	header.Width, footer.Width = m.width, m.width
	header.Line(m.dashboardTitle())
	tab := func(label, shortcut string, pane PaneID) components.Button {
		if m.activePane == pane {
			label = "*" + label
		}
		return components.Button{Label: label, Key: shortcut}
	}
	header.Buttons(
		tab("1 Info", "1", PaneInfo),
		tab("2 Packages", "2", PaneSDK),
		tab("3 Devices", "3", PaneDevice),
		tab("4 Presets", "4", PanePreset),
	)

	actions := m.paneActions()
	if len(actions) == 0 {
		footer.Line(styles.DescStyle.Render("Tab or 1–4 to focus a pane"))
	} else {
		footer.Buttons(actions...)
	}
	footer.Buttons(
		components.Button{Label: "Ctrl+P Menu", Key: "commands"},
		components.Button{Label: "t Theme", Key: "t"},
		components.Button{Label: "r Refresh", Key: "r"},
		components.Button{Label: "? Help", Key: "?"},
		components.Button{Label: "q Quit", Key: "q"},
	)
	footer.Line(m.statusBar.View())
	return header, footer
}

func (m Model) paneActions() []components.Button {
	switch m.activePane {
	case PaneSDK:
		actions := []components.Button{
			{Label: "i Install", Key: "i"}, {Label: "u Update", Key: "u"},
			{Label: "d Remove", Key: "d"}, {Label: "b Browse", Key: "b"}, {Label: "v New device", Key: "v"},
		}
		if m.sdkPane.GroupTitle != "" {
			actions = append(actions, components.Button{Label: "Esc Back", Key: "back"})
		}
		return actions
	case PaneDevice:
		return []components.Button{
			{Label: "c New", Key: "c"}, {Label: "s Start", Key: "s"}, {Label: "k Stop", Key: "k"},
			{Label: "w Wipe", Key: "w"}, {Label: "d Delete", Key: "d"}, {Label: "p Image", Key: "p"},
		}
	case PanePreset:
		return []components.Button{
			{Label: "i Install", Key: "i"}, {Label: "n New", Key: "n"}, {Label: "e Export", Key: "e"},
			{Label: "m Import", Key: "m"}, {Label: "d Delete", Key: "d"},
			{Label: "p Packages", Key: "p"}, {Label: "v Device", Key: "v"},
		}
	}
	return nil
}
