package android

import (
	"time"

	"github.com/iampierrot/androidctl/internal/config"
)

// OSInfo holds detected operating system information
type OSInfo struct {
	OS          string // "windows", "linux", "darwin"
	Arch        string // "amd64", "arm64", "386", etc.
	DisplayName string // "Windows x86_64", "macOS (Apple Silicon)", etc.
	IsAppleChip bool
	BinaryName  string // "android.exe" or "android"
	DownloadURL string // official download URL for android CLI
}

// EnvConfig holds Android environment variable configuration
type EnvConfig struct {
	InstallPath    string `json:"install_path"`
	AndroidHome    string `json:"android_home"`
	AndroidAvdHome string `json:"android_avd_home"`
	AndroidSdkHome string `json:"android_sdk_home"`
	AndroidSdkRoot string `json:"android_sdk_root"`
	AndroidCliPath string `json:"android_cli_path"`
	IsGlobal       bool   `json:"is_global"`
	IsConfigured   bool   `json:"is_configured"`
}

// SDKPackageCategory re-exports category definition from config package
type SDKPackageCategory = config.SDKPackageCategory

const (
	CategoryPlatform      = config.CategoryPlatform
	CategoryBuildTools    = config.CategoryBuildTools
	CategoryPlatformTools = config.CategoryPlatformTools
	CategorySystemImage   = config.CategorySystemImage
	CategoryNDK           = config.CategoryNDK
	CategoryCmdlineTools  = config.CategoryCmdlineTools
	CategoryEmulator      = config.CategoryEmulator
	CategoryOther         = config.CategoryOther
)

// SDKPackage represents an Android SDK package/component
type SDKPackage struct {
	Path        string             `json:"path"`        // e.g. "platforms;android-34" or "build-tools;34.0.0"
	Category    SDKPackageCategory `json:"category"`    // CategoryPlatform, etc.
	Version     string             `json:"version"`     // "34.0.0" or "Android 14"
	Description string             `json:"description"` // Description or friendly name
	Installed   bool               `json:"installed"`   // true if installed locally
	Location    string             `json:"location"`    // directory path if installed
	Size        string             `json:"size"`        // human readable size
}

// AVDInfo represents an Android Virtual Device (emulator image)
type AVDInfo struct {
	Name        string `json:"name"`                   // AVD Name (e.g. "Pixel_7_API_34")
	Device      string `json:"device"`                 // "pixel_7"
	Target      string `json:"target"`                 // "Android 14.0 (Google APIs)"
	BasedOn     string `json:"based_on"`               // "Android 14.0 (API level 34)"
	TagABI      string `json:"tag_abi"`                // "google_apis/x86_64" or "google_apis/arm64-v8a"
	SystemImage string `json:"system_image,omitempty"` // SDK package ID from config.ini
	Path        string `json:"path"`                   // Absolute path to .avd folder
	Skin        string `json:"skin"`                   // "1080x2400"
	SdCard      string `json:"sd_card"`                // "512M"
	IsRunning   bool   `json:"is_running"`             // true if active in emulator process
	SerialPort  string `json:"serial_port"`            // "emulator-5554" if running
}

// EmulatorInstance represents a running emulator process
type EmulatorInstance struct {
	Serial  string    `json:"serial"`   // "emulator-5554"
	AVDName string    `json:"avd_name"` // "Pixel_7_API_34"
	Port    int       `json:"port"`     // 5554
	Pid     int       `json:"pid"`
	State   string    `json:"state"` // "device", "offline", "bootloader"
	Started time.Time `json:"started"`
}

// SystemInfo aggregates environment and system metrics for UI display
type SystemInfo struct {
	OS             string
	Arch           string
	InstallPath    string
	InstallScope   string
	AndroidHome    string
	AndroidAvdHome string
	AndroidSdkHome string
	AndroidSdkRoot string
	AndroidCliPath string
	AndroidCliVer  string
	JavaHome       string
	JavaVersion    string
	DiskUsage      string
	InstalledSDKs  int
	TotalAVDs      int
	ActiveEmus     int
}
