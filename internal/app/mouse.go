package app

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/iampierrot/androidctl/internal/ui/components"
)

func (m Model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if m.state != StateDashboard || m.width < 36 || m.height < 12 {
		return m, nil
	}
	wheel := 0
	switch msg.Button {
	case tea.MouseButtonWheelUp:
		wheel = -1
	case tea.MouseButtonWheelDown:
		wheel = 1
	case tea.MouseButtonLeft:
		if msg.Action != tea.MouseActionPress {
			return m, nil
		}
	default:
		return m, nil
	}
	if m.modal.Type != components.ModalNone {
		if wheel != 0 {
			if wheel < 0 {
				return m.handleModalKeys(tea.KeyMsg{Type: tea.KeyUp})
			}
			return m.handleModalKeys(tea.KeyMsg{Type: tea.KeyDown})
		}
		key, cmd := m.modal.Click(msg.X, msg.Y-1)
		switch key {
		case "":
			return m, cmd
		case "enter":
			return m.handleModalKeys(tea.KeyMsg{Type: tea.KeyEnter})
		case "esc":
			return m.handleModalKeys(tea.KeyMsg{Type: tea.KeyEsc})
		default:
			return m.handleModalKeys(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
		}
	}
	if m.menu.mode != menuClosed {
		dialog, controls := m.menuView()
		width, height := lipgloss.Size(dialog)
		x := msg.X - (m.width-width)/2
		y := msg.Y - (m.height-height)/2
		if x < 0 || x >= width || y < 0 || y >= height {
			if wheel == 0 {
				m.menu = quickMenu{}
			}
			return m, nil
		}
		switch {
		case wheel < 0:
			return m.updateMenu(tea.KeyMsg{Type: tea.KeyUp})
		case wheel > 0:
			return m.updateMenu(tea.KeyMsg{Type: tea.KeyDown})
		}
		if key := controls.KeyAt(x-2, y-1); key != "" {
			return m.selectMenuEntry(key)
		}
		return m, nil
	}
	layout := m.dashboardLayout()
	if len(layout.panes) == 0 || msg.X < 0 || msg.X >= m.width {
		return m, nil
	}

	for _, pane := range layout.panes {
		x, y := msg.X-pane.x, msg.Y-pane.y
		if x < 0 || x >= pane.width || y < 0 || y >= pane.height {
			continue
		}
		if wheel != 0 {
			m.moveSelection(pane.id, wheel)
			return m, nil
		}

		var key string
		if x > 0 && x < pane.width-1 {
			switch pane.id {
			case PaneSDK:
				key = m.sdkPane.Click(x, y)
			case PaneDevice:
				m.emulatorPane.SelectRow(y)
			case PanePreset:
				m.presetPane.SelectRow(y)
			}
		}
		m.activePane = pane.id
		m.updateActivePaneFocus()
		if key != "" {
			return m.clickShortcut(key)
		}
		m.sdkPane.StopFilter(false)
		return m, nil
	}

	if wheel == 0 {
		key := layout.header.KeyAt(msg.X, msg.Y)
		if msg.Y >= layout.footerY {
			key = layout.footer.KeyAt(msg.X, msg.Y-layout.footerY)
		}
		if key != "" {
			return m.clickShortcut(key)
		}
	}
	return m, nil
}

func (m Model) clickShortcut(key string) (tea.Model, tea.Cmd) {
	if key == "/" && m.sdkPane.IsFiltering {
		return m, nil
	}
	m.sdkPane.StopFilter(false)
	return m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
}

func (m *Model) moveSelection(pane PaneID, delta int) {
	switch pane {
	case PaneSDK:
		m.sdkPane.Move(delta)
	case PaneDevice:
		m.emulatorPane.Cursor = max(0, min(m.emulatorPane.Cursor+delta, len(m.emulatorPane.AVDs)-1))
	case PanePreset:
		m.presetPane.Cursor = max(0, min(m.presetPane.Cursor+delta, len(m.presetPane.Presets)-1))
	}
}
