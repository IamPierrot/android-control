package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/iampierrot/androidctl/internal/android"
	"github.com/iampierrot/androidctl/internal/ui/components"
)

// RefreshDataMsg holds loaded dashboard state
type RefreshDataMsg struct {
	Emulators []android.EmulatorInstance
	AVDs      []android.AVDInfo
	SDKs      []android.SDKPackage
	Info      android.SystemInfo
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
		m.refreshCmd(),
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

	case RefreshDataMsg:
		if msg.Err == nil {
			m.emulatorPane.Emulators = msg.Emulators
			m.emulatorPane.AVDs = msg.AVDs
			m.avdPane.AVDs = msg.AVDs
			m.sdkPane.SetPackages(msg.SDKs)
			m.infoPane.Info = msg.Info
			m.statusBar.Notification = fmt.Sprintf("Synced at %s", time.Now().Format("15:04:05"))
		} else {
			m.statusBar.Notification = fmt.Sprintf("Sync error: %v", msg.Err)
		}

	case CommandDoneMsg:
		m.modal.IsRunning = false
		if msg.Err != nil {
			m.statusBar.Notification = fmt.Sprintf("Error (%s): %v", msg.Action, msg.Err)
			m.modal.OpenOutputLog("Command Error: "+msg.Action, msg.Output+"\nError: "+msg.Err.Error(), false)
		} else {
			m.statusBar.Notification = fmt.Sprintf("Success: %s", msg.Action)
			if msg.Output != "" {
				m.modal.OpenOutputLog("Result: "+msg.Action, msg.Output, false)
			} else {
				m.modal.Close()
			}
		}
		cmds = append(cmds, m.refreshCmd())

	case spinner.TickMsg:
		if m.modal.Type != components.ModalNone {
			var cmd tea.Cmd
			m.modal.Spinner, cmd = m.modal.Spinner.Update(msg)
			cmds = append(cmds, cmd)
		}

	case tea.KeyMsg:
		// 1. If Modal is open, forward key events to Modal
		if m.modal.Type != components.ModalNone {
			return m.handleModalKeys(msg)
		}

		// 2. Global Navigation & Hotkeys
		switch msg.String() {
		case "q", "ctrl+c":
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

		case "1":
			m.activePane = PaneEmulator
			m.updateActivePaneFocus()
			return m, nil

		case "2":
			m.activePane = PaneSDK
			m.updateActivePaneFocus()
			return m, nil

		case "3":
			m.activePane = PaneAVD
			m.updateActivePaneFocus()
			return m, nil

		case "4":
			m.activePane = PaneInfo
			m.updateActivePaneFocus()
			return m, nil

		case "r":
			m.statusBar.Notification = "Refreshing data from Android CLI..."
			return m, m.refreshCmd()

		case "?", "h":
			m.modal.OpenHelp()
			return m, nil

		// List Navigation
		case "up":
			switch m.activePane {
			case PaneEmulator:
				m.emulatorPane.Prev()
			case PaneSDK:
				m.sdkPane.Prev()
			case PaneAVD:
				m.avdPane.Prev()
			}
			return m, nil

		case "down":
			switch m.activePane {
			case PaneEmulator:
				m.emulatorPane.Next()
			case PaneSDK:
				m.sdkPane.Next()
			case PaneAVD:
				m.avdPane.Next()
			}
			return m, nil

		// Action: Start Emulator / Launch AVD
		case "s":
			switch m.activePane {
			case PaneEmulator:
				if avd := m.emulatorPane.SelectedAVD(); avd != nil {
					m.statusBar.Notification = fmt.Sprintf("Launching emulator for %s...", avd.Name)
					return m, m.startEmulatorCmd(avd.Name, false, false)
				}
			case PaneAVD:
				if avd := m.avdPane.SelectedAVD(); avd != nil {
					m.statusBar.Notification = fmt.Sprintf("Launching emulator for %s...", avd.Name)
					return m, m.startEmulatorCmd(avd.Name, false, false)
				}
			}

		// Action: Stop Emulator
		case "k":
			if m.activePane == PaneEmulator {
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
			if m.activePane == PaneEmulator {
				if avd := m.emulatorPane.SelectedAVD(); avd != nil {
					m.statusBar.Notification = fmt.Sprintf("Cold booting %s with wiped data...", avd.Name)
					return m, m.startEmulatorCmd(avd.Name, true, true)
				}
			}

		// Action: Cold Boot
		case "c":
			if m.activePane == PaneEmulator {
				if avd := m.emulatorPane.SelectedAVD(); avd != nil {
					m.statusBar.Notification = fmt.Sprintf("Cold booting %s...", avd.Name)
					return m, m.startEmulatorCmd(avd.Name, false, true)
				}
			} else if m.activePane == PaneAVD {
				m.modal.OpenCreateAVD()
				return m, nil
			}

		// Action: Install SDK Component (using android.exe)
		case "i":
			initVal := "platforms;android-35"
			if m.activePane == PaneSDK {
				if pkg := m.sdkPane.SelectedPackage(); pkg != nil {
					initVal = pkg.Path
				}
			}
			m.modal.OpenInstallSDK(initVal)
			return m, nil

		// Action: Update SDK
		case "u":
			if m.activePane == PaneSDK {
				if pkg := m.sdkPane.SelectedPackage(); pkg != nil {
					m.statusBar.Notification = fmt.Sprintf("Updating %s via android.exe...", pkg.Path)
					return m, m.updateSDKCmd(pkg.Path)
				}
			}

		// Action: Delete / Remove
		case "d":
			if m.activePane == PaneAVD {
				if avd := m.avdPane.SelectedAVD(); avd != nil {
					avdName := avd.Name
					m.modal.OpenConfirm("Delete AVD", fmt.Sprintf("Are you sure you want to delete virtual device '%s'?", avdName), func() {
						// confirm action executed in modal
					})
					return m, nil
				}
			} else if m.activePane == PaneSDK {
				if pkg := m.sdkPane.SelectedPackage(); pkg != nil && pkg.Installed {
					pkgPath := pkg.Path
					m.modal.OpenConfirm("Remove SDK Component", fmt.Sprintf("Remove '%s' from SDK installation?", pkgPath), func() {
						// handled
					})
					return m, nil
				}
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
		case "enter":
			pkg := strings.TrimSpace(m.modal.Input1.Value())
			if pkg != "" {
				m.modal.OpenOutputLog("Installing "+pkg+" (android.exe)", "Starting package installation...\nRunning android.exe sdk install "+pkg, true)
				return m, tea.Batch(
					m.modal.Spinner.Tick,
					m.installSDKCmd(pkg),
				)
			}
		default:
			var cmd tea.Cmd
			m.modal.Input1, cmd = m.modal.Input1.Update(msg)
			return m, cmd
		}

	case components.ModalCreateAVD:
		switch msg.String() {
		case "esc":
			m.modal.Close()
			return m, nil
		case "tab", "down":
			m.modal.FocusIndex = (m.modal.FocusIndex + 1) % 3
			m.updateModalFocus()
			return m, nil
		case "shift+tab", "up":
			m.modal.FocusIndex = (m.modal.FocusIndex - 1 + 3) % 3
			m.updateModalFocus()
			return m, nil
		case "enter":
			name := strings.TrimSpace(m.modal.Input1.Value())
			img := strings.TrimSpace(m.modal.Input2.Value())
			profile := strings.TrimSpace(m.modal.Input3.Value())
			if name != "" {
				m.modal.OpenOutputLog("Creating AVD "+name, "Configuring virtual device...\nProfile: "+profile+"\nImage: "+img, true)
				return m, tea.Batch(
					m.modal.Spinner.Tick,
					m.createAVDCmd(name, img, profile),
				)
			}
		default:
			var cmd tea.Cmd
			switch m.modal.FocusIndex {
			case 0:
				m.modal.Input1, cmd = m.modal.Input1.Update(msg)
			case 1:
				m.modal.Input2, cmd = m.modal.Input2.Update(msg)
			case 2:
				m.modal.Input3, cmd = m.modal.Input3.Update(msg)
			}
			return m, cmd
		}

	case components.ModalConfirm:
		switch msg.String() {
		case "y", "Y", "enter":
			if m.activePane == PaneAVD {
				if avd := m.avdPane.SelectedAVD(); avd != nil {
					name := avd.Name
					m.modal.OpenOutputLog("Deleting AVD "+name, "Deleting device...", true)
					return m, tea.Batch(
						m.modal.Spinner.Tick,
						m.deleteAVDCmd(name),
					)
				}
			} else if m.activePane == PaneSDK {
				if pkg := m.sdkPane.SelectedPackage(); pkg != nil {
					pkgPath := pkg.Path
					m.modal.OpenOutputLog("Removing SDK "+pkgPath, "Removing component...", true)
					return m, tea.Batch(
						m.modal.Spinner.Tick,
						m.removeSDKCmd(pkgPath),
					)
				}
			}
		case "n", "N", "esc":
			m.modal.Close()
			return m, nil
		}

	case components.ModalOutputLog, components.ModalHelp:
		switch msg.String() {
		case "esc", "enter", "q":
			m.modal.Close()
			return m, nil
		}
	}

	return m, nil
}

func (m *Model) updateModalFocus() {
	m.modal.Input1.Blur()
	m.modal.Input2.Blur()
	m.modal.Input3.Blur()

	switch m.modal.FocusIndex {
	case 0:
		m.modal.Input1.Focus()
	case 1:
		m.modal.Input2.Focus()
	case 2:
		m.modal.Input3.Focus()
	}
}

func (m *Model) updateActivePaneFocus() {
	m.emulatorPane.IsActive = (m.activePane == PaneEmulator)
	m.sdkPane.IsActive = (m.activePane == PaneSDK)
	m.avdPane.IsActive = (m.activePane == PaneAVD)
	m.infoPane.IsActive = (m.activePane == PaneInfo)

	switch m.activePane {
	case PaneEmulator:
		m.statusBar.ActivePaneTitle = "Emulator Manager"
	case PaneSDK:
		m.statusBar.ActivePaneTitle = "SDK Manager"
	case PaneAVD:
		m.statusBar.ActivePaneTitle = "AVD Manager"
	case PaneInfo:
		m.statusBar.ActivePaneTitle = "Environment & Info"
	}
}

func (m *Model) updatePaneDimensions() {
	halfWidth := (m.width - 2) / 2
	if halfWidth < 30 {
		halfWidth = 30
	}
	halfHeight := (m.height - 6) / 2
	if halfHeight < 8 {
		halfHeight = 8
	}

	m.emulatorPane.Width = halfWidth
	m.emulatorPane.Height = halfHeight

	m.sdkPane.Width = halfWidth
	m.sdkPane.Height = halfHeight

	m.avdPane.Width = halfWidth
	m.avdPane.Height = halfHeight

	m.infoPane.Width = halfWidth
	m.infoPane.Height = halfHeight

	m.statusBar.Width = m.width
	m.modal.Width = m.width
	m.modal.Height = m.height
}

// Commands
func (m Model) refreshCmd() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		emus, err := m.client.ListRunningEmulators(ctx)
		if err != nil {
			emus = nil
		}

		avds, err := m.client.ListAVDs(ctx)
		if err != nil {
			avds = nil
		}

		sdks, err := m.client.ListSDKs(ctx)
		if err != nil {
			sdks = nil
		}

		info := m.client.GetSystemInfo(ctx)

		return RefreshDataMsg{
			Emulators: emus,
			AVDs:      avds,
			SDKs:      sdks,
			Info:      info,
			Err:       nil,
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
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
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
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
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
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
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
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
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
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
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
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		out, err := m.client.DeleteAVD(ctx, name)
		return CommandDoneMsg{
			Action: "Delete AVD " + name,
			Output: out,
			Err:    err,
		}
	}
}
