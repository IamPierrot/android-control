package components

import (
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
	"github.com/iampierrot/androidctl/internal/ui/styles"
)

// ModalType specifies the active popup dialog
type ModalType int

const (
	ModalNone ModalType = iota
	ModalInstallSDK
	ModalCreateAVD
	ModalConfirm
	ModalOutputLog
	ModalHelp
)

// ModalState manages state for popup overlays
type ModalState struct {
	Type        ModalType
	Title       string
	Message     string
	Input1      textinput.Model
	Input2      textinput.Model
	Input3      textinput.Model
	FocusIndex  int
	OutputLog   string
	IsRunning   bool
	Spinner     spinner.Model
	ConfirmFunc func()
	Width       int
	Height      int
}

// NewModalState creates an empty modal state
func NewModalState() ModalState {
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(styles.ColorSecondary)

	t1 := textinput.New()
	t2 := textinput.New()
	t3 := textinput.New()

	return ModalState{
		Type:    ModalNone,
		Spinner: sp,
		Input1:  t1,
		Input2:  t2,
		Input3:  t3,
	}
}

// OpenInstallSDK sets up modal for installing SDK
func (m *ModalState) OpenInstallSDK(initialValue string) {
	m.Type = ModalInstallSDK
	m.Title = "Install SDK Package (via android.exe)"
	m.Message = "Enter the package path to install (e.g. platforms;android-35, build-tools;35.0.0):"
	m.Input1 = textinput.New()
	m.Input1.Placeholder = "platforms;android-35"
	m.Input1.SetValue(initialValue)
	m.Input1.Focus()
	m.Input1.CharLimit = 256
	m.Input1.Width = 46
	m.FocusIndex = 0
	m.OutputLog = ""
	m.IsRunning = false
}

// OpenCreateAVD sets up modal for creating an AVD
func (m *ModalState) OpenCreateAVD() {
	m.Type = ModalCreateAVD
	m.Title = "Create New Android Virtual Device"
	m.Message = "Fill in AVD details:"

	m.Input1 = textinput.New()
	m.Input1.Placeholder = "Pixel_8_API_34"
	m.Input1.SetValue("Pixel_8_API_34")
	m.Input1.Focus()
	m.Input1.Width = 44

	m.Input2 = textinput.New()
	m.Input2.Placeholder = "system-images;android-34;google_apis;x86_64"
	m.Input2.SetValue("system-images;android-34;google_apis;x86_64")
	m.Input2.Width = 44

	m.Input3 = textinput.New()
	m.Input3.Placeholder = "pixel_8"
	m.Input3.SetValue("pixel_8")
	m.Input3.Width = 44

	m.FocusIndex = 0
	m.OutputLog = ""
	m.IsRunning = false
}

// OpenConfirm sets up a confirmation dialog
func (m *ModalState) OpenConfirm(title, message string, onConfirm func()) {
	m.Type = ModalConfirm
	m.Title = title
	m.Message = message
	m.ConfirmFunc = onConfirm
}

// OpenOutputLog shows command output
func (m *ModalState) OpenOutputLog(title string, initialLog string, isRunning bool) {
	m.Type = ModalOutputLog
	m.Title = title
	m.OutputLog = initialLog
	m.IsRunning = isRunning
}

// OpenHelp displays keybindings
func (m *ModalState) OpenHelp() {
	m.Type = ModalHelp
	m.Title = "androidctl - Keyboard Shortcuts & Reference"
}

// Close closes the modal
func (m *ModalState) Close() {
	m.Type = ModalNone
	m.OutputLog = ""
	m.IsRunning = false
}

// View renders the modal dialog
func (m *ModalState) View() string {
	if m.Type == ModalNone {
		return ""
	}

	var body string

	switch m.Type {
	case ModalInstallSDK:
		body = lipgloss.JoinVertical(lipgloss.Left,
			styles.TitleStyle.Render(m.Title),
			"",
			styles.SubtitleStyle.Render(m.Message),
			"",
			m.Input1.View(),
			"",
			lipgloss.JoinHorizontal(lipgloss.Left,
				styles.KeyStyle.Render("[Enter]"), styles.DescStyle.Render(" Install with android.exe  •  "),
				styles.KeyStyle.Render("[Esc]"), styles.DescStyle.Render(" Cancel"),
			),
		)

	case ModalCreateAVD:
		body = lipgloss.JoinVertical(lipgloss.Left,
			styles.TitleStyle.Render(m.Title),
			"",
			styles.DescStyle.Render("AVD Name:"),
			m.Input1.View(),
			"",
			styles.DescStyle.Render("System Image Package:"),
			m.Input2.View(),
			"",
			styles.DescStyle.Render("Device Profile (e.g. pixel_8, pixel_7):"),
			m.Input3.View(),
			"",
			lipgloss.JoinHorizontal(lipgloss.Left,
				styles.KeyStyle.Render("[Tab]"), styles.DescStyle.Render(" Next Field  •  "),
				styles.KeyStyle.Render("[Enter]"), styles.DescStyle.Render(" Create  •  "),
				styles.KeyStyle.Render("[Esc]"), styles.DescStyle.Render(" Cancel"),
			),
		)

	case ModalConfirm:
		body = lipgloss.JoinVertical(lipgloss.Left,
			styles.BadgeDanger.Render(" "+m.Title+" "),
			"",
			styles.TextStyle.Render(m.Message),
			"",
			lipgloss.JoinHorizontal(lipgloss.Left,
				styles.KeyStyle.Render("[y / Enter]"), styles.DescStyle.Render(" Yes, Proceed  •  "),
				styles.KeyStyle.Render("[n / Esc]"), styles.DescStyle.Render(" No, Cancel"),
			),
		)

	case ModalOutputLog:
		status := ""
		if m.IsRunning {
			status = " " + m.Spinner.View() + " " + styles.DescStyle.Render("Executing command...")
		} else {
			status = " " + styles.BadgeSuccess.Render("Finished")
		}

		lines := strings.Split(m.OutputLog, "\n")
		if len(lines) > 12 {
			lines = lines[len(lines)-12:]
		}

		logBox := lipgloss.NewStyle().
			Background(styles.ColorHighlight).
			Foreground(styles.ColorText).
			Padding(1, 2).
			Width(60).
			Render(strings.Join(lines, "\n"))

		body = lipgloss.JoinVertical(lipgloss.Left,
			lipgloss.JoinHorizontal(lipgloss.Center, styles.TitleStyle.Render(m.Title), status),
			"",
			logBox,
			"",
			lipgloss.JoinHorizontal(lipgloss.Left,
				styles.KeyStyle.Render("[Enter / Esc]"), styles.DescStyle.Render(" Close Log"),
			),
		)

	case ModalHelp:
		body = lipgloss.JoinVertical(lipgloss.Left,
			styles.TitleStyle.Render("androidctl - Keybindings & Controls"),
			"",
			"Navigation:",
			"  • "+styles.KeyStyle.Render("Tab / Shift+Tab")+" : Switch Active Pane",
			"  • "+styles.KeyStyle.Render("1, 2, 3, 4")+"       : Jump Directly to Pane",
			"  • "+styles.KeyStyle.Render("↑ / ↓ / j / k")+"    : Navigate List Items",
			"",
			"Actions:",
			"  • "+styles.KeyStyle.Render("s")+" : Start Emulator / Launch AVD",
			"  • "+styles.KeyStyle.Render("k")+" : Stop / Kill Running Emulator",
			"  • "+styles.KeyStyle.Render("i")+" : Install SDK Component via android.exe",
			"  • "+styles.KeyStyle.Render("c")+" : Create New AVD",
			"  • "+styles.KeyStyle.Render("d")+" : Delete AVD or Remove SDK Package",
			"  • "+styles.KeyStyle.Render("r")+" : Refresh All Data from Android CLI",
			"  • "+styles.KeyStyle.Render("q")+" : Quit androidctl",
			"",
			lipgloss.JoinHorizontal(lipgloss.Left,
				styles.KeyStyle.Render("[Enter / Esc]"), styles.DescStyle.Render(" Close Help"),
			),
		)
	}

	return styles.ModalBox.
		Width(64).
		Render(body)
}
