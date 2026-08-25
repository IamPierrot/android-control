package android

import "time"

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

// SDKPackageCategory defines categories of SDK components
type SDKPackageCategory string

const (
	CategoryPlatform      SDKPackageCategory = "Platforms"
	CategoryBuildTools    SDKPackageCategory = "Build Tools"
	CategoryPlatformTools SDKPackageCategory = "Platform Tools"
	CategorySystemImage   SDKPackageCategory = "System Images"
	CategoryCmdlineTools  SDKPackageCategory = "Cmdline Tools"
	CategoryEmulator      SDKPackageCategory = "Emulator"
	CategoryOther         SDKPackageCategory = "Other"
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
	Name       string `json:"name"`        // AVD Name (e.g. "Pixel_7_API_34")
	Device     string `json:"device"`      // "pixel_7"
	Target     string `json:"target"`      // "Android 14.0 (Google APIs)"
	BasedOn    string `json:"based_on"`    // "Android 14.0 (API level 34)"
	TagABI     string `json:"tag_abi"`     // "google_apis/x86_64" or "google_apis/arm64-v8a"
	Path       string `json:"path"`        // Absolute path to .avd folder
	Skin       string `json:"skin"`        // "1080x2400"
	SdCard     string `json:"sd_card"`     // "512M"
	IsRunning  bool   `json:"is_running"`  // true if currently active emulator
	SerialPort string `json:"serial_port"` // "emulator-5554"
}

// EmulatorInstance represents a running emulator device
type EmulatorInstance struct {
	Serial     string    `json:"serial"`      // "emulator-5554"
	AVDName    string    `json:"avd_name"`    // "Pixel_7_API_34"
	Port       int       `json:"port"`        // 5554
	State      string    `json:"state"`       // "device", "offline", "bootloader"
	Pid        int       `json:"pid"`         // process ID if started by us
	LaunchedAt time.Time `json:"launched_at"` // when it was started
}

// SystemInfo aggregates system and Android environment details for display
type SystemInfo struct {
	OS             string `json:"os"`
	Arch           string `json:"arch"`
	AndroidHome    string `json:"android_home"`
	AndroidAvdHome string `json:"android_avd_home"`
	AndroidSdkHome string `json:"android_sdk_home"`
	AndroidSdkRoot string `json:"android_sdk_root"`
	InstallPath    string `json:"install_path"`
	InstallScope   string `json:"install_scope"` // "Local (User)" or "Global (System)"
	AndroidCliPath string `json:"android_cli_path"`
	AndroidCliVer  string `json:"android_cli_ver"`
	JavaHome       string `json:"java_home"`
	JavaVersion    string `json:"java_version"`
	InstalledSDKs  int    `json:"installed_sdks"`
	TotalAVDs      int    `json:"total_avds"`
	ActiveEmus     int    `json:"active_emus"`
	DiskUsage      string `json:"disk_usage"`
}
