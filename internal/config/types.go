package config

// SDKPackageCategory defines categories of SDK components
type SDKPackageCategory string

const (
	CategoryPlatform      SDKPackageCategory = "Platforms"
	CategoryBuildTools    SDKPackageCategory = "Build Tools"
	CategoryPlatformTools SDKPackageCategory = "Platform Tools"
	CategorySystemImage   SDKPackageCategory = "System Images"
	CategoryNDK           SDKPackageCategory = "NDK & CMake"
	CategoryCmdlineTools  SDKPackageCategory = "Cmdline Tools"
	CategoryEmulator      SDKPackageCategory = "Emulator"
	CategoryOther         SDKPackageCategory = "Other"
)

// PaneID identifies the active quadrant in the 4-panel dashboard
type PaneID int

const (
	PaneInfo   PaneID = iota // [1] Info & Environment
	PaneSDK                  // [2] SDK Manager
	PaneDevice               // [3] Virtual Devices & Emulators
	PanePreset               // [4] Recommended Presets & Quick Install
)

// Compatibility aliases
const (
	PaneEmulator = PaneDevice
	PaneAVD      = PanePreset
)

// AppState defines top-level screen mode (Loading vs Dashboard)
type AppState int

const (
	StateLoading AppState = iota
	StateDashboard
)

// WizardStep represents stages in the setup wizard
type WizardStep int

const (
	StepWelcome WizardStep = iota
	StepPathInput
	StepScopeSelect
	StepDownloading
	StepComplete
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
	ModalInstallPreset
	ModalCreatePreset
	ModalExportPreset
	ModalImportPreset
)

// StandardPackages lists essential packages present upon immediate startup
var StandardPackages = []string{
	"platforms;android-35",
	"platforms;android-34",
	"platforms;android-33",
	"platforms;android-32",
	"platforms;android-31",
	"build-tools;35.0.0",
	"build-tools;34.0.0",
	"build-tools;33.0.2",
	"platform-tools",
	"emulator",
	"cmdline-tools;latest",
	"system-images;android-35;google_apis;x86_64",
	"system-images;android-35;google_apis;arm64-v8a",
	"system-images;android-34;google_apis;x86_64",
	"system-images;android-34;google_apis;arm64-v8a",
}
