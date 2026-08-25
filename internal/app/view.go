package app

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/iampierrot/androidctl/internal/ui/components"
	"github.com/iampierrot/androidctl/internal/ui/styles"
)

// View renders the 4-quadrant TUI Dashboard and modal overlays
func (m Model) View() string {
	if m.quitting {
		return ""
	}

	// 1. Header Banner
	logo := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#11111b")).
		Background(styles.ColorSecondary).
		Padding(0, 1).
		Render("🤖 androidctl")

	title := styles.TitleStyle.Render(" Android CLI & SDK Control Center")

	headerBar := lipgloss.JoinHorizontal(lipgloss.Center,
		logo,
		title,
	)

	// 2. Main 4-Quadrant Grid
	topRow := lipgloss.JoinHorizontal(lipgloss.Top,
		m.emulatorPane.View(),
		" ",
		m.sdkPane.View(),
	)

	bottomRow := lipgloss.JoinHorizontal(lipgloss.Top,
		m.avdPane.View(),
		" ",
		m.infoPane.View(),
	)

	grid := lipgloss.JoinVertical(lipgloss.Left,
		headerBar,
		"",
		topRow,
		"",
		bottomRow,
		"",
		m.statusBar.View(),
	)

	// 3. Render Modal Overlay if active
	if m.modal.Type != components.ModalNone {
		modalView := m.modal.View()
		return lipgloss.Place(
			m.width,
			m.height,
			lipgloss.Center,
			lipgloss.Center,
			modalView,
		)
	}

	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Left,
		lipgloss.Top,
		grid,
	)
}
