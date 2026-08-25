package app

import (
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/lipgloss"
	"github.com/iampierrot/androidctl/internal/android"
	"github.com/iampierrot/androidctl/internal/ui/components"
	"github.com/iampierrot/androidctl/internal/ui/styles"
)

// AppState defines the screen state (Loading vs Dashboard)
type AppState int

const (
	StateLoading AppState = iota
	StateDashboard
)

// PaneID identifies the active quadrant
type PaneID int

const (
	PaneInfo PaneID = iota // [1] Info & Environment
	PaneSDK                // [2] SDK Manager
	PaneEmulator           // [3] Emulator Manager
	PaneAVD                // [4] AVD Manager
)

// Model is the root state for androidctl TUI
type Model struct {
	state      AppState
	width      int
	height     int
	isSmall    bool
	activePane PaneID
	quitting   bool

	// Initial loading pane state
	loadingSpinner spinner.Model
	loadingStep    int
	loadingStatus  string

	client *android.Client

	infoPane     components.InfoPane
	sdkPane      components.SDKPane
	emulatorPane components.EmulatorPane
	avdPane      components.AVDPane
	statusBar    components.StatusBar
	modal        components.ModalState
}

// NewModel creates an initialized main application model
func NewModel(sdkPath string) Model {
	cli := android.NewClient(sdkPath)

	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(styles.ColorSecondary)

	return Model{
		state:          StateLoading,
		loadingSpinner: sp,
		loadingStep:    1,
		loadingStatus:  "Synchronizing Android SDK & querying available packages...",
		activePane:     PaneInfo,
		client:         cli,
		infoPane:       components.NewInfoPane(),
		sdkPane:        components.NewSDKPane(),
		emulatorPane:   components.NewEmulatorPane(),
		avdPane:        components.NewAVDPane(),
		statusBar:      components.NewStatusBar(),
		modal:          components.NewModalState(),
	}
}
