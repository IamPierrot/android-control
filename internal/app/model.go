package app

import (
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/lipgloss"
	"github.com/iampierrot/androidctl/internal/android"
	"github.com/iampierrot/androidctl/internal/config"
	"github.com/iampierrot/androidctl/internal/ui/components"
	"github.com/iampierrot/androidctl/internal/ui/styles"
)

// AppState re-exports top-level screen state from config
type AppState = config.AppState

const (
	StateLoading   = config.StateLoading
	StateDashboard = config.StateDashboard
)

// PaneID re-exports active quadrant identifier from config
type PaneID = config.PaneID

const (
	PaneInfo     = config.PaneInfo
	PaneSDK      = config.PaneSDK
	PaneDevice   = config.PaneDevice
	PanePreset   = config.PanePreset
	PaneEmulator = config.PaneEmulator
	PaneAVD      = config.PaneAVD
)

// Model is the root state for androidctl TUI
type Model struct {
	state      AppState
	width      int
	height     int
	activePane PaneID
	quitting   bool

	// Initial loading pane state
	loadingSpinner spinner.Model
	loadingStep    int
	loadingStatus  string

	client *android.Client

	infoPane      components.InfoPane
	sdkPane       components.SDKPane
	emulatorPane  components.EmulatorPane
	presetPane    components.PresetPane
	statusBar     components.StatusBar
	modal         components.ModalState
	pendingTarget string
	linkedFrom    PaneID
	refreshID     int
	appearance    config.Appearance
	menu          quickMenu
}

// NewModel creates an initialized main application model
func NewModel(sdkPath string, appearance config.Appearance) Model {
	cli := android.NewClient(sdkPath)

	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(styles.ColorSecondary)

	model := Model{
		state:          StateLoading,
		loadingSpinner: sp,
		loadingStep:    1,
		loadingStatus:  "Synchronizing Android SDK & querying available packages...",
		activePane:     PaneSDK,
		client:         cli,
		infoPane:       components.NewInfoPane(),
		sdkPane:        components.NewSDKPane(),
		emulatorPane:   components.NewEmulatorPane(),
		presetPane:     components.NewPresetPane(),
		statusBar:      components.NewStatusBar(),
		modal:          components.NewModalState(),
		appearance:     appearance,
	}
	model.updateActivePaneFocus()
	return model
}
