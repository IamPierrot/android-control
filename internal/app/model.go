package app

import (
	"github.com/iampierrot/androidctl/internal/android"
	"github.com/iampierrot/androidctl/internal/ui/components"
)

// PaneID identifies the active quadrant
type PaneID int

const (
	PaneEmulator PaneID = iota
	PaneSDK
	PaneAVD
	PaneInfo
)

// Model is the root state for androidctl TUI
type Model struct {
	width      int
	height     int
	activePane PaneID
	quitting   bool

	client *android.Client

	emulatorPane components.EmulatorPane
	sdkPane      components.SDKPane
	avdPane      components.AVDPane
	infoPane     components.InfoPane
	statusBar    components.StatusBar
	modal        components.ModalState
}

// NewModel creates an initialized main application model
func NewModel(sdkPath string) Model {
	cli := android.NewClient(sdkPath)

	return Model{
		activePane:   PaneEmulator,
		client:       cli,
		emulatorPane: components.NewEmulatorPane(),
		sdkPane:      components.NewSDKPane(),
		avdPane:      components.NewAVDPane(),
		infoPane:     components.NewInfoPane(),
		statusBar:    components.NewStatusBar(),
		modal:        components.NewModalState(),
	}
}
