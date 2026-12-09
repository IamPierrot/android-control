package app

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/iampierrot/androidctl/internal/android"
	"github.com/iampierrot/androidctl/internal/config"
	"github.com/iampierrot/androidctl/internal/ui/components"
	"github.com/iampierrot/androidctl/internal/ui/styles"
)

const testImage = "system-images;android-35;google_apis;x86_64"

func testDashboard(t *testing.T, width, height int) Model {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	m := NewModel(home, config.DefaultAppearance())
	m.state = StateDashboard
	m.sdkPane.SetPackages([]android.SDKPackage{
		{Path: "platform-tools", Installed: true},
		{Path: "build-tools;35.0.0"},
		{Path: "build-tools;36.0.0"},
		{Path: testImage, Installed: true},
	})
	return sendMessage(m, tea.WindowSizeMsg{Width: width, Height: height})
}

func sendMessage(m Model, msg tea.Msg) Model {
	next, _ := m.Update(msg)
	return next.(Model)
}

func clickText(t *testing.T, m Model, text string) Model {
	t.Helper()
	for y, line := range strings.Split(m.View(), "\n") {
		if column := strings.Index(line, text); column >= 0 {
			return sendMessage(m, tea.MouseMsg{
				X: lipgloss.Width(line[:column]), Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress,
			})
		}
	}
	t.Fatalf("%q is not visible:\n%s", text, m.View())
	return m
}

func TestPackageMouseWorkflow(t *testing.T) {
	m := testDashboard(t, 80, 24)
	if m.activePane != PaneSDK {
		t.Fatal("Packages should be focused initially")
	}
	m = clickText(t, m, "[Available]")
	if m.sdkPane.Scope != components.AvailablePackages || len(m.sdkPane.Filtered) != 2 {
		t.Fatal("Available filter did not select the two uninstalled packages")
	}
	m = clickText(t, m, "/ Search:")
	if !m.sdkPane.IsFiltering {
		t.Fatal("click did not focus the search field")
	}
	m = sendMessage(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("build-tools")})
	pane := m.dashboardLayout().panes[PaneSDK]
	m = sendMessage(m, tea.MouseMsg{X: pane.x + 5, Y: pane.y + 5, Button: tea.MouseButtonWheelDown})
	if got := m.sdkPane.SelectedPackage(); got == nil || got.Path != "build-tools;36.0.0" {
		t.Fatalf("scroll selected %+v", got)
	}
	m = clickText(t, m, "build-tools;35.0.0")
	m = clickText(t, m, "[i Install]")
	if m.modal.Type != components.ModalConfirm || m.pendingTarget != "build-tools;35.0.0" {
		t.Fatal("install dialog did not target the clicked package")
	}
	m = sendMessage(m, FullSDKCatalogLoadedMsg{
		Packages: []android.SDKPackage{{Path: "build-tools;36.0.0"}},
	})
	m = clickText(t, m, "Yes, proceed")
	if m.modal.Type != components.ModalOutputLog || m.modal.Title != "Installing build-tools;35.0.0" {
		t.Fatalf("confirmation changed target: %s", m.modal.Title)
	}
}

func TestMouseLinksBetweenViews(t *testing.T) {
	m := testDashboard(t, 42, 18)
	m.presetPane.Presets = []config.PresetProfile{{
		Title: "Sample stack", Packages: []string{strings.ReplaceAll(testImage, ";", "/")}, AVDName: "Sample_AVD",
	}}
	m.emulatorPane.AVDs = []android.AVDInfo{{Name: "Sample_AVD", SystemImage: testImage}}
	m = clickText(t, m, "[4 Presets]")
	m = clickText(t, m, "[p Packages]")
	if m.activePane != PaneSDK || m.sdkPane.GroupTitle != "Sample stack" || len(m.sdkPane.Filtered) != 1 {
		t.Fatal("preset did not open its filtered package list")
	}
	m = clickText(t, m, "[Esc Back]")
	if m.activePane != PanePreset || m.sdkPane.GroupTitle != "" {
		t.Fatal("Back did not return to the preset")
	}
	m = clickText(t, m, "[v Device]")
	if m.activePane != PaneDevice {
		t.Fatal("preset did not open its virtual device")
	}
	m = clickText(t, m, "[p Image]")
	if m.activePane != PaneSDK || m.sdkPane.GroupTitle != "Sample_AVD" {
		t.Fatal("device did not open its system image")
	}
	m = clickText(t, m, "[v New device]")
	if _, image, _ := m.modal.SelectedAVDParams(); m.modal.Type != components.ModalCreateAVD || image != testImage {
		t.Fatalf("device form did not preselect the image: %q", image)
	}
	m = clickText(t, m, "[Esc Cancel]")
	if m.modal.Type != components.ModalNone || m.sdkPane.GroupTitle != "Sample_AVD" {
		t.Fatal("Cancel did not return to the linked package list")
	}
}

func TestMouseCanChooseInstallerOptions(t *testing.T) {
	m := testDashboard(t, 80, 24)
	m = clickText(t, m, "[b Browse]")
	m = clickText(t, m, "[Images]")
	m = clickText(t, m, "Android 14 Google APIs (x86_64)")
	if want := "system-images;android-34;google_apis;x86_64"; m.modal.SelectedSDKPackage() != want {
		t.Fatalf("installer selected %q, want %q", m.modal.SelectedSDKPackage(), want)
	}
	m = clickText(t, m, "Or enter custom SDK package")
	if m.modal.FocusIndex != 1 {
		t.Fatal("click did not focus custom package input")
	}
}

func TestGridShowsAllPanesAndRoutesMouse(t *testing.T) {
	m := testDashboard(t, 80, 24)
	m.emulatorPane.AVDs = []android.AVDInfo{
		{Name: "First_AVD"},
		{Name: "Second_AVD", SystemImage: testImage},
	}
	for _, heading := range []string{"1  Environment", "2  Packages", "3  Devices", "4  Presets"} {
		if !strings.Contains(m.View(), heading) {
			t.Fatalf("grid is missing %q", heading)
		}
	}
	device := m.dashboardLayout().panes[PaneDevice]
	m = sendMessage(m, tea.MouseMsg{X: device.x + 3, Y: device.y + 2, Button: tea.MouseButtonWheelDown})
	if m.activePane != PaneSDK || m.emulatorPane.Cursor != 1 || m.sdkPane.Cursor != 0 {
		t.Fatal("wheel did not scroll the hovered pane independently of focus")
	}
	m = clickText(t, m, "Second_AVD")
	if m.activePane != PaneDevice || m.emulatorPane.Cursor != 1 {
		t.Fatal("click did not focus the device row")
	}
	m = clickText(t, m, "[p Image]")
	if m.activePane != PaneSDK || m.sdkPane.GroupTitle != "Second_AVD" {
		t.Fatal("device action did not focus the linked package list")
	}
	m = sendMessage(m, tea.WindowSizeMsg{Width: 50, Height: 22})
	if len(m.dashboardLayout().panes) != 1 || strings.Contains(m.View(), "1  Environment") {
		t.Fatal("a narrow terminal should show the focused pane only")
	}
	m = sendMessage(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	if len(m.dashboardLayout().panes) != 4 || m.sdkPane.GroupTitle != "Second_AVD" {
		t.Fatal("restoring the grid should keep the linked package selection")
	}
}

func TestDashboardFitsTerminal(t *testing.T) {
	for _, size := range []tea.WindowSizeMsg{{Width: 140, Height: 35}, {Width: 80, Height: 24}, {Width: 78, Height: 22}, {Width: 36, Height: 17}} {
		m := testDashboard(t, size.Width, size.Height)
		for _, tab := range []string{"1", "2", "3", "4"} {
			m = sendMessage(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(tab)})
			if width, height := lipgloss.Size(m.View()); width != size.Width || height != size.Height {
				t.Errorf("tab %s: rendered %dx%d in a %dx%d terminal", tab, width, height, size.Width, size.Height)
			}
		}
	}
}

func TestCommandPaletteSearchAndMouse(t *testing.T) {
	m := testDashboard(t, 80, 24)
	m = sendMessage(m, tea.KeyMsg{Type: tea.KeyCtrlP})
	if m.menu.mode != menuCommands || !strings.Contains(m.View(), "Command palette") {
		t.Fatal("Ctrl+P did not open the command palette")
	}
	m = sendMessage(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("virtual")})
	if entries := m.menuEntries(); len(entries) != 1 || entries[0].key != "3" {
		t.Fatalf("unexpected search results: %+v", entries)
	}
	m = clickText(t, m, "Show virtual devices")
	if m.activePane != PaneDevice || m.menu.mode != menuClosed {
		t.Fatal("clicking a command did not focus the devices pane")
	}
	m = clickText(t, m, "[Ctrl+P Menu]")
	m = sendMessage(m, tea.MouseMsg{X: 0, Y: 0, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	if m.menu.mode != menuClosed || m.activePane != PaneDevice {
		t.Fatal("clicking outside the palette should dismiss it without changing focus")
	}
}

func TestThemePickerMouseSavesAppearance(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
	t.Cleanup(func() { styles.ApplyAppearance(config.DefaultAppearance()) })

	m := testDashboard(t, 80, 24)
	m = clickText(t, m, "[t Theme]")
	if m.menu.mode != menuThemes || !strings.Contains(m.View(), "Dark") || !strings.Contains(m.View(), "Light") {
		t.Fatal("theme picker did not show the three themes")
	}
	m = clickText(t, m, "Light")
	if m.appearance.Theme != config.ThemeLight || !m.appearance.TerminalBackground {
		t.Fatal("choosing a theme should preserve the terminal background preference")
	}
	m = clickText(t, m, "Use terminal background")
	m = clickText(t, m, "[Esc Close]")
	want := config.Appearance{Theme: config.ThemeLight, TerminalBackground: false}
	if m.menu.mode != menuClosed || m.appearance != want || config.LoadAppearance() != want {
		t.Fatalf("appearance did not persist: model=%+v, saved=%+v", m.appearance, config.LoadAppearance())
	}
}
