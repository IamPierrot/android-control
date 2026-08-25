package android

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Client encapsulates interactions with the Android CLI and platform toolchain
type Client struct {
	SDKPath        string
	AVDPath        string
	AndroidCliPath string
}

// NewClient initializes a new Client using provided or detected paths
func NewClient(sdkPath string) *Client {
	if sdkPath == "" {
		sdkPath = os.Getenv("ANDROID_HOME")
		if sdkPath == "" {
			sdkPath = os.Getenv("ANDROID_SDK_ROOT")
		}
	}
	if sdkPath == "" {
		sdkPath = GetDefaultInstallPath()
	}

	avdPath := os.Getenv("ANDROID_AVD_HOME")
	if avdPath == "" {
		avdPath = filepath.Join(sdkPath, "avd")
	}

	cliPath := FindAndroidCLI(sdkPath)

	return &Client{
		SDKPath:        sdkPath,
		AVDPath:        avdPath,
		AndroidCliPath: cliPath,
	}
}

// SetCLIPath updates the active android CLI path
func (c *Client) SetCLIPath(p string) {
	c.AndroidCliPath = p
}

// execAndroid runs the android CLI with provided arguments
func (c *Client) execAndroid(ctx context.Context, args ...string) (string, error) {
	bin := c.AndroidCliPath
	if bin == "" {
		bin = "android"
		if runtime.GOOS == "windows" {
			bin = "android.exe"
		}
	}

	fullArgs := args
	if c.SDKPath != "" {
		fullArgs = append([]string{"--sdk=" + c.SDKPath}, args...)
	}

	cmd := exec.CommandContext(ctx, bin, fullArgs...)
	cmd.Env = os.Environ()

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	output := stdout.String()
	if stderr.Len() > 0 {
		if output != "" {
			output += "\n"
		}
		output += stderr.String()
	}

	if err != nil {
		return output, fmt.Errorf("android command %v failed: %w (output: %s)", args, err, output)
	}

	return output, nil
}

// FindTool locates companion tools like avdmanager, emulator, adb, sdkmanager
func (c *Client) FindTool(name string) string {
	var searchNames []string
	if runtime.GOOS == "windows" {
		searchNames = []string{name + ".bat", name + ".cmd", name + ".exe", name}
	} else {
		searchNames = []string{name}
	}

	// 1. Look in PATH
	for _, sn := range searchNames {
		if p, err := exec.LookPath(sn); err == nil {
			return p
		}
	}

	// 2. Look in SDK subdirectories
	subDirs := []string{
		filepath.Join("platform-tools"),
		filepath.Join("emulator"),
		filepath.Join("cmdline-tools", "latest", "bin"),
		filepath.Join("cmdline-tools", "lastest", "bin"),
		filepath.Join("cmdline-tools", "bin"),
		filepath.Join("tools", "bin"),
		filepath.Join("bin"),
	}

	// Also scan any versioned directory inside cmdline-tools/*/bin
	cmdlineDir := filepath.Join(c.SDKPath, "cmdline-tools")
	if entries, err := os.ReadDir(cmdlineDir); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				subDirs = append(subDirs, filepath.Join("cmdline-tools", e.Name(), "bin"))
			}
		}
	}

	for _, dir := range subDirs {
		for _, sn := range searchNames {
			cand := filepath.Join(c.SDKPath, dir, sn)
			if fi, err := os.Stat(cand); err == nil && !fi.IsDir() {
				return cand
			}
		}
	}

	return ""
}

// ListSDKs discovers installed and common available SDK packages
func (c *Client) ListSDKs(ctx context.Context) ([]SDKPackage, error) {
	var packages []SDKPackage
	seen := make(map[string]bool)

	// 1. Scan locally installed packages in SDKPath
	localPkgs := c.scanLocalSDKPackages()
	for _, p := range localPkgs {
		packages = append(packages, p)
		seen[p.Path] = true
	}

	// 2. Try querying via android sdk list
	out, err := c.execAndroid(ctx, "sdk", "list")
	if err == nil && out != "" {
		lines := strings.Split(out, "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "--") || strings.HasPrefix(line, "Available") || strings.HasPrefix(line, "Installed") {
				continue
			}
			parts := strings.Fields(line)
			if len(parts) >= 1 {
				pkgPath := parts[0]
				if !seen[pkgPath] && (strings.Contains(pkgPath, "/") || strings.Contains(pkgPath, ";") || strings.HasPrefix(pkgPath, "platforms") || strings.HasPrefix(pkgPath, "build-tools") || strings.HasPrefix(pkgPath, "system-images")) {
					category := categorizeSDK(pkgPath)
					packages = append(packages, SDKPackage{
						Path:        pkgPath,
						Category:    category,
						Version:     extractVersion(pkgPath),
						Description: formatSDKDescription(pkgPath),
						Installed:   false,
					})
					seen[pkgPath] = true
				}
			}
		}
	}

	// 3. Fallback popular standard packages if catalog empty
	standardPackages := []string{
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
		"system-images;android-34;google_apis;x86_64",
		"system-images;android-34;google_apis;arm64-v8a",
		"system-images;android-35;google_apis;x86_64",
		"system-images;android-35;google_apis;arm64-v8a",
	}

	for _, sp := range standardPackages {
		if !seen[sp] {
			packages = append(packages, SDKPackage{
				Path:        sp,
				Category:    categorizeSDK(sp),
				Version:     extractVersion(sp),
				Description: formatSDKDescription(sp),
				Installed:   false,
			})
			seen[sp] = true
		}
	}

	return packages, nil
}

// scanLocalSDKPackages inspects the filesystem to discover all installed components
func (c *Client) scanLocalSDKPackages() []SDKPackage {
	var pkgs []SDKPackage
	if c.SDKPath == "" {
		return pkgs
	}

	// Platforms
	platformsDir := filepath.Join(c.SDKPath, "platforms")
	if entries, err := os.ReadDir(platformsDir); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				name := e.Name()
				pkgs = append(pkgs, SDKPackage{
					Path:        "platforms;" + name,
					Category:    CategoryPlatform,
					Version:     strings.TrimPrefix(name, "android-"),
					Description: fmt.Sprintf("Android SDK Platform %s", strings.TrimPrefix(name, "android-")),
					Installed:   true,
					Location:    filepath.Join(platformsDir, name),
				})
			}
		}
	}

	// Build-Tools
	buildToolsDir := filepath.Join(c.SDKPath, "build-tools")
	if entries, err := os.ReadDir(buildToolsDir); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				name := e.Name()
				pkgs = append(pkgs, SDKPackage{
					Path:        "build-tools;" + name,
					Category:    CategoryBuildTools,
					Version:     name,
					Description: fmt.Sprintf("Android SDK Build-Tools %s", name),
					Installed:   true,
					Location:    filepath.Join(buildToolsDir, name),
				})
			}
		}
	}

	// Platform-Tools
	platformToolsDir := filepath.Join(c.SDKPath, "platform-tools")
	if fi, err := os.Stat(platformToolsDir); err == nil && fi.IsDir() {
		pkgs = append(pkgs, SDKPackage{
			Path:        "platform-tools",
			Category:    CategoryPlatformTools,
			Version:     "Latest",
			Description: "Android SDK Platform-Tools (adb, fastboot)",
			Installed:   true,
			Location:    platformToolsDir,
		})
	}

	// Emulator
	emulatorDir := filepath.Join(c.SDKPath, "emulator")
	if fi, err := os.Stat(emulatorDir); err == nil && fi.IsDir() {
		pkgs = append(pkgs, SDKPackage{
			Path:        "emulator",
			Category:    CategoryEmulator,
			Version:     "Latest",
			Description: "Android Emulator",
			Installed:   true,
			Location:    emulatorDir,
		})
	}

	// Cmdline-Tools
	cmdlineDir := filepath.Join(c.SDKPath, "cmdline-tools")
	if entries, err := os.ReadDir(cmdlineDir); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				pkgs = append(pkgs, SDKPackage{
					Path:        "cmdline-tools;" + e.Name(),
					Category:    CategoryCmdlineTools,
					Version:     e.Name(),
					Description: fmt.Sprintf("Android SDK Command-line Tools (%s)", e.Name()),
					Installed:   true,
					Location:    filepath.Join(cmdlineDir, e.Name()),
				})
			}
		}
	}

	// System-Images
	sysImgDir := filepath.Join(c.SDKPath, "system-images")
	if apiEntries, err := os.ReadDir(sysImgDir); err == nil {
		for _, api := range apiEntries {
			if api.IsDir() {
				apiPath := filepath.Join(sysImgDir, api.Name())
				if tagEntries, err := os.ReadDir(apiPath); err == nil {
					for _, tag := range tagEntries {
						if tag.IsDir() {
							tagPath := filepath.Join(apiPath, tag.Name())
							if abiEntries, err := os.ReadDir(tagPath); err == nil {
								for _, abi := range abiEntries {
									if abi.IsDir() {
										pkgPath := fmt.Sprintf("system-images;%s;%s;%s", api.Name(), tag.Name(), abi.Name())
										pkgs = append(pkgs, SDKPackage{
											Path:        pkgPath,
											Category:    CategorySystemImage,
											Version:     api.Name(),
											Description: fmt.Sprintf("System Image %s %s (%s)", api.Name(), tag.Name(), abi.Name()),
											Installed:   true,
											Location:    filepath.Join(tagPath, abi.Name()),
										})
									}
								}
							}
						}
					}
				}
			}
		}
	}

	return pkgs
}

// InstallSDK installs one or more SDK packages using android.exe
func (c *Client) InstallSDK(ctx context.Context, pkgName string) (string, error) {
	// Standardize package syntax (replace ; with / or pass as needed)
	formattedPkg := strings.ReplaceAll(pkgName, ";", "/")

	args := []string{"sdk", "install", formattedPkg}
	return c.execAndroid(ctx, args...)
}

// UpdateSDK updates an SDK package using android.exe
func (c *Client) UpdateSDK(ctx context.Context, pkgName string) (string, error) {
	formattedPkg := strings.ReplaceAll(pkgName, ";", "/")
	args := []string{"sdk", "update", formattedPkg}
	return c.execAndroid(ctx, args...)
}

// RemoveSDK removes an SDK package using android.exe
func (c *Client) RemoveSDK(ctx context.Context, pkgName string) (string, error) {
	formattedPkg := strings.ReplaceAll(pkgName, ";", "/")
	args := []string{"sdk", "remove", formattedPkg}
	return c.execAndroid(ctx, args...)
}

// ListAVDs lists all configured virtual devices using avdmanager or filesystem discovery
func (c *Client) ListAVDs(ctx context.Context) ([]AVDInfo, error) {
	var avds []AVDInfo
	seen := make(map[string]bool)

	// 1. Prioritize querying avdmanager list avd from CLI suite
	avdMgr := c.FindTool("avdmanager")
	if avdMgr != "" {
		cmd := exec.CommandContext(ctx, avdMgr, "list", "avd")
		cmd.Env = os.Environ()
		if out, err := cmd.CombinedOutput(); err == nil && len(out) > 0 {
			parsed := parseAvdManagerListOutput(string(out))
			for _, a := range parsed {
				if a.Name != "" && !seen[a.Name] {
					avds = append(avds, a)
					seen[a.Name] = true
				}
			}
		}
	}

	// 2. Also inspect AVD directory on disk (.ini and .avd folders)
	dirsToCheck := []string{
		c.AVDPath,
	}
	if userHome, err := os.UserHomeDir(); err == nil {
		dirsToCheck = append(dirsToCheck,
			filepath.Join(userHome, ".android", "avd"),
		)
	}

	for _, d := range dirsToCheck {
		if entries, err := os.ReadDir(d); err == nil {
			for _, e := range entries {
				if strings.HasSuffix(e.Name(), ".ini") {
					avdName := strings.TrimSuffix(e.Name(), ".ini")
					if !seen[avdName] {
						avd := c.parseAVDConfigFile(filepath.Join(d, e.Name()), avdName)
						avds = append(avds, avd)
						seen[avdName] = true
					}
				}
			}
		}
	}

	// 3. Mark running status by checking active emulators
	running, _ := c.ListRunningEmulators(ctx)
	for i := range avds {
		for _, r := range running {
			if strings.EqualFold(r.AVDName, avds[i].Name) || strings.Contains(strings.ToLower(r.AVDName), strings.ToLower(avds[i].Name)) {
				avds[i].IsRunning = true
				avds[i].SerialPort = r.Serial
				break
			}
		}
	}

	return avds, nil
}

func parseAvdManagerListOutput(out string) []AVDInfo {
	var avds []AVDInfo
	var current *AVDInfo

	scanner := bufio.NewScanner(strings.NewReader(out))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "Name:") {
			if current != nil && current.Name != "" {
				avds = append(avds, *current)
			}
			current = &AVDInfo{
				Name:    strings.TrimSpace(strings.TrimPrefix(line, "Name:")),
				Device:  "Generic Phone",
				Target:  "Android API",
				TagABI:  "x86_64",
				BasedOn: "Google APIs",
			}
		} else if current != nil {
			if strings.HasPrefix(line, "Device:") {
				current.Device = strings.TrimSpace(strings.TrimPrefix(line, "Device:"))
			} else if strings.HasPrefix(line, "Path:") {
				current.Path = strings.TrimSpace(strings.TrimPrefix(line, "Path:"))
			} else if strings.HasPrefix(line, "Target:") {
				current.Target = strings.TrimSpace(strings.TrimPrefix(line, "Target:"))
			} else if strings.HasPrefix(line, "Based on:") {
				parts := strings.Split(line, "Tag/ABI:")
				if len(parts) > 1 {
					current.BasedOn = strings.TrimSpace(strings.TrimPrefix(parts[0], "Based on:"))
					current.TagABI = strings.TrimSpace(parts[1])
				} else {
					current.BasedOn = strings.TrimSpace(strings.TrimPrefix(line, "Based on:"))
				}
			} else if strings.HasPrefix(line, "Tag/ABI:") {
				current.TagABI = strings.TrimSpace(strings.TrimPrefix(line, "Tag/ABI:"))
			} else if strings.HasPrefix(line, "Skin:") {
				current.Skin = strings.TrimSpace(strings.TrimPrefix(line, "Skin:"))
			} else if strings.HasPrefix(line, "Sdcard:") {
				current.SdCard = strings.TrimSpace(strings.TrimPrefix(line, "Sdcard:"))
			} else if strings.HasPrefix(line, "---------") {
				if current.Name != "" {
					avds = append(avds, *current)
					current = nil
				}
			}
		}
	}
	if current != nil && current.Name != "" {
		avds = append(avds, *current)
	}

	return avds
}

func (c *Client) parseAVDConfigFile(iniPath, avdName string) AVDInfo {
	avd := AVDInfo{
		Name:    avdName,
		Device:  "Generic Phone",
		Target:  "Android API",
		TagABI:  "x86_64",
		BasedOn: "Google APIs",
	}

	// Read pointer .ini to find path
	data, err := os.ReadFile(iniPath)
	if err == nil {
		lines := strings.Split(string(data), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "path=") {
				avd.Path = strings.TrimPrefix(line, "path=")
			}
			if strings.HasPrefix(line, "target=") {
				avd.Target = strings.TrimPrefix(line, "target=")
			}
		}
	}

	// Read config.ini in avd directory if found
	if avd.Path != "" {
		cfgPath := filepath.Join(avd.Path, "config.ini")
		if cfgData, err := os.ReadFile(cfgPath); err == nil {
			scanner := bufio.NewScanner(bytes.NewReader(cfgData))
			for scanner.Scan() {
				line := strings.TrimSpace(scanner.Text())
				if strings.HasPrefix(line, "hw.device.name=") {
					avd.Device = strings.TrimPrefix(line, "hw.device.name=")
				}
				if strings.HasPrefix(line, "tag.display=") {
					avd.BasedOn = strings.TrimPrefix(line, "tag.display=")
				}
				if strings.HasPrefix(line, "abi.type=") {
					avd.TagABI = strings.TrimPrefix(line, "abi.type=")
				}
				if strings.HasPrefix(line, "skin.name=") {
					avd.Skin = strings.TrimPrefix(line, "skin.name=")
				}
				if strings.HasPrefix(line, "sdcard.size=") {
					avd.SdCard = strings.TrimPrefix(line, "sdcard.size=")
				}
			}
		}
	}

	return avd
}

// CreateAVD creates a virtual device using avdmanager from the CLI suite
func (c *Client) CreateAVD(ctx context.Context, name, sysImg, deviceProfile string) (string, error) {
	avdMgr := c.FindTool("avdmanager")
	if avdMgr != "" {
		cmdArgs := []string{"create", "avd", "-n", name, "-k", sysImg, "--force"}
		if deviceProfile != "" {
			cmdArgs = append(cmdArgs, "-d", deviceProfile)
		}
		cmd := exec.CommandContext(ctx, avdMgr, cmdArgs...)
		cmd.Env = os.Environ()
		cmd.Stdin = strings.NewReader("no\n") // respond 'no' to custom hardware profile prompt
		b, err := cmd.CombinedOutput()
		if err != nil {
			return string(b), fmt.Errorf("avdmanager create avd failed: %w (output: %s)", err, string(b))
		}
		return string(b), nil
	}

	// Fallback to android CLI
	args := []string{"emulator", "create", "--name=" + name}
	if deviceProfile != "" {
		args = append(args, "--profile="+deviceProfile)
	}
	if sysImg != "" {
		formattedImg := strings.ReplaceAll(sysImg, ";", "/")
		args = append(args, "--image="+formattedImg)
	}

	return c.execAndroid(ctx, args...)
}

// DeleteAVD deletes a virtual device using avdmanager from the CLI suite
func (c *Client) DeleteAVD(ctx context.Context, name string) (string, error) {
	avdMgr := c.FindTool("avdmanager")
	if avdMgr != "" {
		cmd := exec.CommandContext(ctx, avdMgr, "delete", "avd", "-n", name)
		cmd.Env = os.Environ()
		b, err := cmd.CombinedOutput()
		if err == nil {
			return string(b), nil
		}
		if !strings.Contains(strings.ToLower(string(b)), "does not exist") {
			return string(b), err
		}
	}

	return c.execAndroid(ctx, "emulator", "delete", name)
}

// ListRunningEmulators queries running emulator instances via adb
func (c *Client) ListRunningEmulators(ctx context.Context) ([]EmulatorInstance, error) {
	var running []EmulatorInstance

	adbPath := c.FindTool("adb")
	if adbPath == "" {
		return running, nil
	}

	cmd := exec.CommandContext(ctx, adbPath, "devices", "-l")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return running, err
	}

	lines := strings.Split(string(out), "\n")
	rePort := regexp.MustCompile(`emulator-(\d+)`)

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "emulator-") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				serial := fields[0]
				state := fields[1]

				port := 5554
				if match := rePort.FindStringSubmatch(serial); len(match) > 1 {
					port, _ = strconv.Atoi(match[1])
				}

				// Query avd name from emulator via adb emu avd name
				avdName := queryAVDNameFromEmulator(adbPath, serial)
				if avdName == "" {
					avdName = serial
				}

				running = append(running, EmulatorInstance{
					Serial:  serial,
					AVDName: avdName,
					Port:    port,
					State:   state,
				})
			}
		}
	}

	return running, nil
}

func queryAVDNameFromEmulator(adbPath, serial string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, adbPath, "-s", serial, "emu", "avd", "name")
	b, err := cmd.Output()
	if err == nil {
		lines := strings.Split(string(b), "\n")
		for _, l := range lines {
			l = strings.TrimSpace(l)
			if l != "" && l != "OK" && !strings.Contains(l, "emulator") {
				return l
			}
		}
	}
	return ""
}

// StartEmulator boots an AVD using android CLI or emulator binary
func (c *Client) StartEmulator(avdName string, wipeData bool, coldBoot bool) error {
	emuBin := c.FindTool("emulator")
	if emuBin != "" {
		var args []string
		args = append(args, "-avd", avdName)
		if wipeData {
			args = append(args, "-wipe-data")
		}
		if coldBoot {
			args = append(args, "-no-snapshot-load")
		}

		cmd := exec.Command(emuBin, args...)
		cmd.Env = os.Environ()
		// Start detached in background
		return cmd.Start()
	}

	// Fallback to android emulator start
	bin := c.AndroidCliPath
	if bin == "" {
		bin = "android"
	}
	args := []string{"emulator", "start", avdName}
	if c.SDKPath != "" {
		args = append([]string{"--sdk=" + c.SDKPath}, args...)
	}
	cmd := exec.Command(bin, args...)
	cmd.Env = os.Environ()
	return cmd.Start()
}

// StopEmulator terminates a running emulator device
func (c *Client) StopEmulator(ctx context.Context, serialOrName string) error {
	adbPath := c.FindTool("adb")
	if adbPath != "" && strings.HasPrefix(serialOrName, "emulator-") {
		cmd := exec.CommandContext(ctx, adbPath, "-s", serialOrName, "emu", "kill")
		return cmd.Run()
	}

	_, err := c.execAndroid(ctx, "emulator", "stop", serialOrName)
	return err
}

// GetSystemInfo collects aggregated system status
func (c *Client) GetSystemInfo(ctx context.Context) SystemInfo {
	osInfo := DetectOS()

	info := SystemInfo{
		OS:             osInfo.DisplayName,
		Arch:           runtime.GOARCH,
		AndroidHome:    c.SDKPath,
		AndroidAvdHome: c.AVDPath,
		AndroidSdkHome: os.Getenv("ANDROID_SDK_HOME"),
		AndroidSdkRoot: os.Getenv("ANDROID_SDK_ROOT"),
		InstallPath:    c.SDKPath,
		InstallScope:   "Local (User)",
		AndroidCliPath: c.AndroidCliPath,
	}

	if info.AndroidSdkHome == "" {
		info.AndroidSdkHome = c.SDKPath
	}
	if info.AndroidSdkRoot == "" {
		info.AndroidSdkRoot = c.SDKPath
	}

	// CLI version
	if c.AndroidCliPath != "" {
		if ver, err := VerifyCLI(c.AndroidCliPath); err == nil {
			firstLine := strings.Split(strings.TrimSpace(ver), "\n")[0]
			info.AndroidCliVer = firstLine
		}
	}
	if info.AndroidCliVer == "" {
		info.AndroidCliVer = "Ready"
	}

	// Java info
	info.JavaHome = os.Getenv("JAVA_HOME")
	cmd := exec.CommandContext(ctx, "java", "-version")
	if out, err := cmd.CombinedOutput(); err == nil {
		firstLine := strings.Split(strings.TrimSpace(string(out)), "\n")[0]
		info.JavaVersion = firstLine
	} else {
		info.JavaVersion = "Not found / Default JRE"
	}

	// Stats
	sdks, _ := c.ListSDKs(ctx)
	var installedCount int
	for _, s := range sdks {
		if s.Installed {
			installedCount++
		}
	}
	info.InstalledSDKs = installedCount

	avds, _ := c.ListAVDs(ctx)
	info.TotalAVDs = len(avds)

	emus, _ := c.ListRunningEmulators(ctx)
	info.ActiveEmus = len(emus)

	info.DiskUsage = calculateDirSize(c.SDKPath)

	return info
}

func calculateDirSize(path string) string {
	if path == "" {
		return "N/A"
	}
	var size int64
	_ = filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err == nil && info != nil && !info.IsDir() {
			size += info.Size()
		}
		return nil
	})
	if size == 0 {
		return "0 MB"
	}
	if size >= 1024*1024*1024 {
		return fmt.Sprintf("%.2f GB", float64(size)/(1024*1024*1024))
	}
	return fmt.Sprintf("%.1f MB", float64(size)/(1024*1024))
}

func categorizeSDK(pkgPath string) SDKPackageCategory {
	lower := strings.ToLower(pkgPath)
	if strings.HasPrefix(lower, "platforms") || strings.Contains(lower, "android-") && !strings.Contains(lower, "system-images") && !strings.Contains(lower, "build-tools") {
		return CategoryPlatform
	}
	if strings.HasPrefix(lower, "build-tools") {
		return CategoryBuildTools
	}
	if strings.HasPrefix(lower, "platform-tools") {
		return CategoryPlatformTools
	}
	if strings.HasPrefix(lower, "system-images") {
		return CategorySystemImage
	}
	if strings.HasPrefix(lower, "cmdline-tools") {
		return CategoryCmdlineTools
	}
	if strings.HasPrefix(lower, "emulator") {
		return CategoryEmulator
	}
	return CategoryOther
}

func extractVersion(pkgPath string) string {
	parts := strings.Split(strings.ReplaceAll(pkgPath, "/", ";"), ";")
	if len(parts) > 1 {
		return parts[1]
	}
	return "Latest"
}

func formatSDKDescription(pkgPath string) string {
	clean := strings.ReplaceAll(pkgPath, "/", ";")
	parts := strings.Split(clean, ";")
	if len(parts) == 0 {
		return pkgPath
	}

	switch parts[0] {
	case "platforms":
		if len(parts) > 1 {
			return fmt.Sprintf("Android SDK Platform %s", strings.TrimPrefix(parts[1], "android-"))
		}
	case "build-tools":
		if len(parts) > 1 {
			return fmt.Sprintf("Android SDK Build-Tools %s", parts[1])
		}
	case "system-images":
		if len(parts) >= 4 {
			return fmt.Sprintf("System Image %s %s (%s)", parts[1], parts[2], parts[3])
		}
	case "cmdline-tools":
		if len(parts) > 1 {
			return fmt.Sprintf("Android SDK Command-line Tools (%s)", parts[1])
		}
	}
	return pkgPath
}
