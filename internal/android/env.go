package android

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// DetectOS returns detected OS and architecture information along with download URL
func DetectOS() OSInfo {
	goos := runtime.GOOS
	goarch := runtime.GOARCH

	info := OSInfo{
		OS:   goos,
		Arch: goarch,
	}

	switch goos {
	case "windows":
		info.DisplayName = "Windows (x86_64)"
		info.BinaryName = "android.exe"
		info.DownloadURL = "https://dl.google.com/android/cli/latest/windows_x86_64/android.exe"
	case "darwin":
		if goarch == "arm64" {
			info.DisplayName = "macOS (Apple Silicon M1/M2/M3/M4)"
			info.IsAppleChip = true
			info.BinaryName = "android"
			info.DownloadURL = "https://dl.google.com/android/cli/latest/darwin_arm64/android"
		} else {
			info.DisplayName = "macOS (Intel x86_64)"
			info.IsAppleChip = false
			info.BinaryName = "android"
			info.DownloadURL = "https://dl.google.com/android/cli/latest/darwin_x86_64/android"
		}
	case "linux":
		info.DisplayName = "Linux (x86_64)"
		info.BinaryName = "android"
		info.DownloadURL = "https://dl.google.com/android/cli/latest/linux_x86_64/android"
	default:
		info.DisplayName = fmt.Sprintf("%s (%s)", goos, goarch)
		info.BinaryName = "android"
		info.DownloadURL = "https://dl.google.com/android/cli/latest/linux_x86_64/android"
	}

	return info
}

// GetDefaultInstallPath returns standard default SDK directory based on OS
func GetDefaultInstallPath() string {
	switch runtime.GOOS {
	case "windows":
		localAppData := os.Getenv("LOCALAPPDATA")
		if localAppData != "" {
			return filepath.Join(localAppData, "Android", "Sdk")
		}
		userProfile := os.Getenv("USERPROFILE")
		if userProfile != "" {
			return filepath.Join(userProfile, "AppData", "Local", "Android", "Sdk")
		}
		return `C:\Android\Sdk`
	case "darwin":
		home := os.Getenv("HOME")
		if home != "" {
			return filepath.Join(home, "Library", "Android", "sdk")
		}
		return "/Library/Android/sdk"
	default: // linux and others
		home := os.Getenv("HOME")
		if home != "" {
			return filepath.Join(home, "Android", "Sdk")
		}
		return "/opt/android-sdk"
	}
}

// CheckCurrentEnv checks if ANDROID_HOME and android binary are properly configured
func CheckCurrentEnv() (EnvConfig, bool) {
	androidHome := os.Getenv("ANDROID_HOME")
	if androidHome == "" {
		androidHome = os.Getenv("ANDROID_SDK_ROOT")
	}

	cfg := EnvConfig{
		InstallPath:    androidHome,
		AndroidHome:    androidHome,
		AndroidAvdHome: os.Getenv("ANDROID_AVD_HOME"),
		AndroidSdkHome: os.Getenv("ANDROID_SDK_HOME"),
		AndroidSdkRoot: os.Getenv("ANDROID_SDK_ROOT"),
	}

	if cfg.AndroidAvdHome == "" && androidHome != "" {
		cfg.AndroidAvdHome = filepath.Join(androidHome, "avd")
	}
	if cfg.AndroidSdkHome == "" && androidHome != "" {
		cfg.AndroidSdkHome = androidHome
	}
	if cfg.AndroidSdkRoot == "" && androidHome != "" {
		cfg.AndroidSdkRoot = androidHome
	}

	// Locate android CLI binary
	cliPath := FindAndroidCLI(androidHome)
	cfg.AndroidCliPath = cliPath

	// Configured if ANDROID_HOME exists on disk and android CLI is found
	if androidHome != "" {
		if _, err := os.Stat(androidHome); err == nil && cliPath != "" {
			cfg.IsConfigured = true
			return cfg, true
		}
	}

	return cfg, false
}

// FindAndroidCLI searches for the android.exe or android binary in candidate paths
func FindAndroidCLI(sdkPath string) string {
	binaryName := "android"
	if runtime.GOOS == "windows" {
		binaryName = "android.exe"
	}

	// 1. Look in PATH
	if p, err := exec.LookPath(binaryName); err == nil {
		return p
	}

	var candidates []string

	if sdkPath != "" {
		candidates = append(candidates,
			filepath.Join(sdkPath, "bin", binaryName),
			filepath.Join(sdkPath, binaryName),
			filepath.Join(sdkPath, "cmdline-tools", "latest", "bin", binaryName),
			filepath.Join(sdkPath, "cmdline-tools", "lastest", "bin", binaryName),
			filepath.Join(sdkPath, "cmdline-tools", "bin", binaryName),
		)
	}

	// Standard fallback directories
	if runtime.GOOS == "windows" {
		if userProfile := os.Getenv("USERPROFILE"); userProfile != "" {
			candidates = append(candidates,
				filepath.Join(userProfile, "AppData", "AndroidCLI", binaryName),
				filepath.Join(userProfile, "AppData", "Local", "AndroidCLI", binaryName),
			)
		}
		if localAppData := os.Getenv("LOCALAPPDATA"); localAppData != "" {
			candidates = append(candidates,
				filepath.Join(localAppData, "AndroidCLI", binaryName),
				filepath.Join(localAppData, "Android", "Sdk", "bin", binaryName),
			)
		}
		candidates = append(candidates,
			filepath.Join(`C:\AndroidCLI`, binaryName),
			filepath.Join(`C:\Android\Sdk\bin`, binaryName),
		)
	} else {
		if home := os.Getenv("HOME"); home != "" {
			candidates = append(candidates,
				filepath.Join(home, ".local", "bin", binaryName),
				filepath.Join(home, "bin", binaryName),
			)
		}
		candidates = append(candidates,
			filepath.Join("/usr/local/bin", binaryName),
			filepath.Join("/opt/android-cli", binaryName),
		)
	}

	for _, cand := range candidates {
		if fi, err := os.Stat(cand); err == nil && !fi.IsDir() {
			return cand
		}
	}

	return ""
}

// ApplyEnvironment sets environment variables for current process and persists them
func ApplyEnvironment(sdkPath string, isGlobal bool) error {
	sdkPath = filepath.Clean(sdkPath)
	avdPath := filepath.Join(sdkPath, "avd")

	// Ensure directories exist
	if err := os.MkdirAll(sdkPath, 0755); err != nil {
		return fmt.Errorf("failed to create SDK directory %s: %w", sdkPath, err)
	}
	if err := os.MkdirAll(avdPath, 0755); err != nil {
		return fmt.Errorf("failed to create AVD directory %s: %w", avdPath, err)
	}
	binDir := filepath.Join(sdkPath, "bin")
	_ = os.MkdirAll(binDir, 0755)

	// 1. Set in active process
	_ = os.Setenv("ANDROID_HOME", sdkPath)
	_ = os.Setenv("ANDROID_AVD_HOME", avdPath)
	_ = os.Setenv("ANDROID_SDK_HOME", sdkPath)
	_ = os.Setenv("ANDROID_SDK_ROOT", sdkPath)

	pathsToAdd := []string{
		binDir,
		filepath.Join(sdkPath, "cmdline-tools", "latest", "bin"),
		filepath.Join(sdkPath, "platform-tools"),
		filepath.Join(sdkPath, "emulator"),
	}

	currPath := os.Getenv("PATH")
	for _, p := range pathsToAdd {
		if !strings.Contains(currPath, p) {
			currPath = p + string(os.PathListSeparator) + currPath
		}
	}
	_ = os.Setenv("PATH", currPath)

	// 2. Persist to system / user profile
	if runtime.GOOS == "windows" {
		return persistWindowsEnv(sdkPath, avdPath, pathsToAdd, isGlobal)
	}
	return persistUnixEnv(sdkPath, avdPath, pathsToAdd, isGlobal)
}

// persistWindowsEnv persists variables using PowerShell Environment API
func persistWindowsEnv(sdkPath, avdPath string, binPaths []string, isGlobal bool) error {
	target := "User"
	if isGlobal {
		target = "Machine"
	}

	vars := map[string]string{
		"ANDROID_HOME":     sdkPath,
		"ANDROID_AVD_HOME": avdPath,
		"ANDROID_SDK_HOME": sdkPath,
		"ANDROID_SDK_ROOT": sdkPath,
	}

	for k, v := range vars {
		script := fmt.Sprintf(`[Environment]::SetEnvironmentVariable('%s', '%s', '%s')`, k, strings.ReplaceAll(v, `'`, `''`), target)
		cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
		_ = cmd.Run()
	}

	// Update PATH
	getScript := fmt.Sprintf(`[Environment]::GetEnvironmentVariable('Path', '%s')`, target)
	out, err := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", getScript).Output()
	if err == nil {
		origPath := strings.TrimSpace(string(out))
		newPath := origPath
		for _, bp := range binPaths {
			if !strings.Contains(strings.ToLower(newPath), strings.ToLower(bp)) {
				if newPath != "" && !strings.HasSuffix(newPath, ";") {
					newPath += ";"
				}
				newPath += bp
			}
		}
		if newPath != origPath {
			setScript := fmt.Sprintf(`[Environment]::SetEnvironmentVariable('Path', '%s', '%s')`, strings.ReplaceAll(newPath, `'`, `''`), target)
			_ = exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", setScript).Run()
		}
	}

	return nil
}

// persistUnixEnv writes exports to user shell configuration or /etc/profile.d
func persistUnixEnv(sdkPath, avdPath string, binPaths []string, isGlobal bool) error {
	binJoin := strings.Join(binPaths, ":")
	exportBlock := fmt.Sprintf(`
# Android SDK & CLI Configuration (Generated by androidctl)
export ANDROID_HOME="%s"
export ANDROID_AVD_HOME="%s"
export ANDROID_SDK_HOME="%s"
export ANDROID_SDK_ROOT="%s"
export PATH="%s:$PATH"
`, sdkPath, avdPath, sdkPath, sdkPath, binJoin)

	if isGlobal {
		profileDir := "/etc/profile.d"
		if err := os.MkdirAll(profileDir, 0755); err == nil {
			f, err := os.OpenFile(filepath.Join(profileDir, "androidctl.sh"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
			if err == nil {
				_, _ = f.WriteString(exportBlock)
				_ = f.Close()
				return nil
			}
		}
	}

	home := os.Getenv("HOME")
	if home == "" {
		return nil
	}

	rcFiles := []string{
		filepath.Join(home, ".bashrc"),
		filepath.Join(home, ".zshrc"),
		filepath.Join(home, ".profile"),
	}

	for _, rc := range rcFiles {
		if _, err := os.Stat(rc); err == nil {
			content, err := os.ReadFile(rc)
			if err == nil && !strings.Contains(string(content), "ANDROID_HOME") {
				f, err := os.OpenFile(rc, os.O_APPEND|os.O_WRONLY, 0644)
				if err == nil {
					_, _ = f.WriteString(exportBlock)
					_ = f.Close()
				}
			}
		}
	}

	return nil
}
