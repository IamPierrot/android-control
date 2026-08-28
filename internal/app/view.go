package app

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/iampierrot/androidctl/internal/ui/components"
	"github.com/iampierrot/androidctl/internal/ui/styles"
)

// View renders the TUI Dashboard or Loading Screen
func (m Model) View() string {
	if m.quitting {
		return ""
	}

	// 1. Loading Screen View
	if m.state == StateLoading {
		return m.viewLoading()
	}

	// 2. Header Banner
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

	var mainContent string

	// 3. Responsive Scaling Layout
	if m.isSmall {
		// Small Screen Adaptive Tabbed Full-Pane Mode
		tabNames := []string{"[1] Info", "[2] SDK", "[3] Devices", "[4] Presets"}
		var tabs []string
		for i, t := range tabNames {
			if PaneID(i) == m.activePane {
				tabs = append(tabs, styles.HeaderStyle.Render(" "+t+" "))
			} else {
				tabs = append(tabs, styles.MutedItemStyle.Render(" "+t+" "))
			}
		}
		navBar := lipgloss.JoinHorizontal(lipgloss.Center, strings.Join(tabs, " "))

		var activeView string
		switch m.activePane {
		case PaneInfo:
			activeView = m.infoPane.View()
		case PaneSDK:
			activeView = m.sdkPane.View()
		case PaneDevice:
			activeView = m.emulatorPane.View()
		case PanePreset:
			activeView = m.presetPane.View()
		}

		mainContent = lipgloss.JoinVertical(lipgloss.Left,
			headerBar,
			"",
			navBar,
			"",
			activeView,
			"",
			m.statusBar.View(),
		)
	} else {
		// Standard 2x2 Grid: [1] Info + [2] SDK on Top, [3] Devices & Emulators + [4] Recommended Presets on Bottom
		topRow := lipgloss.JoinHorizontal(lipgloss.Top,
			m.infoPane.View(),
			" ",
			m.sdkPane.View(),
		)

		bottomRow := lipgloss.JoinHorizontal(lipgloss.Top,
			m.emulatorPane.View(),
			" ",
			m.presetPane.View(),
		)

		mainContent = lipgloss.JoinVertical(lipgloss.Left,
			headerBar,
			"",
			topRow,
			"",
			bottomRow,
			"",
			m.statusBar.View(),
		)
	}

	// 4. Render Modal Overlay if active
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
		mainContent,
	)
}

func (m Model) viewLoading() string {
	boxWidth := 68
	if m.width-4 < boxWidth && m.width > 20 {
		boxWidth = m.width - 4
	}

	logo := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#11111b")).
		Background(styles.ColorSecondary).
		Padding(0, 2).
		Render("🤖 Android Controller")

	title := styles.TitleStyle.Render(" Android CLI Control Center")

	header := lipgloss.JoinHorizontal(lipgloss.Center, logo, "  ", title)

	spinnerLine := fmt.Sprintf(" %s %s", m.loadingSpinner.View(), styles.TextStyle.Render(m.loadingStatus))

	step1 := styles.BadgeSuccess.Render("✓") + styles.TextStyle.Render(" Verifying Environment Variables (ANDROID_HOME, PATH)")
	step2 := styles.BadgeSuccess.Render("✓") + styles.TextStyle.Render(" Inspecting Local SDK Packages & Configured AVDs")
	step3 := m.loadingSpinner.View() + " " + styles.SecondaryStyle.Render("Querying available packages (Need internet connection)...")

	footer := styles.DescStyle.Render("Please wait a moment while we synchronize data from Android CLI...")

	cardContent := lipgloss.JoinVertical(lipgloss.Left,
		header,
		"",
		styles.SubtitleStyle.Render("Initializing Control Center..."),
		"",
		spinnerLine,
		"",
		step1,
		step2,
		step3,
		"",
		footer,
	)

	card := styles.ModalBox.
		Width(boxWidth).
		Render(cardContent)

	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		card,
	)
}
