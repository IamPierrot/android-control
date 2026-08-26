package config

import "time"

// Environment Variable Names
const (
	EnvAndroidHome    = "ANDROID_HOME"
	EnvAndroidAvdHome = "ANDROID_AVD_HOME"
	EnvAndroidSdkHome = "ANDROID_SDK_HOME"
	EnvAndroidSdkRoot = "ANDROID_SDK_ROOT"
	EnvPath           = "PATH"
)

// Official Android CLI Download URLs
const (
	URLAndroidCLIWindows     = "https://dl.google.com/android/cli/latest/windows_x86_64/android.exe"
	URLAndroidCLIDarwinArm64 = "https://dl.google.com/android/cli/latest/darwin_arm64/android"
	URLAndroidCLIDarwinX86   = "https://dl.google.com/android/cli/latest/darwin_x86_64/android"
	URLAndroidCLILinux       = "https://dl.google.com/android/cli/latest/linux_x86_64/android"
)

// Standard Binary and Tool Names
const (
	BinaryAndroidCLIWindows = "android.exe"
	BinaryAndroidCLIUnix    = "android"
	ToolAVDManager          = "avdmanager"
	ToolSDKManager          = "sdkmanager"
	ToolEmulator            = "emulator"
	ToolADB                 = "adb"
)

// Cache and File Names
const (
	SDKCacheFileName = ".androidctl_sdk_cache.json"
)

// SDK List Batch and Lazy Load Limits
const (
	InitialSDKBatch = 20
	LoadMoreBatch   = 15
	StreamBatchSize = 25
)

// Timeouts
const (
	TimeoutQuickInit     = 5 * time.Second
	TimeoutRefresh       = 20 * time.Second
	TimeoutCatalogStream = 45 * time.Second
	TimeoutSDKInstall    = 15 * time.Minute
	TimeoutSDKUpdate     = 10 * time.Minute
	TimeoutSDKRemove     = 2 * time.Minute
	TimeoutAVDCreate     = 2 * time.Minute
	TimeoutAVDDelete     = 30 * time.Second
	TimeoutStopEmulator  = 5 * time.Second
	TimeoutHTTPDownload  = 10 * time.Minute
)

// UI Responsive Breakpoints & Dimensions
const (
	SmallWidthBreakpoint  = 96
	SmallHeightBreakpoint = 28
	MinPaneWidth          = 30
	MinPaneHeight         = 8
	ModalDefaultWidth     = 90
)
