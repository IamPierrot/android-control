package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
	"github.com/iampierrot/androidctl/internal/android"
	"github.com/iampierrot/androidctl/internal/config"
	"github.com/iampierrot/androidctl/internal/ui/styles"
)

// ModalType re-exports modal dialog type from config
type ModalType = config.ModalType

const (
	ModalNone       = config.ModalNone
	ModalInstallSDK = config.ModalInstallSDK
	ModalCreateAVD  = config.ModalCreateAVD
	ModalConfirm    = config.ModalConfirm
	ModalOutputLog  = config.ModalOutputLog
	ModalHelp       = config.ModalHelp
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

	// Create Custom Preset options
	PresetTitleInput textinput.Model
	PresetTagInput   textinput.Model
	PresetDescInput  textinput.Model
	PresetPkgsInput  textinput.Model
	PresetAVDInput   textinput.Model
	PresetImgInput   textinput.Model

	// Export / Import Preset options
	ExportPathInput textinput.Model
	ImportPathInput textinput.Model

	// Confirm dialog buttons (0: Yes, 1: No)
	ConfirmButtonIndex int
	ConfirmFunc        func()

	// Output logs & spinner
	OutputLog string
	IsRunning bool
	IsError   bool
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
	tiCustom.Width = 56

	tiAVD := textinput.New()
	tiAVD.Placeholder = "Pixel_8_API_34"
	tiAVD.SetValue("Pixel_8_API_34")
	tiAVD.Width = 56

	tiTitle := textinput.New()
	tiTitle.Placeholder = "e.g. Godot 4 Android / Unity 2024 / Custom Stack"
	tiTitle.Width = 70

	tiTag := textinput.New()
	tiTag.Placeholder = "e.g. Game Dev / Enterprise C# / Mobile Hybrid"
	tiTag.Width = 70

	tiDesc := textinput.New()
	tiDesc.Placeholder = "e.g. Custom Android development environment with NDK & CMake"
	tiDesc.Width = 70

	tiPkgs := textinput.New()
	tiPkgs.Placeholder = "platforms;android-35, build-tools;35.0.0, platform-tools, emulator, system-images;android-35;google_apis;x86_64"
	tiPkgs.Width = 70

	tiAVDName := textinput.New()
	tiAVDName.Placeholder = "e.g. Pixel_8_Custom_API35"
	tiAVDName.Width = 70

	tiImg := textinput.New()
	tiImg.Placeholder = "e.g. system-images;android-35;google_apis;x86_64"
	tiImg.Width = 70

	tiExport := textinput.New()
	tiExport.Placeholder = "e.g. ./androidctl_presets_backup.json"
	tiExport.SetValue("androidctl_presets_export.json")
	tiExport.Width = 70

	tiImport := textinput.New()
	tiImport.Placeholder = "e.g. ./androidctl_presets_backup.json"
	tiImport.SetValue("androidctl_presets_export.json")
	tiImport.Width = 70

	return ModalState{
		Type:             ModalNone,
		Spinner:          sp,
		CustomInput:      tiCustom,
		AVDNameInput:     tiAVD,
		PresetTitleInput: tiTitle,
		PresetTagInput:   tiTag,
		PresetDescInput:  tiDesc,
		PresetPkgsInput:  tiPkgs,
		PresetAVDInput:   tiAVDName,
		PresetImgInput:   tiImg,
		ExportPathInput:  tiExport,
		ImportPathInput:  tiImport,
		IsError:          false,
	}
}

// OpenInstallSDK sets up an interactive catalog of uninstalled recommended packages & custom search
func (m *ModalState) OpenInstallSDK(selectedPkg *android.SDKPackage, allPackages []android.SDKPackage) {
	m.Type = ModalInstallSDK
	m.Title = "📦 Install SDK Component (via android cli)"

	// Build map of already installed packages to exclude them
	installedMap := make(map[string]bool)
	for _, p := range allPackages {
		if p.Installed {
			installedMap[p.Path] = true
			installedMap[strings.ReplaceAll(p.Path, ";", "/")] = true
			installedMap[strings.ReplaceAll(p.Path, "/", ";")] = true
		}
	}

	masterOptions := [][]OptionItem{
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

	// Filter out already installed components
	var filteredOptions [][]OptionItem
	for _, catOpts := range masterOptions {
		var uninstalledInCat []OptionItem
		for _, opt := range catOpts {
			if !installedMap[opt.Value] && !installedMap[strings.ReplaceAll(opt.Value, ";", "/")] {
				uninstalledInCat = append(uninstalledInCat, opt)
			}
		}
		filteredOptions = append(filteredOptions, uninstalledInCat)
	}
	m.SDKOptions = filteredOptions

	// Determine initial selection and focus
	selectedTarget := ""
	if selectedPkg != nil {
		selectedTarget = selectedPkg.Path
	}

	foundInPresets := false
	if selectedTarget != "" && (!selectedPkg.Installed) {
		for catIdx, catOpts := range m.SDKOptions {
			for optIdx, opt := range catOpts {
				if strings.EqualFold(opt.Value, selectedTarget) || strings.EqualFold(strings.ReplaceAll(opt.Value, ";", "/"), strings.ReplaceAll(selectedTarget, ";", "/")) {
					m.SDKCategoryIndex = catIdx
					m.SDKOptionIndex = optIdx
					m.FocusIndex = 0 // List focused
					m.CustomInput.SetValue(selectedTarget)
					m.CustomInput.Blur()
					foundInPresets = true
					break
				}
			}
			if foundInPresets {
				break
			}
		}

		// If uninstalled package was selected but not in presets, focus directly on CustomInput with value prefilled
		if !foundInPresets {
			m.FocusIndex = 1 // Custom input focused
			m.CustomInput.SetValue(selectedTarget)
			m.CustomInput.Focus()
			// Default category to first non-empty category
			for i, catOpts := range m.SDKOptions {
				if len(catOpts) > 0 {
					m.SDKCategoryIndex = i
					m.SDKOptionIndex = 0
					break
				}
			}
		}
	} else {
		// Default to first non-empty category
		m.FocusIndex = 0
		m.CustomInput.SetValue("")
		m.CustomInput.Blur()
		m.SDKCategoryIndex = 0
		m.SDKOptionIndex = 0
		for i, catOpts := range m.SDKOptions {
			if len(catOpts) > 0 {
				m.SDKCategoryIndex = i
				m.SDKOptionIndex = 0
				break
			}
		}
	}
}

// OpenCreateAVD sets up interactive wizard for creating virtual devices using installed system images
func (m *ModalState) OpenCreateAVD(allPackages []android.SDKPackage) {
	m.Type = ModalCreateAVD
	m.Title = "🤖 Create New Virtual Device (avdmanager)"
	m.FocusIndex = 0 // 0: AVD Name, 1: Device Profile, 2: System Image

	m.AVDNameInput.SetValue("Pixel_8_Virtual_Device")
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

	// Extract installed and available system images from packages
	var installedImgs []OptionItem
	var uninstalledImgs []OptionItem
	seenImgs := make(map[string]bool)

	for _, p := range allPackages {
		if p.Category == config.CategorySystemImage || strings.HasPrefix(p.Path, "system-images") {
			cleanPath := strings.ReplaceAll(p.Path, "/", ";")
			canonical := strings.ToLower(cleanPath)
			if seenImgs[canonical] {
				continue
			}
			seenImgs[canonical] = true

			label := p.Description
			if label == "" || label == p.Path {
				label = cleanPath
			}

			item := OptionItem{
				Label:       label,
				Value:       cleanPath,
				Description: cleanPath,
			}

			if p.Installed {
				item.Label = "[Installed] " + label
				installedImgs = append(installedImgs, item)
			} else {
				item.Label = "[Not Installed] " + label
				uninstalledImgs = append(uninstalledImgs, item)
			}
		}
	}

	var finalImgs []OptionItem
	if len(installedImgs) > 0 {
		finalImgs = append(finalImgs, installedImgs...)
	}
	finalImgs = append(finalImgs, uninstalledImgs...)

	if len(finalImgs) == 0 {
		finalImgs = []OptionItem{
			{Label: "Android 15.0 (API 35) Google APIs (x86_64)", Value: "system-images;android-35;google_apis;x86_64", Description: "API 35 Google APIs image"},
			{Label: "Android 14.0 (API 34) Google APIs (x86_64)", Value: "system-images;android-34;google_apis;x86_64", Description: "API 34 Google APIs image"},
		}
	}

	m.ImageOptions = finalImgs
	m.ImageIndex = 0
}

// OpenConfirm shows a confirmation dialog
func (m *ModalState) OpenConfirm(title string, message string, onConfirm func()) {
	m.Type = ModalConfirm
	m.Title = title
	m.Message = message
	m.ConfirmFunc = onConfirm
	m.ConfirmButtonIndex = 0
}

// OpenOutputLog shows command output
func (m *ModalState) OpenOutputLog(title string, initialLog string, isRunning bool, isError bool) {
	m.Type = ModalOutputLog
	m.Title = title
	m.OutputLog = initialLog
	m.IsRunning = isRunning
	m.IsError = isError
}

// OpenHelp displays keybindings
func (m *ModalState) OpenHelp() {
	m.Type = ModalHelp
	m.Title = "androidctl - Keyboard Shortcuts & Reference"
}

// OpenCreatePreset opens the dialog for adding a new custom preset
func (m *ModalState) OpenCreatePreset() {
	m.Type = config.ModalCreatePreset
	m.Title = "⚡ Add Custom Development Preset"
	m.FocusIndex = 0

	m.PresetTitleInput.SetValue("")
	m.PresetTitleInput.Focus()
	m.PresetTagInput.SetValue("")
	m.PresetTagInput.Blur()
	m.PresetDescInput.SetValue("")
	m.PresetDescInput.Blur()
	m.PresetPkgsInput.SetValue("platforms;android-35, build-tools;35.0.0, platform-tools, emulator, system-images;android-35;google_apis;x86_64")
	m.PresetPkgsInput.Blur()
	m.PresetAVDInput.SetValue("Pixel_8_Custom_API35")
	m.PresetAVDInput.Blur()
	m.PresetImgInput.SetValue("system-images;android-35;google_apis;x86_64")
	m.PresetImgInput.Blur()
}

// OpenExportPreset opens the dialog for exporting presets
func (m *ModalState) OpenExportPreset() {
	m.Type = config.ModalExportPreset
	m.Title = "📤 Export Presets to JSON File"
	m.ExportPathInput.SetValue("androidctl_presets_export.json")
	m.ExportPathInput.Focus()
}

// OpenImportPreset opens the dialog for importing presets
func (m *ModalState) OpenImportPreset() {
	m.Type = config.ModalImportPreset
	m.Title = "📥 Import Presets from JSON File"
	m.ImportPathInput.SetValue("androidctl_presets_export.json")
	m.ImportPathInput.Focus()
}

// SelectedPresetData returns a new PresetProfile from the inputs
func (m *ModalState) SelectedPresetData() config.PresetProfile {
	title := strings.TrimSpace(m.PresetTitleInput.Value())
	if title == "" {
		title = "Custom Stack"
	}
	tag := strings.TrimSpace(m.PresetTagInput.Value())
	if tag == "" {
		tag = "Custom Development"
	}
	desc := strings.TrimSpace(m.PresetDescInput.Value())
	if desc == "" {
		desc = "Custom Android development toolchain and emulator configuration."
	}
	rawPkgs := m.PresetPkgsInput.Value()
	var pkgs []string
	rawPkgs = strings.ReplaceAll(rawPkgs, "\n", ",")
	for _, p := range strings.Split(rawPkgs, ",") {
		clean := strings.TrimSpace(p)
		if clean != "" {
			pkgs = append(pkgs, clean)
		}
	}
	if len(pkgs) == 0 {
		pkgs = []string{"platforms;android-35", "build-tools;35.0.0", "platform-tools", "emulator"}
	}

	avdName := strings.TrimSpace(m.PresetAVDInput.Value())
	if avdName == "" {
		avdName = "Custom_Virtual_Device"
	}
	sysImg := strings.TrimSpace(m.PresetImgInput.Value())
	if sysImg == "" {
		sysImg = "system-images;android-35;google_apis;x86_64"
	}

	return config.PresetProfile{
		ID:            "custom-" + strings.ToLower(strings.ReplaceAll(title, " ", "-")),
		Title:         title,
		Tag:           tag,
		Description:   desc,
		Packages:      pkgs,
		AVDName:       avdName,
		DeviceProfile: "pixel_8",
		SystemImage:   sysImg,
		IsCustom:      true,
	}
}

// Close closes the modal
func (m *ModalState) Close() {
	m.Type = ModalNone
	m.OutputLog = ""
	m.IsRunning = false
	m.IsError = false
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

	boxWidth := config.ModalDefaultWidth
	if m.Width-4 < boxWidth && m.Width > 20 {
		boxWidth = m.Width - 4
	}

	var body string

	switch m.Type {
	case ModalInstallSDK:
		body = m.viewInstallSDK(boxWidth)
	case ModalCreateAVD:
		body = m.viewCreateAVD(boxWidth)
	case config.ModalCreatePreset:
		body = m.viewCreatePreset(boxWidth)
	case config.ModalExportPreset:
		body = m.viewExportPreset(boxWidth)
	case config.ModalImportPreset:
		body = m.viewImportPreset(boxWidth)
	case ModalConfirm:
		body = m.viewConfirm(boxWidth)
	case ModalOutputLog:
		body = m.viewOutputLog(boxWidth)
	case ModalHelp:
		body = m.viewHelp(boxWidth)
	}

	return styles.ModalBox.
		Width(boxWidth).
		MaxWidth(boxWidth).
		Render(body)
}

func (m *ModalState) viewExportPreset(boxWidth int) string {
	storagePath := config.GetCustomPresetsFilePath()
	sections := []string{
		styles.TitleStyle.Render(m.Title),
		styles.SubtitleStyle.Render("Export all development presets to a portable JSON backup:"),
		"",
		styles.DescStyle.Render("📁 Current persistent storage location:"),
		styles.MutedItemStyle.Render("  " + storagePath),
		"",
		styles.KeyStyle.Render("▶ Target Export JSON File Path:"),
		m.ExportPathInput.View(),
		"",
		lipgloss.JoinHorizontal(lipgloss.Left,
			styles.KeyStyle.Render("[Enter]"), styles.DescStyle.Render(" Export Presets  •  "),
			styles.KeyStyle.Render("[Esc]"), styles.DescStyle.Render(" Cancel"),
		),
	}
	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

func (m *ModalState) viewImportPreset(boxWidth int) string {
	storagePath := config.GetCustomPresetsFilePath()
	sections := []string{
		styles.TitleStyle.Render(m.Title),
		styles.SubtitleStyle.Render("Import presets from a JSON file and merge into your local presets:"),
		"",
		styles.DescStyle.Render("📁 Destination storage location:"),
		styles.MutedItemStyle.Render("  " + storagePath),
		"",
		styles.KeyStyle.Render("▶ Source JSON File Path:"),
		m.ImportPathInput.View(),
		"",
		lipgloss.JoinHorizontal(lipgloss.Left,
			styles.KeyStyle.Render("[Enter]"), styles.DescStyle.Render(" Import & Save Presets  •  "),
			styles.KeyStyle.Render("[Esc]"), styles.DescStyle.Render(" Cancel"),
		),
	}
	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

func (m *ModalState) viewCreatePreset(boxWidth int) string {
	fields := []struct {
		Label string
		View  string
	}{
		{"1. Preset Title (e.g. Unity 2024 / Godot 4 / Custom):", m.PresetTitleInput.View()},
		{"2. Tech Stack Tag (e.g. Game Dev / Enterprise / Mobile Hybrid):", m.PresetTagInput.View()},
		{"3. Description:", m.PresetDescInput.View()},
		{"4. Required SDK Packages (comma-separated):", m.PresetPkgsInput.View()},
		{"5. Recommended AVD Name (optional):", m.PresetAVDInput.View()},
		{"6. Recommended System Image (optional):", m.PresetImgInput.View()},
	}

	var sections []string
	sections = append(sections,
		styles.TitleStyle.Render(m.Title),
		styles.SubtitleStyle.Render("Configure a reusable custom toolchain and emulator setup:"),
		"",
	)

	for i, f := range fields {
		lbl := styles.DescStyle.Render(f.Label)
		if i == m.FocusIndex {
			lbl = styles.KeyStyle.Render("▶ " + f.Label)
		}
		sections = append(sections, lbl, f.View, "")
	}

	sections = append(sections,
		lipgloss.JoinHorizontal(lipgloss.Left,
			styles.KeyStyle.Render("[Tab/Shift+Tab]"), styles.DescStyle.Render(" Switch Field  •  "),
			styles.KeyStyle.Render("[Enter]"), styles.DescStyle.Render(" Save Custom Preset  •  "),
			styles.KeyStyle.Render("[Esc]"), styles.DescStyle.Render(" Cancel"),
		),
	)

	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

func (m *ModalState) viewInstallSDK(boxWidth int) string {
	innerWidth := boxWidth - 6
	categories := []string{"Platforms", "Build Tools", "System Images", "Essentials"}
	var catHeaders []string

	for i, c := range categories {
		if i == m.SDKCategoryIndex {
			catHeaders = append(catHeaders, styles.HeaderStyle.Render(" "+c+" "))
		} else {
			catHeaders = append(catHeaders, styles.MutedItemStyle.Render(" "+c+" "))
		}
	}

	tabBar := lipgloss.JoinHorizontal(lipgloss.Center, strings.Join(catHeaders, "  "))

	var optLines []string
	if m.SDKCategoryIndex < len(m.SDKOptions) {
		opts := m.SDKOptions[m.SDKCategoryIndex]
		labelWidth := 46
		descWidth := max(innerWidth-labelWidth-8, 15)

		if len(opts) == 0 {
			optLines = append(optLines,
				"",
				styles.BadgeSuccess.Render("✓")+" "+styles.TextStyle.Render("All components in this category are already installed!"),
				styles.DescStyle.Render("Use [Tab] to enter a custom package below, or [←/→] to browse other categories."),
				"",
			)
		} else {
			for i, opt := range opts {
				radio := "○"
				line := fmt.Sprintf("%-46s %s", styles.Truncate(opt.Label, labelWidth), styles.DescStyle.Render(styles.Truncate(opt.Description, descWidth)))
				if i == m.SDKOptionIndex && m.FocusIndex == 0 {
					radio = "●"
					optLines = append(optLines, styles.SelectedItemStyle.Render(fmt.Sprintf(" %s %s", radio, line)))
				} else {
					optLines = append(optLines, styles.ItemStyle.Render(fmt.Sprintf(" %s %s", radio, line)))
				}
			}
		}
	}

	customHeader := styles.DescStyle.Render("Or enter custom SDK package name (e.g. system-images;android-35;google_apis;x86_64):")
	if m.FocusIndex == 1 {
		customHeader = styles.KeyStyle.Render("▶ Enter custom SDK package name:")
	}
	m.CustomInput.Width = max(innerWidth-4, 25)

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

func (m *ModalState) viewCreateAVD(boxWidth int) string {
	innerWidth := boxWidth - 6

	// Section 1: Name Input
	nameLabel := styles.DescStyle.Render("1. AVD Name:")
	if m.FocusIndex == 0 {
		nameLabel = styles.KeyStyle.Render("▶ 1. AVD Name:")
	}
	m.AVDNameInput.Width = max(innerWidth-4, 25)

	// Section 2: Device Profile Selector
	devLabel := styles.DescStyle.Render("2. Hardware Device Profile:")
	if m.FocusIndex == 1 {
		devLabel = styles.KeyStyle.Render("▶ 2. Hardware Device Profile (use ↑/↓ to choose):")
	}

	var devLines []string
	devLabelWidth := 26
	devDescWidth := max(innerWidth-devLabelWidth-8, 15)
	for i, d := range m.DeviceOptions {
		radio := "○"
		line := fmt.Sprintf("%-26s %s", styles.Truncate(d.Label, devLabelWidth), styles.DescStyle.Render(styles.Truncate(d.Description, devDescWidth)))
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
	imgLabelWidth := 48
	imgDescWidth := max(innerWidth-imgLabelWidth-8, 15)
	for i, img := range m.ImageOptions {
		radio := "○"
		line := fmt.Sprintf("%-48s %s", styles.Truncate(img.Label, imgLabelWidth), styles.DescStyle.Render(styles.Truncate(img.Description, imgDescWidth)))
		if i == m.ImageIndex {
			radio = "●"
		}
		if i == m.ImageIndex && m.FocusIndex == 2 {
			imgLines = append(imgLines, styles.SelectedItemStyle.Render(fmt.Sprintf(" %s %s", radio, line)))
		} else {
			imgLines = append(imgLines, styles.ItemStyle.Render(fmt.Sprintf(" %s %s", radio, line)))
		}
	}

	devLimit := min(len(devLines), 4)
	imgLimit := min(len(imgLines), 4)

	return lipgloss.JoinVertical(lipgloss.Left,
		styles.TitleStyle.Render(m.Title),
		styles.SubtitleStyle.Render("Configure your new Android Virtual Device:"),
		"",
		nameLabel,
		m.AVDNameInput.View(),
		"",
		devLabel,
		strings.Join(devLines[:devLimit], "\n"),
		"",
		imgLabel,
		strings.Join(imgLines[:imgLimit], "\n"),
		"",
		lipgloss.JoinHorizontal(lipgloss.Left,
			styles.KeyStyle.Render("[Tab/Shift+Tab]"), styles.DescStyle.Render(" Switch Field  •  "),
			styles.KeyStyle.Render("[↑/↓]"), styles.DescStyle.Render(" Choose Option  •  "),
			styles.KeyStyle.Render("[Enter]"), styles.DescStyle.Render(" Create with avdmanager  •  "),
			styles.KeyStyle.Render("[Esc]"), styles.DescStyle.Render(" Cancel"),
		),
	)
}

func (m *ModalState) viewConfirm(boxWidth int) string {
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

func (m *ModalState) viewOutputLog(boxWidth int) string {
	status := ""
	if m.IsRunning {
		status = " " + m.Spinner.View() + " " + styles.DescStyle.Render("Executing command...")
	} else if m.IsError {
		status = " " + styles.BadgeDanger.Render(" Error ")
	} else {
		status = " " + styles.BadgeSuccess.Render(" Finished ")
	}

	logWidth := max(boxWidth-8, 30)
	innerWidth := logWidth - 4

	// Sanitize output: replace \r\n and standalone \r with \n
	raw := strings.ReplaceAll(m.OutputLog, "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")

	var processedLines []string
	for _, l := range strings.Split(raw, "\n") {
		clean := strings.TrimSpace(l)
		if clean != "" {
			processedLines = append(processedLines, styles.FitLine(clean, innerWidth))
		}
	}

	if len(processedLines) > 10 {
		processedLines = processedLines[len(processedLines)-10:]
	}

	if len(processedLines) == 0 {
		processedLines = append(processedLines, styles.DescStyle.Render("Operation finished with no output messages."))
	}

	logBoxStyle := lipgloss.NewStyle().
		Background(styles.ColorHighlight).
		Foreground(styles.ColorText).
		Padding(1, 2).
		Width(logWidth).
		MaxWidth(logWidth)

	if m.IsError {
		logBoxStyle = logBoxStyle.Border(lipgloss.RoundedBorder()).BorderForeground(styles.ColorDanger)
	}

	logBox := logBoxStyle.Render(strings.Join(processedLines, "\n"))

	titleRender := styles.TitleStyle.Render(m.Title)
	if m.IsError {
		titleRender = styles.DangerStyle.Bold(true).Render(m.Title)
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.JoinHorizontal(lipgloss.Center, titleRender, status),
		"",
		logBox,
		"",
		lipgloss.JoinHorizontal(lipgloss.Left,
			styles.KeyStyle.Render("[Enter / Esc]"), styles.DescStyle.Render(" Close Log"),
		),
	)
}

func (m *ModalState) viewHelp(boxWidth int) string {
	return lipgloss.JoinVertical(lipgloss.Left,
		styles.TitleStyle.Render("androidctl - Keybindings & Controls"),
		"",
		"Pane Navigation:",
		"  • "+styles.KeyStyle.Render("Tab / Shift+Tab")+" : Cycle Panes (1 → 2 → 3 → 4)",
		"  • "+styles.KeyStyle.Render("1")+" : Jump to [1] Environment & Info",
		"  • "+styles.KeyStyle.Render("2")+" : Jump to [2] SDK Manager (android cli)",
		"  • "+styles.KeyStyle.Render("3")+" : Jump to [3] Virtual Devices & Emulators",
		"  • "+styles.KeyStyle.Render("4")+" : Jump to [4] Recommended Presets & Quick Install",
		"  • "+styles.KeyStyle.Render("↑ / ↓")+" : Navigate items (with auto lazy-loading in SDK)",
		"  • "+styles.KeyStyle.Render("PgUp / PgDn")+" : Fast scroll",
		"",
		"Actions:",
		"  • "+styles.KeyStyle.Render("/")+" or "+styles.KeyStyle.Render("f")+" : Filter / Live Search SDK Packages",
		"  • "+styles.KeyStyle.Render("s")+" : Start Emulator / Launch AVD (in Pane [3])",
		"  • "+styles.KeyStyle.Render("k")+" : Stop / Kill Running Emulator (in Pane [3])",
		"  • "+styles.KeyStyle.Render("c")+" : Create New AVD (avdmanager wizard in Pane [3])",
		"  • "+styles.KeyStyle.Render("d")+" : Delete AVD (in Pane [3]) or Remove SDK Package (in Pane [2])",
		"  • "+styles.KeyStyle.Render("i")+" or "+styles.KeyStyle.Render("Enter")+" : Install Selected SDK Package (Pane [2]) or Recommended Preset (Pane [4])",
		"  • "+styles.KeyStyle.Render("u")+" : Update Selected SDK Package",
		"  • "+styles.KeyStyle.Render("r")+" : Refresh All Data from Android CLI",
		"  • "+styles.KeyStyle.Render("q")+" : Quit androidctl",
		"",
		lipgloss.JoinHorizontal(lipgloss.Left,
			styles.KeyStyle.Render("[Enter / Esc]"), styles.DescStyle.Render(" Close Help"),
		),
	)
}
