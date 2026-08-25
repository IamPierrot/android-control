package components

import (
	"fmt"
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

// OptionItem represents a selectable choice in modal lists
type OptionItem struct {
	Label       string
	Value       string
	Description string
	Category    string
}

// ModalState manages state for interactive selectable popup overlays
type ModalState struct {
	Type    ModalType
	Title   string
	Message string

	// Active Focus in Multi-field forms (0, 1, 2)
	FocusIndex int

	// Install SDK interactive options
	SDKCategoryIndex int
	SDKOptions       [][]OptionItem
	SDKOptionIndex   int
	CustomInput      textinput.Model

	// Create AVD interactive options
	AVDNameInput  textinput.Model
	DeviceOptions []OptionItem
	DeviceIndex   int
	ImageOptions  []OptionItem
	ImageIndex    int

	// Confirm dialog buttons (0: Yes, 1: No)
	ConfirmButtonIndex int
	ConfirmFunc        func()

	// Output logs & spinner
	OutputLog string
	IsRunning bool
	Spinner   spinner.Model

	Width  int
	Height int
}

// NewModalState creates an initialized modal state
func NewModalState() ModalState {
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(styles.ColorSecondary)

	tiCustom := textinput.New()
	tiCustom.Placeholder = "Type custom package (e.g. platforms;android-35)..."
	tiCustom.Width = 48

	tiAVD := textinput.New()
	tiAVD.Placeholder = "Pixel_8_API_34"
	tiAVD.SetValue("Pixel_8_API_34")
	tiAVD.Width = 48

	return ModalState{
		Type:         ModalNone,
		Spinner:      sp,
		CustomInput:  tiCustom,
		AVDNameInput: tiAVD,
	}
}

// OpenInstallSDK sets up an interactive catalog of recommended packages & search
func (m *ModalState) OpenInstallSDK(initialValue string) {
	m.Type = ModalInstallSDK
	m.Title = "📦 Install SDK Component (via android cli)"
	m.FocusIndex = 0 // 0: Categories/List, 1: Custom input
	m.SDKCategoryIndex = 0
	m.SDKOptionIndex = 0

	m.CustomInput.SetValue(initialValue)

	m.SDKOptions = [][]OptionItem{
		// 0: Platforms
		{
			{Label: "Android 15 (API 35) Platform", Value: "platforms;android-35", Description: "Latest Android SDK platform"},
			{Label: "Android 14 (API 34) Platform", Value: "platforms;android-34", Description: "Standard Android 14 SDK platform"},
			{Label: "Android 13 (API 33) Platform", Value: "platforms;android-33", Description: "Android 13 Tiramisu platform"},
			{Label: "Android 12L (API 32) Platform", Value: "platforms;android-32", Description: "Android 12L large-screen platform"},
			{Label: "Android 12 (API 31) Platform", Value: "platforms;android-31", Description: "Android 12 Snow Cone platform"},
		},
		// 1: Build Tools
		{
			{Label: "Build-Tools 35.0.0", Value: "build-tools;35.0.0", Description: "Latest Android build tools & compiler"},
			{Label: "Build-Tools 34.0.0", Value: "build-tools;34.0.0", Description: "Stable Android 14 build tools"},
			{Label: "Build-Tools 33.0.2", Value: "build-tools;33.0.2", Description: "Stable Android 13 build tools"},
		},
		// 2: System Images
		{
			{Label: "Android 15 Google APIs (x86_64)", Value: "system-images;android-35;google_apis;x86_64", Description: "API 35 emulator image with Google APIs"},
			{Label: "Android 14 Google APIs (x86_64)", Value: "system-images;android-34;google_apis;x86_64", Description: "API 34 emulator image with Google APIs"},
			{Label: "Android 14 Google APIs (arm64-v8a)", Value: "system-images;android-34;google_apis;arm64-v8a", Description: "API 34 Apple Silicon / ARM64 emulator"},
			{Label: "Android 14 Google Play (x86_64)", Value: "system-images;android-34;google_apis_playstore;x86_64", Description: "API 34 with Play Store services"},
		},
		// 3: Essentials
		{
			{Label: "Platform-Tools (adb, fastboot)", Value: "platform-tools", Description: "Essential device communication tools"},
			{Label: "Android Emulator", Value: "emulator", Description: "Hardware-accelerated virtual device emulator"},
			{Label: "Command-line Tools (latest)", Value: "cmdline-tools;latest", Description: "Core sdkmanager and avdmanager tools"},
		},
	}
}

// OpenCreateAVD sets up interactive wizard for creating virtual devices
func (m *ModalState) OpenCreateAVD() {
	m.Type = ModalCreateAVD
	m.Title = "🤖 Create New Virtual Device (avdmanager)"
	m.FocusIndex = 0 // 0: AVD Name, 1: Device Profile, 2: System Image

	m.AVDNameInput.SetValue("Pixel_8_API_34")
	m.AVDNameInput.Focus()

	m.DeviceOptions = []OptionItem{
		{Label: "Pixel 8 Pro", Value: "pixel_8_pro", Description: "1344 x 2992 (480 dpi, 6.7\")"},
		{Label: "Pixel 8", Value: "pixel_8", Description: "1080 x 2400 (420 dpi, 6.2\")"},
		{Label: "Pixel 7 Pro", Value: "pixel_7_pro", Description: "1440 x 3120 (512 dpi, 6.7\")"},
		{Label: "Pixel 7", Value: "pixel_7", Description: "1080 x 2400 (420 dpi, 6.3\")"},
		{Label: "Pixel 6", Value: "pixel_6", Description: "1080 x 2400 (420 dpi, 6.4\")"},
		{Label: "Medium Phone", Value: "medium_phone", Description: "1080 x 2400 (420 dpi, 6.0\")"},
		{Label: "Tablet 10.1\" WXGA", Value: "10.1in WXGA (Tablet)", Description: "1280 x 800 (160 dpi, 10.1\")"},
	}
	m.DeviceIndex = 1 // Default Pixel 8

	m.ImageOptions = []OptionItem{
		{Label: "Android 14.0 (API 34) Google APIs (x86_64)", Value: "system-images;android-34;google_apis;x86_64", Description: "Recommended stable Google APIs image"},
		{Label: "Android 15.0 (API 35) Google APIs (x86_64)", Value: "system-images;android-35;google_apis;x86_64", Description: "Latest Android 15 Google APIs image"},
		{Label: "Android 14.0 (API 34) Google APIs (arm64-v8a)", Value: "system-images;android-34;google_apis;arm64-v8a", Description: "Apple Silicon M1/M2/M3 native image"},
		{Label: "Android 14.0 (API 34) Google Play (x86_64)", Value: "system-images;android-34;google_apis_playstore;x86_64", Description: "With official Play Store"},
		{Label: "Android 13.0 (API 33) Google APIs (x86_64)", Value: "system-images;android-33;google_apis;x86_64", Description: "Android 13 Tiramisu image"},
	}
	m.ImageIndex = 0
}

// OpenConfirm sets up a confirmation dialog
func (m *ModalState) OpenConfirm(title, message string, onConfirm func()) {
	m.Type = ModalConfirm
	m.Title = title
	m.Message = message
	m.ConfirmButtonIndex = 0 // default on "Yes"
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

// SelectedSDKPackage returns the package string from the install modal
func (m *ModalState) SelectedSDKPackage() string {
	if m.FocusIndex == 1 { // custom text input
		return strings.TrimSpace(m.CustomInput.Value())
	}
	if m.SDKCategoryIndex >= 0 && m.SDKCategoryIndex < len(m.SDKOptions) {
		opts := m.SDKOptions[m.SDKCategoryIndex]
		if m.SDKOptionIndex >= 0 && m.SDKOptionIndex < len(opts) {
			return opts[m.SDKOptionIndex].Value
		}
	}
	return strings.TrimSpace(m.CustomInput.Value())
}

// SelectedAVDParams returns the parameters for AVD creation
func (m *ModalState) SelectedAVDParams() (name, image, profile string) {
	name = strings.TrimSpace(m.AVDNameInput.Value())
	if name == "" {
		name = "Android_Virtual_Device"
	}
	if m.ImageIndex >= 0 && m.ImageIndex < len(m.ImageOptions) {
		image = m.ImageOptions[m.ImageIndex].Value
	}
	if m.DeviceIndex >= 0 && m.DeviceIndex < len(m.DeviceOptions) {
		profile = m.DeviceOptions[m.DeviceIndex].Value
	}
	return name, image, profile
}

// View renders the modal dialog
func (m *ModalState) View() string {
	if m.Type == ModalNone {
		return ""
	}

	var body string

	switch m.Type {
	case ModalInstallSDK:
		body = m.viewInstallSDK()
	case ModalCreateAVD:
		body = m.viewCreateAVD()
	case ModalConfirm:
		body = m.viewConfirm()
	case ModalOutputLog:
		body = m.viewOutputLog()
	case ModalHelp:
		body = m.viewHelp()
	}

	boxWidth := 72
	if m.Width-4 < boxWidth && m.Width > 20 {
		boxWidth = m.Width - 4
	}

	return styles.ModalBox.
		Width(boxWidth).
		Render(body)
}

func (m *ModalState) viewInstallSDK() string {
	categories := []string{"Platforms", "Build Tools", "System Images", "Essentials"}
	var catHeaders []string

	for i, c := range categories {
		if i == m.SDKCategoryIndex {
			catHeaders = append(catHeaders, styles.HeaderStyle.Render(" "+c+" "))
		} else {
			catHeaders = append(catHeaders, styles.MutedItemStyle.Render(" "+c+" "))
		}
	}

	tabBar := lipgloss.JoinHorizontal(lipgloss.Center, strings.Join(catHeaders, " "))

	var optLines []string
	if m.SDKCategoryIndex < len(m.SDKOptions) {
		opts := m.SDKOptions[m.SDKCategoryIndex]
		for i, opt := range opts {
			radio := "○"
			line := fmt.Sprintf("%-34s %s", opt.Label, styles.DescStyle.Render(opt.Description))
			if i == m.SDKOptionIndex && m.FocusIndex == 0 {
				radio = "●"
				optLines = append(optLines, styles.SelectedItemStyle.Render(fmt.Sprintf(" %s %s", radio, line)))
			} else {
				optLines = append(optLines, styles.ItemStyle.Render(fmt.Sprintf(" %s %s", radio, line)))
			}
		}
	}

	customHeader := styles.DescStyle.Render("Or enter custom SDK package name:")
	if m.FocusIndex == 1 {
		customHeader = styles.KeyStyle.Render("▶ Enter custom SDK package name:")
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		styles.TitleStyle.Render(m.Title),
		styles.SubtitleStyle.Render("Select a recommended package or type a custom package to install with android cli"),
		"",
		tabBar,
		"",
		strings.Join(optLines, "\n"),
		"",
		customHeader,
		m.CustomInput.View(),
		"",
		lipgloss.JoinHorizontal(lipgloss.Left,
			styles.KeyStyle.Render("[←/→]"), styles.DescStyle.Render(" Tabs  •  "),
			styles.KeyStyle.Render("[↑/↓]"), styles.DescStyle.Render(" Select  •  "),
			styles.KeyStyle.Render("[Tab]"), styles.DescStyle.Render(" Custom Input  •  "),
			styles.KeyStyle.Render("[Enter]"), styles.DescStyle.Render(" Install  •  "),
			styles.KeyStyle.Render("[Esc]"), styles.DescStyle.Render(" Cancel"),
		),
	)
}

func (m *ModalState) viewCreateAVD() string {
	// Section 1: Name Input
	nameLabel := styles.DescStyle.Render("1. AVD Name:")
	if m.FocusIndex == 0 {
		nameLabel = styles.KeyStyle.Render("▶ 1. AVD Name:")
	}

	// Section 2: Device Profile Selector
	devLabel := styles.DescStyle.Render("2. Hardware Device Profile:")
	if m.FocusIndex == 1 {
		devLabel = styles.KeyStyle.Render("▶ 2. Hardware Device Profile (use ↑/↓ to choose):")
	}

	var devLines []string
	for i, d := range m.DeviceOptions {
		radio := "○"
		line := fmt.Sprintf("%-20s %s", d.Label, styles.DescStyle.Render(d.Description))
		if i == m.DeviceIndex {
			radio = "●"
		}
		if i == m.DeviceIndex && m.FocusIndex == 1 {
			devLines = append(devLines, styles.SelectedItemStyle.Render(fmt.Sprintf(" %s %s", radio, line)))
		} else {
			devLines = append(devLines, styles.ItemStyle.Render(fmt.Sprintf(" %s %s", radio, line)))
		}
	}

	// Section 3: System Image Selector
	imgLabel := styles.DescStyle.Render("3. Android System Image (API Level & Arch):")
	if m.FocusIndex == 2 {
		imgLabel = styles.KeyStyle.Render("▶ 3. Android System Image (use ↑/↓ to choose):")
	}

	var imgLines []string
	for i, img := range m.ImageOptions {
		radio := "○"
		line := fmt.Sprintf("%-42s", img.Label)
		if i == m.ImageIndex {
			radio = "●"
		}
		if i == m.ImageIndex && m.FocusIndex == 2 {
			imgLines = append(imgLines, styles.SelectedItemStyle.Render(fmt.Sprintf(" %s %s", radio, line)))
		} else {
			imgLines = append(imgLines, styles.ItemStyle.Render(fmt.Sprintf(" %s %s", radio, line)))
		}
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		styles.TitleStyle.Render(m.Title),
		styles.SubtitleStyle.Render("Configure your new Android Virtual Device:"),
		"",
		nameLabel,
		m.AVDNameInput.View(),
		"",
		devLabel,
		strings.Join(devLines[:4], "\n"), // display top 4 devices
		"",
		imgLabel,
		strings.Join(imgLines[:3], "\n"), // display top 3 images
		"",
		lipgloss.JoinHorizontal(lipgloss.Left,
			styles.KeyStyle.Render("[Tab/Shift+Tab]"), styles.DescStyle.Render(" Switch Field  •  "),
			styles.KeyStyle.Render("[↑/↓]"), styles.DescStyle.Render(" Choose Option  •  "),
			styles.KeyStyle.Render("[Enter]"), styles.DescStyle.Render(" Create with avdmanager  •  "),
			styles.KeyStyle.Render("[Esc]"), styles.DescStyle.Render(" Cancel"),
		),
	)
}

func (m *ModalState) viewConfirm() string {
	btnYes := " [ Yes, Proceed ] "
	btnNo := " [ Cancel ] "

	if m.ConfirmButtonIndex == 0 {
		btnYes = styles.BadgeDanger.Render(" Yes, Proceed ")
		btnNo = styles.ItemStyle.Render(" Cancel ")
	} else {
		btnYes = styles.ItemStyle.Render(" Yes, Proceed ")
		btnNo = styles.SelectedItemStyle.Render(" Cancel ")
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		styles.BadgeDanger.Render(" "+m.Title+" "),
		"",
		styles.TextStyle.Render(m.Message),
		"",
		lipgloss.JoinHorizontal(lipgloss.Center, btnYes, "   ", btnNo),
		"",
		styles.DescStyle.Render("Use [←/→] to choose, [Enter] to confirm, [Esc] to cancel."),
	)
}

func (m *ModalState) viewOutputLog() string {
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
		Width(66).
		Render(strings.Join(lines, "\n"))

	return lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.JoinHorizontal(lipgloss.Center, styles.TitleStyle.Render(m.Title), status),
		"",
		logBox,
		"",
		lipgloss.JoinHorizontal(lipgloss.Left,
			styles.KeyStyle.Render("[Enter / Esc]"), styles.DescStyle.Render(" Close Log"),
		),
	)
}

func (m *ModalState) viewHelp() string {
	return lipgloss.JoinVertical(lipgloss.Left,
		styles.TitleStyle.Render("androidctl - Keybindings & Controls"),
		"",
		"Pane Navigation:",
		"  • "+styles.KeyStyle.Render("Tab / Shift+Tab")+" : Cycle Panes (1 → 2 → 3 → 4)",
		"  • "+styles.KeyStyle.Render("1")+" : Jump to [1] Environment & Info",
		"  • "+styles.KeyStyle.Render("2")+" : Jump to [2] SDK Manager (android cli)",
		"  • "+styles.KeyStyle.Render("3")+" : Jump to [3] Emulator Manager",
		"  • "+styles.KeyStyle.Render("4")+" : Jump to [4] AVD Manager (avdmanager)",
		"  • "+styles.KeyStyle.Render("↑ / ↓")+" : Navigate items (with auto lazy-loading in SDK)",
		"  • "+styles.KeyStyle.Render("PgUp / PgDn")+" : Fast scroll",
		"",
		"Actions:",
		"  • "+styles.KeyStyle.Render("/")+" or "+styles.KeyStyle.Render("f")+" : Filter / Live Search SDK Packages",
		"  • "+styles.KeyStyle.Render("s")+" : Start Emulator / Launch AVD",
		"  • "+styles.KeyStyle.Render("k")+" : Stop / Kill Running Emulator",
		"  • "+styles.KeyStyle.Render("i")+" : Open Interactive SDK Installer (android cli)",
		"  • "+styles.KeyStyle.Render("c")+" : Open Interactive AVD Creator (avdmanager)",
		"  • "+styles.KeyStyle.Render("d")+" : Delete AVD or Remove SDK Package",
		"  • "+styles.KeyStyle.Render("u")+" : Update Selected SDK Package",
		"  • "+styles.KeyStyle.Render("r")+" : Refresh All Data from Android CLI",
		"  • "+styles.KeyStyle.Render("q")+" : Quit androidctl",
		"",
		lipgloss.JoinHorizontal(lipgloss.Left,
			styles.KeyStyle.Render("[Enter / Esc]"), styles.DescStyle.Render(" Close Help"),
		),
	)
}
