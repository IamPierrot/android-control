package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/iampierrot/androidctl/internal/android"
	"github.com/iampierrot/androidctl/internal/config"
	"github.com/iampierrot/androidctl/internal/ui/components"
)

// QuickInitDoneMsg signals instant completion of local inspection (<20ms)
type QuickInitDoneMsg struct {
	RefreshID int
	Emulators []android.EmulatorInstance
	AVDs      []android.AVDInfo
	SDKs      []android.SDKPackage
	Info      android.SystemInfo
	Err       error
}

// FullSDKCatalogLoadedMsg delivers the complete asynchronously fetched SDK catalog
type FullSDKCatalogLoadedMsg struct {
	RefreshID int
	Packages  []android.SDKPackage
	Err       error
}

// CommandDoneMsg signals completion of an asynchronous command
type CommandDoneMsg struct {
	Action string
	Output string
	Err    error
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.loadingSpinner.Tick,
		m.quickInitCmd(),
		m.modal.Spinner.Tick,
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.updatePaneDimensions()
		m.menu.input.Width = max(1, min(60, m.width-2)-7)

	case QuickInitDoneMsg:
		if msg.RefreshID != m.refreshID {
			return m, nil
		}
		// 1. Instant local population (<20ms)
		m.emulatorPane.Emulators = msg.Emulators
		m.emulatorPane.AVDs = msg.AVDs
		m.emulatorPane.Cursor = min(m.emulatorPane.Cursor, max(0, len(msg.AVDs)-1))
		m.sdkPane.SetPackages(msg.SDKs)
		m.sdkPane.IsSyncing = true
		m.presetPane.Packages = m.sdkPane.Packages
		m.infoPane.Info = msg.Info
		m.statusBar.Notification = "System ready. Syncing full catalog in background..."

		// 2. Immediately open Dashboard without any waiting
		m.state = StateDashboard

		// 3. Dispatch non-blocking background fetch for full online catalog
		cmds = append(cmds, m.fetchFullSDKCatalogCmd())

	case FullSDKCatalogLoadedMsg:
		if msg.RefreshID != m.refreshID {
			return m, nil
		}
		// Background catalog arrived
		m.sdkPane.IsSyncing = false
		if msg.Err == nil && len(msg.Packages) > 0 {
			m.sdkPane.SetPackages(msg.Packages)
			m.presetPane.Packages = m.sdkPane.Packages
			m.statusBar.Notification = fmt.Sprintf("Catalog synced: %d SDK packages", len(msg.Packages))
		}

	case CommandDoneMsg:
		m.menu = quickMenu{}
		m.modal.IsRunning = false
		if msg.Err != nil {
			m.statusBar.Notification = fmt.Sprintf("Error (%s): %v", msg.Action, msg.Err)
			out := msg.Output
			if strings.TrimSpace(out) == "" {
				out = fmt.Sprintf("Command failed: %v", msg.Err)
			}
			m.modal.OpenOutputLog("Command Error: "+msg.Action, out, false, true)
		} else {
			m.statusBar.Notification = fmt.Sprintf("Success: %s", msg.Action)
			out := msg.Output
			if strings.TrimSpace(out) == "" {
				out = fmt.Sprintf("✓ %s completed successfully.", msg.Action)
			}
			m.modal.OpenOutputLog("Success: "+msg.Action, out, false, false)
		}
		m.refreshID++
		cmds = append(cmds, m.quickInitCmd())

	case spinner.TickMsg:
		if m.state == StateLoading {
			var cmd tea.Cmd
			m.loadingSpinner, cmd = m.loadingSpinner.Update(msg)
			cmds = append(cmds, cmd)
		}
		if m.modal.Type != components.ModalNone {
			var cmd tea.Cmd
			m.modal.Spinner, cmd = m.modal.Spinner.Update(msg)
			cmds = append(cmds, cmd)
		}

	case tea.MouseMsg:
		return m.handleMouse(msg)

	case cursor.BlinkMsg:
		if m.menu.mode == menuCommands {
			var cmd tea.Cmd
			m.menu.input, cmd = m.menu.input.Update(msg)
			return m, cmd
		}
		if m.sdkPane.IsFiltering {
			return m, m.sdkPane.UpdateFilter(msg)
		}

	case tea.KeyMsg:
		if msg.Type == tea.KeyCtrlC {
			m.quitting = true
			return m, tea.Quit
		}

		// 1. If Modal is open, forward key events to Modal handler
		if m.modal.Type != components.ModalNone {
			return m.handleModalKeys(msg)
		}
		if m.menu.mode != menuClosed {
			return m.updateMenu(msg)
		}
		if msg.Type == tea.KeyCtrlP {
			cmd := m.openMenu(menuCommands)
			return m, cmd
		}

		// 2. If SDK Search/Filter bar is focused, handle filter input
		if m.sdkPane.IsFiltering {
			switch msg.String() {
			case "enter":
				m.sdkPane.StopFilter(false)
				return m, nil
			case "esc":
				m.sdkPane.StopFilter(true)
				return m, nil
			case "tab", "shift+tab":
				m.sdkPane.StopFilter(false)
				return m.Update(msg)
			case "up":
				m.sdkPane.Move(-1)
				return m, nil
			case "down":
				m.sdkPane.Move(1)
				return m, nil
			default:
				cmd := m.sdkPane.UpdateFilter(msg)
				return m, cmd
			}
		}

		// 3. Global Navigation & Hotkeys
		switch msg.String() {
		case "commands":
			cmd := m.openMenu(menuCommands)
			return m, cmd
		case "t":
			cmd := m.openMenu(menuThemes)
			return m, cmd

		case "q":
			m.quitting = true
			return m, tea.Quit

		case "tab":
			m.activePane = (m.activePane + 1) % 4
			m.updateActivePaneFocus()
			return m, nil

		case "shift+tab":
			m.activePane = (m.activePane - 1 + 4) % 4
			m.updateActivePaneFocus()
			return m, nil

		// Keep the numeric shortcuts when switching between tabs.
		case "1":
			m.activePane = PaneInfo
			m.updateActivePaneFocus()
			return m, nil

		case "2":
			m.activePane = PaneSDK
			m.sdkPane.SetGroup("", nil)
			m.updateActivePaneFocus()
			return m, nil

		case "3":
			m.activePane = PaneDevice
			m.updateActivePaneFocus()
			return m, nil

		case "4":
			m.activePane = PanePreset
			m.updateActivePaneFocus()
			return m, nil

		case "r":
			m.statusBar.Notification = "Refreshing data from Android CLI..."
			m.refreshID++
			return m, m.quickInitCmd()

		case "?", "h":
			m.modal.OpenHelp()
			return m, nil

		// List Navigation
		case "up":
			m.moveSelection(m.activePane, -1)
			return m, nil

		case "down":
			m.moveSelection(m.activePane, 1)
			return m, nil

		case "pgup":
			if m.activePane == PaneSDK {
				m.sdkPane.Move(-m.sdkPane.PageSize())
			}
			return m, nil

		case "pgdown":
			if m.activePane == PaneSDK {
				m.sdkPane.Move(m.sdkPane.PageSize())
			}
			return m, nil

		// Action: Start Emulator / Launch AVD
		case "s":
			if m.activePane == PaneDevice {
				if avd := m.emulatorPane.SelectedAVD(); avd != nil {
					m.statusBar.Notification = fmt.Sprintf("Launching emulator for %s...", avd.Name)
					return m, m.startEmulatorCmd(avd.Name, false, false)
				}
			}

		// Action: Stop Emulator
		case "k":
			if m.activePane == PaneDevice {
				if avd := m.emulatorPane.SelectedAVD(); avd != nil && avd.IsRunning {
					target := avd.SerialPort
					if target == "" {
						target = avd.Name
					}
					m.statusBar.Notification = fmt.Sprintf("Stopping emulator %s...", target)
					return m, m.stopEmulatorCmd(target)
				}
			}

		// Action: Wipe Data & Start
		case "w":
			if m.activePane == PaneDevice {
				if avd := m.emulatorPane.SelectedAVD(); avd != nil {
					m.pendingTarget = avd.Name
					m.modal.OpenConfirm("Wipe Device Data", fmt.Sprintf("Wipe all user data and cold boot '%s'?", avd.Name), nil)
					m.modal.ConfirmButtonIndex = 1
					return m, nil
				}
			}

		// Action: Cold Boot or Create AVD
		case "c":
			if m.activePane == PaneDevice {
				m.modal.OpenCreateAVD(m.sdkPane.Packages)
				return m, nil
			}

		// Action: Open Interactive SDK Installer (android.exe) or Install Recommended Preset
		case "i", "enter":
			if m.activePane == PaneSDK {
				if pkg := m.sdkPane.SelectedPackage(); pkg == nil {
					m.modal.OpenInstallSDK(nil, m.sdkPane.Packages)
				} else if pkg.Installed {
					m.statusBar.Notification = "Package already installed. Choose Update or Browse."
				} else {
					m.pendingTarget = pkg.Path
					m.modal.OpenConfirm("Install SDK Component", fmt.Sprintf("Install '%s'?", pkg.Path), nil)
				}
				return m, nil
			}
			if m.activePane == PanePreset {
				if preset := m.presetPane.SelectedPreset(); preset != nil {
					var missing []string
					for _, req := range preset.Packages {
						if !m.client.IsPackageInstalled(req) {
							missing = append(missing, req)
						}
					}
					title := fmt.Sprintf("Install %s Preset", preset.Title)
					var msgText string
					if len(missing) == 0 {
						msgText = fmt.Sprintf("All %d required packages for '%s' are already installed.\nConfigure or verify AVD '%s'?", len(preset.Packages), preset.Title, preset.AVDName)
					} else {
						msgText = fmt.Sprintf("This will install %d packages (%s) and configure AVD '%s'.\nProceed with installation?", len(missing), strings.Join(missing, ", "), preset.AVDName)
					}
					m.modal.OpenConfirm(title, msgText, func() {
					})
					return m, nil
				}
			}

		case "b":
			if m.activePane == PaneSDK {
				m.modal.OpenInstallSDK(m.sdkPane.SelectedPackage(), m.sdkPane.Packages)
				return m, nil
			}

		case "p":
			switch m.activePane {
			case PanePreset:
				if preset := m.presetPane.SelectedPreset(); preset != nil {
					m.openPackageGroup(preset.Title, preset.Packages)
				}
			case PaneDevice:
				if avd := m.emulatorPane.SelectedAVD(); avd != nil {
					if avd.SystemImage == "" {
						m.statusBar.Notification = "No system image was recorded for this device."
					} else {
						m.openPackageGroup(avd.Name, []string{avd.SystemImage})
					}
				}
			}
			return m, nil

		case "v":
			switch m.activePane {
			case PaneSDK:
				pkg := m.sdkPane.SelectedPackage()
				if pkg == nil || !pkg.Installed || !strings.HasPrefix(pkg.Path, "system-images;") {
					m.statusBar.Notification = "Select an installed system image to create a device."
				} else {
					m.modal.OpenCreateAVD(m.sdkPane.Packages)
					for i, image := range m.modal.ImageOptions {
						if image.Value == pkg.Path {
							m.modal.ImageIndex = i
							break
						}
					}
				}
			case PanePreset:
				if preset := m.presetPane.SelectedPreset(); preset != nil {
					m.statusBar.Notification = "This preset's device has not been created."
					for i, avd := range m.emulatorPane.AVDs {
						if strings.EqualFold(avd.Name, preset.AVDName) {
							m.emulatorPane.Cursor = i
							m.activePane = PaneDevice
							m.updateActivePaneFocus()
							m.statusBar.Notification = "Selected " + avd.Name
							break
						}
					}
				}
			}
			return m, nil

		// Action: Add Custom Development Preset
		case "+", "n":
			if m.activePane == PanePreset {
				m.modal.OpenCreatePreset()
				return m, nil
			}

		// Action: Export Development Presets
		case "e":
			if m.activePane == PanePreset {
				m.modal.OpenExportPreset()
				return m, nil
			}

		// Action: Import Development Presets
		case "m", "o":
			if m.activePane == PanePreset {
				m.modal.OpenImportPreset()
				return m, nil
			}

		// Action: Update SDK
		case "u":
			if m.activePane == PaneSDK {
				if pkg := m.sdkPane.SelectedPackage(); pkg != nil && pkg.Installed {
					m.modal.OpenOutputLog("Updating "+pkg.Path, "Updating SDK component...", true, false)
					return m, tea.Batch(m.modal.Spinner.Tick, m.updateSDKCmd(pkg.Path))
				}
			}

		// Action: Delete / Remove
		case "d":
			switch m.activePane {
			case PanePreset:
				if preset := m.presetPane.SelectedPreset(); preset != nil {
					if preset.IsCustom {
						pName := preset.Title
						m.modal.OpenConfirm("Delete Custom Preset", fmt.Sprintf("Are you sure you want to delete custom preset '%s'?", pName), func() {
						})
						return m, nil
					} else {
						m.statusBar.Notification = "Built-in recommended presets cannot be deleted."
						return m, nil
					}
				}
			case PaneDevice:
				if avd := m.emulatorPane.SelectedAVD(); avd != nil {
					avdName := avd.Name
					m.pendingTarget = avdName
					m.modal.OpenConfirm("Delete AVD (avdmanager)", fmt.Sprintf("Are you sure you want to delete virtual device '%s'?", avdName), func() {
					})
					m.modal.ConfirmButtonIndex = 1
					return m, nil
				}
			case PaneSDK:
				if pkg := m.sdkPane.SelectedPackage(); pkg != nil && pkg.Installed {
					pkgPath := pkg.Path
					m.pendingTarget = pkgPath
					m.modal.OpenConfirm("Remove SDK Component", fmt.Sprintf("Remove '%s' from SDK installation?", pkgPath), func() {
					})
					m.modal.ConfirmButtonIndex = 1
					return m, nil
				}
			}

		// Action: Filter / Search SDK Packages
		case "/", "f":
			if m.activePane == PaneSDK {
				return m, m.sdkPane.StartFilter()
			}

		case "a", "scope-all", "scope-installed", "scope-available":
			if m.activePane == PaneSDK {
				scope := (m.sdkPane.Scope + 1) % 3
				switch msg.String() {
				case "scope-all":
					scope = components.AllPackages
				case "scope-installed":
					scope = components.InstalledPackages
				case "scope-available":
					scope = components.AvailablePackages
				}
				m.sdkPane.SetScope(scope)
				return m, nil
			}

		// Action: Clear Search Filter
		case "esc", "back":
			if m.activePane == PaneSDK {
				if msg.String() == "esc" && m.sdkPane.Filter != "" {
					m.sdkPane.StopFilter(true)
				} else if m.sdkPane.GroupTitle != "" {
					m.sdkPane.SetGroup("", nil)
					m.activePane = m.linkedFrom
					m.updateActivePaneFocus()
				}
				return m, nil
			}
		}
	}

	return m, tea.Batch(cmds...)
}

func (m Model) handleModalKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.modal.Type {

	case components.ModalInstallSDK:
		switch msg.String() {
		case "esc":
			m.modal.Close()
			return m, nil

		case "tab":
			if m.modal.FocusIndex == 0 {
				m.modal.FocusIndex = 1
				m.modal.CustomInput.Focus()
			} else {
				m.modal.FocusIndex = 0
				m.modal.CustomInput.Blur()
			}
			return m, nil

		case "left":
			if m.modal.FocusIndex == 0 {
				m.modal.SDKCategoryIndex = (m.modal.SDKCategoryIndex - 1 + 4) % 4
				m.modal.SDKOptionIndex = 0
			}
			return m, nil

		case "right":
			if m.modal.FocusIndex == 0 {
				m.modal.SDKCategoryIndex = (m.modal.SDKCategoryIndex + 1) % 4
				m.modal.SDKOptionIndex = 0
			}
			return m, nil

		case "up":
			if m.modal.FocusIndex == 0 {
				if m.modal.SDKCategoryIndex < len(m.modal.SDKOptions) {
					total := len(m.modal.SDKOptions[m.modal.SDKCategoryIndex])
					if total > 0 {
						m.modal.SDKOptionIndex = (m.modal.SDKOptionIndex - 1 + total) % total
					}
				}
			}
			return m, nil

		case "down":
			if m.modal.FocusIndex == 0 {
				if m.modal.SDKCategoryIndex < len(m.modal.SDKOptions) {
					total := len(m.modal.SDKOptions[m.modal.SDKCategoryIndex])
					if total > 0 {
						m.modal.SDKOptionIndex = (m.modal.SDKOptionIndex + 1) % total
					}
				}
			}
			return m, nil

		case "enter":
			pkg := m.modal.SelectedSDKPackage()
			if pkg != "" {
				m.modal.OpenOutputLog("Installing "+pkg, "Starting package installation...\nRunning android sdk install "+pkg, true, false)
				return m, tea.Batch(
					m.modal.Spinner.Tick,
					m.installSDKCmd(pkg),
				)
			}

		default:
			if m.modal.FocusIndex == 1 {
				var cmd tea.Cmd
				m.modal.CustomInput, cmd = m.modal.CustomInput.Update(msg)
				return m, cmd
			}
		}

	case components.ModalCreateAVD:
		switch msg.String() {
		case "esc":
			m.modal.Close()
			return m, nil

		case "tab", "shift+tab":
			if msg.String() == "tab" {
				m.modal.FocusIndex = (m.modal.FocusIndex + 1) % 3
			} else {
				m.modal.FocusIndex = (m.modal.FocusIndex - 1 + 3) % 3
			}
			if m.modal.FocusIndex == 0 {
				m.modal.AVDNameInput.Focus()
			} else {
				m.modal.AVDNameInput.Blur()
			}
			return m, nil

		case "up":
			switch m.modal.FocusIndex {
			case 1:
				total := len(m.modal.DeviceOptions)
				if total > 0 {
					m.modal.DeviceIndex = (m.modal.DeviceIndex - 1 + total) % total
				}
			case 2:
				total := len(m.modal.ImageOptions)
				if total > 0 {
					m.modal.ImageIndex = (m.modal.ImageIndex - 1 + total) % total
				}
			}
			return m, nil

		case "down":
			switch m.modal.FocusIndex {
			case 1:
				total := len(m.modal.DeviceOptions)
				if total > 0 {
					m.modal.DeviceIndex = (m.modal.DeviceIndex + 1) % total
				}
			case 2:
				total := len(m.modal.ImageOptions)
				if total > 0 {
					m.modal.ImageIndex = (m.modal.ImageIndex + 1) % total
				}
			}
			return m, nil

		case "enter":
			name, img, profile := m.modal.SelectedAVDParams()
			if name != "" {
				m.modal.OpenOutputLog("Creating AVD "+name+" (avdmanager)", fmt.Sprintf("Creating virtual device with avdmanager...\nName: %s\nProfile: %s\nImage: %s", name, profile, img), true, false)
				return m, tea.Batch(
					m.modal.Spinner.Tick,
					m.createAVDCmd(name, img, profile),
				)
			}

		default:
			if m.modal.FocusIndex == 0 {
				var cmd tea.Cmd
				m.modal.AVDNameInput, cmd = m.modal.AVDNameInput.Update(msg)
				return m, cmd
			}
		}

	case config.ModalCreatePreset:
		switch msg.String() {
		case "esc":
			m.modal.Close()
			return m, nil

		case "tab", "down":
			m.modal.FocusIndex = (m.modal.FocusIndex + 1) % 6
			return m, m.modal.FocusPresetField()

		case "shift+tab", "up":
			m.modal.FocusIndex = (m.modal.FocusIndex - 1 + 6) % 6
			return m, m.modal.FocusPresetField()

		case "enter":
			presetData := m.modal.SelectedPresetData()
			all, err := config.SaveNewPreset(presetData)
			if err != nil {
				m.statusBar.Notification = fmt.Sprintf("Error saving preset: %v", err)
			} else {
				m.presetPane.Presets = all
				m.statusBar.Notification = fmt.Sprintf("✓ Custom preset '%s' saved successfully.", presetData.Title)
			}
			m.modal.Close()
			return m, nil

		default:
			var cmd tea.Cmd
			switch m.modal.FocusIndex {
			case 0:
				m.modal.PresetTitleInput, cmd = m.modal.PresetTitleInput.Update(msg)
			case 1:
				m.modal.PresetTagInput, cmd = m.modal.PresetTagInput.Update(msg)
			case 2:
				m.modal.PresetDescInput, cmd = m.modal.PresetDescInput.Update(msg)
			case 3:
				m.modal.PresetPkgsInput, cmd = m.modal.PresetPkgsInput.Update(msg)
			case 4:
				m.modal.PresetAVDInput, cmd = m.modal.PresetAVDInput.Update(msg)
			case 5:
				m.modal.PresetImgInput, cmd = m.modal.PresetImgInput.Update(msg)
			}
			return m, cmd
		}

	case config.ModalExportPreset:
		switch msg.String() {
		case "esc":
			m.modal.Close()
			return m, nil

		case "enter":
			targetPath := strings.TrimSpace(m.modal.ExportPathInput.Value())
			absPath, count, err := config.ExportPresets(targetPath, true)
			if err != nil {
				m.modal.OpenOutputLog("Export Failed", fmt.Sprintf("⚠️ Failed to export presets to '%s':\n%v", targetPath, err), false, true)
			} else {
				m.modal.OpenOutputLog("Presets Exported", fmt.Sprintf("✓ Successfully exported %d development presets to:\n%s", count, absPath), false, false)
				m.statusBar.Notification = fmt.Sprintf("✓ Exported %d presets to %s", count, absPath)
			}
			return m, nil

		default:
			var cmd tea.Cmd
			m.modal.ExportPathInput, cmd = m.modal.ExportPathInput.Update(msg)
			return m, cmd
		}

	case config.ModalImportPreset:
		switch msg.String() {
		case "esc":
			m.modal.Close()
			return m, nil

		case "enter":
			sourcePath := strings.TrimSpace(m.modal.ImportPathInput.Value())
			absPath, count, all, err := config.ImportPresets(sourcePath)
			if err != nil {
				m.modal.OpenOutputLog("Import Failed", fmt.Sprintf("⚠️ Failed to import presets from '%s':\n%v", sourcePath, err), false, true)
			} else {
				m.presetPane.Presets = all
				storagePath := config.GetCustomPresetsFilePath()
				m.modal.OpenOutputLog("Presets Imported", fmt.Sprintf("✓ Successfully imported and merged %d presets from:\n%s\n\n📁 Saved to local presets library:\n%s", count, absPath, storagePath), false, false)
				m.statusBar.Notification = fmt.Sprintf("✓ Imported %d presets from %s", count, absPath)
			}
			return m, nil

		default:
			var cmd tea.Cmd
			m.modal.ImportPathInput, cmd = m.modal.ImportPathInput.Update(msg)
			return m, cmd
		}

	case components.ModalConfirm:
		switch msg.String() {
		case "left", "right", "tab":
			m.modal.ConfirmButtonIndex = (m.modal.ConfirmButtonIndex + 1) % 2
			return m, nil

		case "y", "Y":
			return m.executeConfirmAction()

		case "enter":
			if m.modal.ConfirmButtonIndex == 0 {
				return m.executeConfirmAction()
			}
			m.modal.Close()
			return m, nil

		case "n", "N", "esc":
			m.modal.Close()
			return m, nil
		}

	case components.ModalOutputLog, components.ModalHelp:
		switch msg.String() {
		case "up", "pgup":
			m.modal.ScrollBy(-3)
			return m, nil
		case "down", "pgdown":
			m.modal.ScrollBy(3)
			return m, nil
		case "esc", "enter", "q":
			m.modal.Close()
			return m, nil
		}
	}

	return m, nil
}

func (m *Model) openPackageGroup(title string, paths []string) {
	m.linkedFrom = m.activePane
	m.activePane = PaneSDK
	m.sdkPane.StopFilter(true)
	m.sdkPane.SetScope(components.AllPackages)
	m.sdkPane.SetGroup(title, paths)
	m.updateActivePaneFocus()
}

func (m Model) executeConfirmAction() (tea.Model, tea.Cmd) {
	switch m.activePane {
	case PanePreset:
		if preset := m.presetPane.SelectedPreset(); preset != nil {
			if preset.IsCustom && m.modal.Title == "Delete Custom Preset" {
				all, err := config.DeleteCustomPreset(preset.ID)
				if err != nil {
					m.statusBar.Notification = fmt.Sprintf("Error deleting preset: %v", err)
				} else {
					m.presetPane.Presets = all
					if m.presetPane.Cursor >= len(m.presetPane.Presets) && len(m.presetPane.Presets) > 0 {
						m.presetPane.Cursor = len(m.presetPane.Presets) - 1
					}
					m.statusBar.Notification = fmt.Sprintf("✓ Custom preset '%s' deleted.", preset.Title)
				}
				m.modal.Close()
				return m, nil
			}
			m.modal.OpenOutputLog("Installing Preset: "+preset.Title, "Initializing package downloads and AVD setup...", true, false)
			return m, tea.Batch(
				m.modal.Spinner.Tick,
				m.installPresetCmd(*preset),
			)
		}
	case PaneDevice:
		name := m.pendingTarget
		if m.modal.Title == "Wipe Device Data" {
			m.modal.OpenOutputLog("Wiping "+name, "Resetting emulator user data...", true, false)
			return m, tea.Batch(m.modal.Spinner.Tick, m.startEmulatorCmd(name, true, true))
		}
		m.modal.OpenOutputLog("Deleting AVD "+name, "Deleting device with avdmanager...", true, false)
		return m, tea.Batch(m.modal.Spinner.Tick, m.deleteAVDCmd(name))
	case PaneSDK:
		pkgPath := m.pendingTarget
		if m.modal.Title == "Install SDK Component" {
			m.modal.OpenOutputLog("Installing "+pkgPath, "Starting package installation...", true, false)
			return m, tea.Batch(m.modal.Spinner.Tick, m.installSDKCmd(pkgPath))
		}
		m.modal.OpenOutputLog("Removing SDK "+pkgPath, "Removing component with android...", true, false)
		return m, tea.Batch(m.modal.Spinner.Tick, m.removeSDKCmd(pkgPath))
	}
	m.modal.Close()
	return m, nil
}

func (m *Model) updateActivePaneFocus() {
	m.infoPane.IsActive = (m.activePane == PaneInfo)
	m.sdkPane.IsActive = (m.activePane == PaneSDK)
	m.emulatorPane.IsActive = (m.activePane == PaneDevice)
	m.presetPane.IsActive = (m.activePane == PanePreset)

	switch m.activePane {
	case PaneInfo:
		m.statusBar.ActivePaneTitle = "Environment"
	case PaneSDK:
		m.statusBar.ActivePaneTitle = "SDK Packages"
	case PaneDevice:
		m.statusBar.ActivePaneTitle = "Virtual Devices"
	case PanePreset:
		m.statusBar.ActivePaneTitle = "Development Presets"
	}
	m.updatePaneDimensions()
}

func (m *Model) updatePaneDimensions() {
	for _, pane := range m.dashboardLayout().panes {
		switch pane.id {
		case PaneInfo:
			m.infoPane.Width, m.infoPane.Height = pane.width, pane.height
		case PaneSDK:
			m.sdkPane.Resize(pane.width, pane.height)
		case PaneDevice:
			m.emulatorPane.Width, m.emulatorPane.Height = pane.width, pane.height
		case PanePreset:
			m.presetPane.Width, m.presetPane.Height = pane.width, pane.height
		}
	}
	m.modal.Width, m.modal.Height = m.width, m.height-1
}

func (m Model) installPresetCmd(preset config.PresetProfile) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), config.TimeoutSDKInstall*2)
		defer cancel()

		var logs []string
		logs = append(logs, fmt.Sprintf("📦 Starting Setup for Preset: %s (%s)", preset.Title, preset.Tag))

		// 1. Install missing packages
		for _, pkg := range preset.Packages {
			if !m.client.IsPackageInstalled(pkg) {
				logs = append(logs, fmt.Sprintf("⏳ Installing package '%s'...", pkg))
				out, err := m.client.InstallSDK(ctx, pkg)
				if err != nil {
					logs = append(logs, fmt.Sprintf("⚠️ Failed to install %s: %v", pkg, err))
				} else {
					logs = append(logs, fmt.Sprintf("✓ Successfully installed %s", pkg))
				}
				if strings.TrimSpace(out) != "" {
					logs = append(logs, out)
				}
			} else {
				logs = append(logs, fmt.Sprintf("✓ Package '%s' is already installed.", pkg))
			}
		}

		// 2. Configure recommended AVD if defined
		if preset.AVDName != "" && preset.SystemImage != "" {
			logs = append(logs, fmt.Sprintf("🤖 Creating recommended AVD '%s' (%s)...", preset.AVDName, preset.DeviceProfile))
			out, err := m.client.CreateAVD(ctx, preset.AVDName, preset.SystemImage, preset.DeviceProfile)
			if err != nil {
				logs = append(logs, fmt.Sprintf("ℹ AVD note: %v", err))
			} else {
				logs = append(logs, fmt.Sprintf("✓ Virtual device '%s' configured successfully.", preset.AVDName))
			}
			if strings.TrimSpace(out) != "" {
				logs = append(logs, out)
			}
		}

		logs = append(logs, fmt.Sprintf("🎉 Preset '%s' setup finished.", preset.Title))
		return CommandDoneMsg{
			Action: "Install Preset " + preset.Title,
			Output: strings.Join(logs, "\n"),
			Err:    nil,
		}
	}
}

// Commands
func (m Model) quickInitCmd() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), config.TimeoutQuickInit)
		defer cancel()

		res := m.client.QuickInit(ctx)

		return QuickInitDoneMsg{
			RefreshID: m.refreshID,
			Emulators: res.Emulators,
			AVDs:      res.AVDs,
			SDKs:      res.SDKs,
			Info:      res.Info,
			Err:       res.Err,
		}
	}
}

func (m Model) fetchFullSDKCatalogCmd() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), config.TimeoutRefresh)
		defer cancel()

		pkgs, err := m.client.ListSDKs(ctx)
		return FullSDKCatalogLoadedMsg{
			RefreshID: m.refreshID,
			Packages:  pkgs,
			Err:       err,
		}
	}
}

func (m Model) startEmulatorCmd(avdName string, wipeData, coldBoot bool) tea.Cmd {
	return func() tea.Msg {
		err := m.client.StartEmulator(avdName, wipeData, coldBoot)
		return CommandDoneMsg{
			Action: "Start Emulator (" + avdName + ")",
			Output: "Launched emulator in background process.",
			Err:    err,
		}
	}
}

func (m Model) stopEmulatorCmd(serialOrName string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), config.TimeoutStopEmulator)
		defer cancel()

		err := m.client.StopEmulator(ctx, serialOrName)
		return CommandDoneMsg{
			Action: "Stop Emulator (" + serialOrName + ")",
			Output: "Emulator termination signal sent.",
			Err:    err,
		}
	}
}

func (m Model) installSDKCmd(pkg string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), config.TimeoutSDKInstall)
		defer cancel()

		out, err := m.client.InstallSDK(ctx, pkg)
		return CommandDoneMsg{
			Action: "Install SDK " + pkg,
			Output: out,
			Err:    err,
		}
	}
}

func (m Model) updateSDKCmd(pkg string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), config.TimeoutSDKUpdate)
		defer cancel()

		out, err := m.client.UpdateSDK(ctx, pkg)
		return CommandDoneMsg{
			Action: "Update SDK " + pkg,
			Output: out,
			Err:    err,
		}
	}
}

func (m Model) removeSDKCmd(pkg string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), config.TimeoutSDKRemove)
		defer cancel()

		out, err := m.client.RemoveSDK(ctx, pkg)
		return CommandDoneMsg{
			Action: "Remove SDK " + pkg,
			Output: out,
			Err:    err,
		}
	}
}

func (m Model) createAVDCmd(name, img, profile string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), config.TimeoutAVDCreate)
		defer cancel()

		out, err := m.client.CreateAVD(ctx, name, img, profile)
		return CommandDoneMsg{
			Action: "Create AVD " + name,
			Output: out,
			Err:    err,
		}
	}
}

func (m Model) deleteAVDCmd(name string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), config.TimeoutAVDDelete)
		defer cancel()

		out, err := m.client.DeleteAVD(ctx, name)
		return CommandDoneMsg{
			Action: "Delete AVD " + name,
			Output: out,
			Err:    err,
		}
	}
}
