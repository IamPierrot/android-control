package app

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/iampierrot/androidctl/internal/config"
	"github.com/iampierrot/androidctl/internal/ui/components"
	"github.com/iampierrot/androidctl/internal/ui/styles"
)

type menuMode int

const (
	menuClosed menuMode = iota
	menuCommands
	menuThemes
)

type quickMenu struct {
	mode   menuMode
	index  int
	input  textinput.Model
	notice string
}

type menuEntry struct {
	label, hint, key string
}

func (m *Model) openMenu(mode menuMode) tea.Cmd {
	m.sdkPane.StopFilter(false)
	m.menu = quickMenu{mode: mode}
	if mode == menuThemes {
		for i, entry := range m.menuEntries() {
			if entry.key == string(m.appearance.Theme) {
				m.menu.index = i
				break
			}
		}
		return nil
	}
	m.menu.input = textinput.New()
	m.menu.input.Prompt = "› "
	m.menu.input.Placeholder = "Search commands"
	m.menu.input.Width = max(1, min(60, m.width-2)-7)
	return m.menu.input.Focus()
}

func (m Model) menuEntries() []menuEntry {
	if m.menu.mode == menuThemes {
		background := "Off"
		if m.appearance.TerminalBackground {
			background = "On"
		}
		themes := []menuEntry{
			{"Catppuccin", "Lavender accents", string(config.ThemeCatppuccin)},
			{"Dark", "Warm accents", string(config.ThemeDark)},
			{"Light", "Cool accents", string(config.ThemeLight)},
			{"Use terminal background", background, "background"},
		}
		for i, theme := range themes {
			if theme.key == string(m.appearance.Theme) {
				themes[i].hint = "Active"
			}
		}
		return themes
	}

	entries := []menuEntry{
		{"Change theme", "t", "t"},
		{"Refresh Android SDK", "r", "r"},
		{"Show environment", "1", "1"},
		{"Show SDK packages", "2", "2"},
		{"Show virtual devices", "3", "3"},
		{"Show development presets", "4", "4"},
	}
	if m.activePane == PaneSDK {
		entries = append(entries, menuEntry{"Search SDK packages", "/", "/"})
	}
	for _, action := range m.paneActions() {
		shortcut, name, _ := strings.Cut(action.Label, " ")
		entries = append(entries, menuEntry{name, shortcut, action.Key})
	}
	entries = append(entries, menuEntry{"Show help", "?", "?"}, menuEntry{"Quit androidctl", "q", "q"})

	query := strings.ToLower(strings.TrimSpace(m.menu.input.Value()))
	if query == "" {
		return entries
	}
	matches := entries[:0]
	for _, entry := range entries {
		if strings.Contains(strings.ToLower(entry.label), query) {
			matches = append(matches, entry)
		}
	}
	return matches
}

func (m Model) menuView() (string, components.Controls) {
	width := min(60, m.width-2)
	controls := components.Controls{Width: width - 4}
	if m.menu.mode == menuThemes {
		controls.Line(styles.TitleStyle.Render("Appearance"))
		notice := "Click a theme to apply it"
		if m.menu.notice != "" {
			notice = m.menu.notice
		}
		controls.Line(styles.DescStyle.Render(notice))
	} else {
		controls.Line(styles.TitleStyle.Render("Command palette"))
		input := m.menu.input
		input.PromptStyle = styles.TitleStyle
		input.TextStyle = styles.TextStyle
		input.PlaceholderStyle = styles.DescStyle
		controls.Line(input.View())
	}

	entries := m.menuEntries()
	visible := max(1, min(10, m.height-7))
	start := max(0, m.menu.index-visible+1)
	for i := start; i < min(start+visible, len(entries)); i++ {
		entry := entries[i]
		marker := "  "
		name := styles.TextStyle.Render(entry.label)
		if i == m.menu.index {
			marker = "› "
			name = styles.SelectedItemStyle.Render(entry.label)
		}
		gap := controls.Width - lipgloss.Width(entry.label) - lipgloss.Width(entry.hint) - 2
		if gap > 0 {
			name += strings.Repeat(" ", gap) + styles.DescStyle.Render(entry.hint)
		}
		controls.Choice(marker+name, entry.key)
	}
	if len(entries) == 0 {
		controls.Line(styles.DescStyle.Render("No matching commands"))
	}
	controls.Line("")
	controls.Buttons(components.Button{Label: "Esc Close", Key: "close"})
	return styles.ModalBox.Width(width - 2).Render(controls.View()), controls
}

func (m Model) updateMenu(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEsc, tea.KeyCtrlP:
		m.menu = quickMenu{}
	case tea.KeyUp:
		m.menu.index = max(0, m.menu.index-1)
	case tea.KeyDown:
		m.menu.index = max(0, min(len(m.menuEntries())-1, m.menu.index+1))
	case tea.KeyEnter:
		entries := m.menuEntries()
		if m.menu.index < len(entries) {
			return m.selectMenuEntry(entries[m.menu.index].key)
		}
	default:
		if m.menu.mode == menuCommands {
			var cmd tea.Cmd
			before := m.menu.input.Value()
			m.menu.input, cmd = m.menu.input.Update(msg)
			if m.menu.input.Value() != before {
				m.menu.index = 0
			}
			return m, cmd
		}
	}
	return m, nil
}

func (m Model) selectMenuEntry(key string) (tea.Model, tea.Cmd) {
	if key == "close" {
		m.menu = quickMenu{}
		return m, nil
	}
	if m.menu.mode == menuCommands {
		m.menu = quickMenu{}
		return m.clickShortcut(key)
	}

	for i, entry := range m.menuEntries() {
		if entry.key == key {
			m.menu.index = i
			break
		}
	}
	if key == "background" {
		m.appearance.TerminalBackground = !m.appearance.TerminalBackground
	} else {
		m.appearance.Theme = config.Theme(key)
	}
	styles.ApplyAppearance(m.appearance)
	m.menu.notice = ""
	if err := m.appearance.Save(); err != nil {
		m.menu.notice = "Theme applied; settings could not be saved"
		m.statusBar.Notification = "Could not save appearance: " + err.Error()
	}
	return m, nil
}
