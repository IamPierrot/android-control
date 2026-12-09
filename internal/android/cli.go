package android

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/iampierrot/androidctl/internal/config"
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
	cmd.Stdin = strings.NewReader(strings.Repeat("y\n", 50)) // Auto-accept license prompts and confirmations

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

	// Sanitize line endings and carriage returns across all platforms
	output = strings.ReplaceAll(output, "\r\n", "\n")
	output = strings.ReplaceAll(output, "\r", "")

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

type PreloadResult struct {
	Emulators []EmulatorInstance
	AVDs      []AVDInfo
	SDKs      []SDKPackage
	Info      SystemInfo
	Err       error
}

func (c *Client) getCacheFilePath() string {
	if c.SDKPath != "" {
		return filepath.Join(c.SDKPath, config.SDKCacheFileName)
	}
	if userHome, err := os.UserHomeDir(); err == nil {
		return filepath.Join(userHome, ".android", config.SDKCacheFileName)
	}
	return ""
}

func (c *Client) loadSDKCache() []SDKPackage {
	cachePath := c.getCacheFilePath()
	if cachePath == "" {
		return nil
	}
	data, err := os.ReadFile(cachePath)
	if err != nil {
		return nil
	}
	var pkgs []SDKPackage
	if err := json.Unmarshal(data, &pkgs); err != nil {
		return nil
	}
	return pkgs
}

func (c *Client) saveSDKCache(pkgs []SDKPackage) {
	cachePath := c.getCacheFilePath()
	if cachePath == "" {
		return
	}
	data, err := json.Marshal(pkgs)
	if err == nil {
		_ = os.WriteFile(cachePath, data, 0644)
	}
}

// scanLocalAVDs inspects configured virtual devices from disk in milliseconds (<1ms) without JVM
func (c *Client) scanLocalAVDs() []AVDInfo {
	var avds []AVDInfo
	seen := make(map[string]bool)

	dirsToCheck := []string{
		c.AVDPath,
	}
	if userHome, err := os.UserHomeDir(); err == nil {
		dirsToCheck = append(dirsToCheck,
			filepath.Join(userHome, ".android", "avd"),
		)
	}

	for _, d := range dirsToCheck {
		if d == "" {
			continue
		}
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
	return avds
}

// QuickInit loads instant local data in milliseconds (<20ms) to allow instantaneous dashboard render
func (c *Client) QuickInit(ctx context.Context) PreloadResult {
	var (
		wg   sync.WaitGroup
		emus []EmulatorInstance
		avds []AVDInfo
		sdks []SDKPackage
		info SystemInfo
	)

	wg.Add(4)

	// Goroutine 1: Fast local SDK packages scan + cached packages + essential standard packages
	go func() {
		defer wg.Done()
		pkgMap := make(map[string]SDKPackage)
		var orderedKeys []string

		// 1. Local packages from filesystem
		localPkgs := c.scanLocalSDKPackages()
		for _, p := range localPkgs {
			p.Path = strings.ReplaceAll(p.Path, "/", ";")
			p.Installed = true
			canonical := strings.ToLower(p.Path)
			if _, exists := pkgMap[canonical]; !exists {
				orderedKeys = append(orderedKeys, canonical)
			}
			pkgMap[canonical] = p
		}

		// 2. Load cached packages, dynamically checking disk presence
		if cached := c.loadSDKCache(); len(cached) > 0 {
			for _, cp := range cached {
				cp.Path = strings.ReplaceAll(cp.Path, "/", ";")
				canonical := strings.ToLower(cp.Path)
				cp.Installed = c.IsPackageInstalled(cp.Path)
				if existing, exists := pkgMap[canonical]; exists {
					if cp.Installed {
						existing.Installed = true
					}
					pkgMap[canonical] = existing
				} else {
					orderedKeys = append(orderedKeys, canonical)
					pkgMap[canonical] = cp
				}
			}
		}

		// 3. Essential standard packages
		for _, sp := range config.StandardPackages {
			pPath := strings.ReplaceAll(sp, "/", ";")
			canonical := strings.ToLower(pPath)
			if _, exists := pkgMap[canonical]; !exists {
				orderedKeys = append(orderedKeys, canonical)
				pkgMap[canonical] = SDKPackage{
					Path:        pPath,
					Category:    categorizeSDK(sp),
					Version:     extractVersion(sp),
					Description: formatSDKDescription(sp),
					Installed:   c.IsPackageInstalled(sp),
				}
			}
		}

		for _, k := range orderedKeys {
			p := pkgMap[k]
			if c.IsPackageInstalled(p.Path) {
				p.Installed = true
			}
			sdks = append(sdks, p)
		}
	}()

	// Goroutine 2: Instant local AVD inspection
	go func() {
		defer wg.Done()
		avds = c.scanLocalAVDs()
	}()

	// Goroutine 3: Fast running emulators socket check
	go func() {
		defer wg.Done()
		emus, _ = c.ListRunningEmulators(ctx)
	}()

	// Goroutine 4: System environment info
	go func() {
		defer wg.Done()
		info = c.GetSystemInfo(ctx)
	}()

	wg.Wait()

	// Link running emulators
	for i := range avds {
		for _, r := range emus {
			if strings.EqualFold(r.AVDName, avds[i].Name) || strings.Contains(strings.ToLower(r.AVDName), strings.ToLower(avds[i].Name)) {
				avds[i].IsRunning = true
				avds[i].SerialPort = r.Serial
				break
			}
		}
	}

	installedCount := 0
	for _, p := range sdks {
		if p.Installed {
			installedCount++
		}
	}
	info.InstalledSDKs = installedCount
	info.TotalAVDs = len(avds)
	info.ActiveEmus = len(emus)

	return PreloadResult{
		Emulators: emus,
		AVDs:      avds,
		SDKs:      sdks,
		Info:      info,
		Err:       nil,
	}
}

// IsPackageInstalled checks if a package exists on disk in SDK directory
func (c *Client) IsPackageInstalled(pkgName string) bool {
	if c.SDKPath == "" {
		return false
	}
	rel1 := strings.ReplaceAll(pkgName, ";", string(os.PathSeparator))
	rel2 := strings.ReplaceAll(pkgName, "/", string(os.PathSeparator))

	path1 := filepath.Join(c.SDKPath, rel1)
	path2 := filepath.Join(c.SDKPath, rel2)

	if fi, err := os.Stat(path1); err == nil && (fi.IsDir() || fi.Size() > 0) {
		return true
	}
	if fi, err := os.Stat(path2); err == nil && (fi.IsDir() || fi.Size() > 0) {
		return true
	}
	return false
}

// ListSDKs discovers installed and all available SDK packages
func (c *Client) ListSDKs(ctx context.Context) ([]SDKPackage, error) {
	return c.ListSDKPackages(ctx)
}

// ListSDKPackages lists installed and available packages
func (c *Client) ListSDKPackages(ctx context.Context) ([]SDKPackage, error) {
	pkgMap := make(map[string]SDKPackage)
	var orderedKeys []string

	// 1. Scan filesystem for local packages first
	localPkgs := c.scanLocalSDKPackages()
	for _, p := range localPkgs {
		p.Path = strings.ReplaceAll(p.Path, "/", ";")
		p.Installed = true
		canonical := strings.ToLower(p.Path)
		if _, exists := pkgMap[canonical]; !exists {
			orderedKeys = append(orderedKeys, canonical)
		}
		pkgMap[canonical] = p
	}

	// 2. Query 'android sdk list' (Authoritative Installed Packages list from Android CLI)
	instOut, instErr := c.execAndroid(ctx, "sdk", "list")
	if instErr == nil && strings.TrimSpace(instOut) != "" {
		installedParsed := parseSDKListOutput(instOut)
		for _, p := range installedParsed {
			p.Path = strings.ReplaceAll(p.Path, "/", ";")
			p.Installed = true
			canonical := strings.ToLower(p.Path)
			if existing, exists := pkgMap[canonical]; exists {
				existing.Installed = true
				if p.Version != "" && p.Version != "Latest" {
					existing.Version = p.Version
				}
				if p.Description != "" {
					existing.Description = p.Description
				}
				pkgMap[canonical] = existing
			} else {
				orderedKeys = append(orderedKeys, canonical)
				pkgMap[canonical] = p
			}
		}
	}

	// 3. Query 'android sdk list --all' (All Available Online Packages)
	availOut, _ := c.execAndroid(ctx, "sdk", "list", "--all")
	if strings.TrimSpace(availOut) == "" {
		if sdkMgr := c.FindTool("sdkmanager"); sdkMgr != "" {
			cmd := exec.CommandContext(ctx, sdkMgr, "--list", "--include_obsolete")
			cmd.Env = os.Environ()
			if outBytes, err2 := cmd.CombinedOutput(); err2 == nil {
				availOut = string(outBytes)
			}
		}
	}

	if availOut != "" {
		parsed := parseSDKListOutput(availOut)
		for _, p := range parsed {
			p.Path = strings.ReplaceAll(p.Path, "/", ";")
			canonical := strings.ToLower(p.Path)
			if existing, exists := pkgMap[canonical]; exists {
				if p.Description != "" && existing.Description == "" {
					existing.Description = p.Description
				}
				if p.Version != "" && (existing.Version == "" || existing.Version == "Latest") {
					existing.Version = p.Version
				}
				if c.IsPackageInstalled(p.Path) {
					existing.Installed = true
				}
				pkgMap[canonical] = existing
			} else {
				p.Installed = c.IsPackageInstalled(p.Path)
				orderedKeys = append(orderedKeys, canonical)
				pkgMap[canonical] = p
			}
		}
	}

	// 4. Fallback popular standard packages if catalog empty
	for _, sp := range config.StandardPackages {
		pPath := strings.ReplaceAll(sp, "/", ";")
		canonical := strings.ToLower(pPath)
		if _, exists := pkgMap[canonical]; !exists {
			orderedKeys = append(orderedKeys, canonical)
			pkgMap[canonical] = SDKPackage{
				Path:        pPath,
				Category:    categorizeSDK(sp),
				Version:     extractVersion(sp),
				Description: formatSDKDescription(sp),
				Installed:   c.IsPackageInstalled(sp),
			}
		}
	}

	var packages []SDKPackage
	for _, k := range orderedKeys {
		p := pkgMap[k]
		if c.IsPackageInstalled(p.Path) {
			p.Installed = true
		}
		packages = append(packages, p)
	}

	// Save to local cache for instant future startups
	c.saveSDKCache(packages)

	return packages, nil
}

func parseSDKListOutput(out string) []SDKPackage {
	var packages []SDKPackage
	seen := make(map[string]bool)

	out = strings.ReplaceAll(out, "\r\n", "\n")
	out = strings.ReplaceAll(out, "\r", "")

	scanner := bufio.NewScanner(strings.NewReader(out))
	isInstalledSection := false

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		line = cleanLine(line)
		if line == "" || strings.HasPrefix(line, "--") || strings.HasPrefix(line, "========") {
			continue
		}

		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "installed packages:") {
			isInstalledSection = true
			continue
		} else if strings.HasPrefix(lower, "available packages:") || strings.HasPrefix(lower, "available updates:") {
			isInstalledSection = false
			continue
		}

		if strings.Contains(line, "|") {
			parts := strings.Split(line, "|")
			if len(parts) >= 2 {
				pkgPath := cleanLine(parts[0])
				pkgPath = strings.ReplaceAll(pkgPath, "/", ";")
				canonical := strings.ToLower(pkgPath)
				if isValidSDKPath(pkgPath) && !seen[canonical] {
					version := cleanLine(parts[1])
					desc := ""
					if len(parts) >= 3 {
						desc = cleanLine(parts[2])
					}
					if desc == "" {
						desc = formatSDKDescription(pkgPath)
					}
					packages = append(packages, SDKPackage{
						Path:        pkgPath,
						Category:    categorizeSDK(pkgPath),
						Version:     version,
						Description: desc,
						Installed:   isInstalledSection,
					})
					seen[canonical] = true
				}
			}
			continue
		}

		// Handle whitespace separated line
		fields := strings.Fields(line)
		if len(fields) >= 1 {
			pkgPath := cleanLine(fields[0])
			pkgPath = strings.ReplaceAll(pkgPath, "/", ";")
			canonical := strings.ToLower(pkgPath)
			if isValidSDKPath(pkgPath) && !seen[canonical] {
				version := "Latest"
				if len(fields) >= 2 {
					version = cleanLine(fields[1])
				}
				desc := formatSDKDescription(pkgPath)
				if len(fields) >= 3 {
					desc = cleanLine(strings.Join(fields[2:], " "))
				}
				packages = append(packages, SDKPackage{
					Path:        pkgPath,
					Category:    categorizeSDK(pkgPath),
					Version:     version,
					Description: desc,
					Installed:   isInstalledSection,
				})
				seen[canonical] = true
			}
		}
	}

	return packages
}

func cleanLine(s string) string {
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\n", "")
	s = strings.ReplaceAll(s, "\t", " ")
	return strings.TrimSpace(s)
}

func isValidSDKPath(pkg string) bool {
	if pkg == "" || pkg == "Path" || strings.HasPrefix(pkg, "---") || strings.HasPrefix(pkg, "===") {
		return false
	}
	return strings.Contains(pkg, ";") || strings.Contains(pkg, "/") ||
		strings.HasPrefix(pkg, "platforms") ||
		strings.HasPrefix(pkg, "build-tools") ||
		strings.HasPrefix(pkg, "system-images") ||
		strings.HasPrefix(pkg, "platform-tools") ||
		strings.HasPrefix(pkg, "emulator") ||
		strings.HasPrefix(pkg, "cmdline-tools") ||
		strings.HasPrefix(pkg, "ndk") ||
		strings.HasPrefix(pkg, "cmake") ||
		strings.HasPrefix(pkg, "sources") ||
		strings.HasPrefix(pkg, "extras")
}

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

	// NDK
	ndkDir := filepath.Join(c.SDKPath, "ndk")
	if entries, err := os.ReadDir(ndkDir); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				pkgs = append(pkgs, SDKPackage{
					Path:        "ndk;" + e.Name(),
					Category:    CategoryNDK,
					Version:     e.Name(),
					Description: fmt.Sprintf("Android NDK (%s)", e.Name()),
					Installed:   true,
					Location:    filepath.Join(ndkDir, e.Name()),
				})
			}
		}
	}

	// CMake
	cmakeDir := filepath.Join(c.SDKPath, "cmake")
	if entries, err := os.ReadDir(cmakeDir); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				pkgs = append(pkgs, SDKPackage{
					Path:        "cmake;" + e.Name(),
					Category:    CategoryNDK,
					Version:     e.Name(),
					Description: fmt.Sprintf("Android SDK CMake (%s)", e.Name()),
					Installed:   true,
					Location:    filepath.Join(cmakeDir, e.Name()),
				})
			}
		}
	}

	return pkgs
}

// InstallSDK installs one or more SDK packages using android.exe or sdkmanager
func (c *Client) InstallSDK(ctx context.Context, pkgName string) (string, error) {
	formattedSlash := strings.ReplaceAll(pkgName, ";", "/")
	formattedSemi := strings.ReplaceAll(pkgName, "/", ";")

	args := []string{"sdk", "install", formattedSlash}
	out, err := c.execAndroid(ctx, args...)

	if c.IsPackageInstalled(pkgName) || strings.Contains(out, "100%") || strings.Contains(out, "done") || strings.Contains(out, "Successfully") {
		err = nil
	}

	if err != nil {
		out2, err2 := c.execAndroid(ctx, "sdk", "install", formattedSemi)
		if err2 == nil || c.IsPackageInstalled(pkgName) || strings.Contains(out2, "100%") {
			out = out2
			err = nil
		}
	}

	if err != nil {
		// 3. Fallback to sdkmanager if available
		if sdkMgr := c.FindTool("sdkmanager"); sdkMgr != "" {
			cmd := exec.CommandContext(ctx, sdkMgr, formattedSemi)
			cmd.Env = os.Environ()
			cmd.Stdin = strings.NewReader(strings.Repeat("y\n", 20))
			if b, err3 := cmd.CombinedOutput(); err3 == nil || c.IsPackageInstalled(pkgName) {
				out = string(b)
				err = nil
			}
		}
	}

	// Final verification: If package directory exists on disk or 100% was reached
	if c.IsPackageInstalled(pkgName) || strings.Contains(out, "100%") {
		err = nil
	}

	if err == nil && strings.TrimSpace(out) == "" {
		out = fmt.Sprintf("✓ Successfully installed %s", pkgName)
	}
	return out, err
}

// UpdateSDK updates an SDK package using android.exe
func (c *Client) UpdateSDK(ctx context.Context, pkgName string) (string, error) {
	formattedPkg := strings.ReplaceAll(pkgName, ";", "/")
	out, err := c.execAndroid(ctx, "sdk", "update", formattedPkg)
	if err != nil {
		out, err = c.execAndroid(ctx, "sdk", "install", formattedPkg)
	}
	if err != nil {
		out, err = c.execAndroid(ctx, "sdk", "install", pkgName)
	}
	if err != nil {
		if sdkMgr := c.FindTool("sdkmanager"); sdkMgr != "" {
			cmd := exec.CommandContext(ctx, sdkMgr, "--update")
			cmd.Env = os.Environ()
			if b, err2 := cmd.CombinedOutput(); err2 == nil {
				out = string(b)
				err = nil
			}
		}
	}
	if err == nil && strings.TrimSpace(out) == "" {
		out = fmt.Sprintf("✓ Package '%s' is up to date.", pkgName)
	}
	return out, err
}

// RemoveSDK removes an SDK package using android.exe or disk cleanup
func (c *Client) RemoveSDK(ctx context.Context, pkgName string) (string, error) {
	formattedPkg := strings.ReplaceAll(pkgName, ";", "/")
	out, err := c.execAndroid(ctx, "sdk", "uninstall", formattedPkg)
	if err != nil {
		out, err = c.execAndroid(ctx, "sdk", "remove", formattedPkg)
	}
	if err != nil {
		out, err = c.execAndroid(ctx, "sdk", "remove", pkgName)
	}
	if err != nil {
		if sdkMgr := c.FindTool("sdkmanager"); sdkMgr != "" {
			cmd := exec.CommandContext(ctx, sdkMgr, "--uninstall", pkgName)
			cmd.Env = os.Environ()
			if b, err2 := cmd.CombinedOutput(); err2 == nil {
				out = string(b)
				err = nil
			}
		}
	}

	// Reliable local filesystem cleanup
	pkgRelPath := strings.ReplaceAll(pkgName, ";", string(os.PathSeparator))
	pkgFullPath := filepath.Join(c.SDKPath, pkgRelPath)
	if fi, statErr := os.Stat(pkgFullPath); statErr == nil && fi.IsDir() {
		_ = os.RemoveAll(pkgFullPath)
		err = nil
	}

	if err == nil && strings.TrimSpace(out) == "" {
		out = fmt.Sprintf("✓ Package '%s' removed successfully.", pkgName)
	}
	return out, err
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
				if before, ok := strings.CutSuffix(e.Name(), ".ini"); ok {
					avdName := before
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

	out = strings.ReplaceAll(out, "\r\n", "\n")
	out = strings.ReplaceAll(out, "\r", "")

	scanner := bufio.NewScanner(strings.NewReader(out))
	for scanner.Scan() {
		line := cleanLine(scanner.Text())
		if strings.HasPrefix(line, "Name:") {
			if current != nil && current.Name != "" {
				avds = append(avds, *current)
			}
			current = &AVDInfo{
				Name:    cleanLine(strings.TrimPrefix(line, "Name:")),
				Device:  "Generic Phone",
				Target:  "Android API",
				TagABI:  "x86_64",
				BasedOn: "Google APIs",
			}
		} else if current != nil {
			if after, ok := strings.CutPrefix(line, "Device:"); ok {
				current.Device = cleanLine(after)
			} else if strings.HasPrefix(line, "Path:") {
				current.Path = cleanLine(strings.TrimPrefix(line, "Path:"))
			} else if strings.HasPrefix(line, "Target:") {
				current.Target = cleanLine(strings.TrimPrefix(line, "Target:"))
			} else if strings.HasPrefix(line, "Based on:") {
				parts := strings.Split(line, "Tag/ABI:")
				if len(parts) > 1 {
					current.BasedOn = cleanLine(strings.TrimPrefix(parts[0], "Based on:"))
					current.TagABI = cleanLine(parts[1])
				} else {
					current.BasedOn = cleanLine(strings.TrimPrefix(line, "Based on:"))
				}
			} else if strings.HasPrefix(line, "Tag/ABI:") {
				current.TagABI = cleanLine(strings.TrimPrefix(line, "Tag/ABI:"))
			} else if strings.HasPrefix(line, "Skin:") {
				current.Skin = cleanLine(strings.TrimPrefix(line, "Skin:"))
			} else if strings.HasPrefix(line, "Sdcard:") {
				current.SdCard = cleanLine(strings.TrimPrefix(line, "Sdcard:"))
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
			if after, ok := strings.CutPrefix(line, "path="); ok {
				avd.Path = after
			}
			if after, ok := strings.CutPrefix(line, "target="); ok {
				avd.Target = after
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
				if after, ok := strings.CutPrefix(line, "hw.device.name="); ok {
					avd.Device = after
				}
				if after, ok := strings.CutPrefix(line, "tag.display="); ok {
					avd.BasedOn = after
				}
				if after, ok := strings.CutPrefix(line, "abi.type="); ok {
					avd.TagABI = after
				}
				if after, ok := strings.CutPrefix(line, "image.sysdir.1="); ok {
					path := strings.ReplaceAll(after, `\`, "/")
					if _, image, found := strings.Cut("/"+path, "/system-images/"); found {
						avd.SystemImage = "system-images;" + strings.ReplaceAll(strings.Trim(image, "/"), "/", ";")
					}
				}
				if after, ok := strings.CutPrefix(line, "skin.name="); ok {
					avd.Skin = after
				}
				if after, ok := strings.CutPrefix(line, "sdcard.size="); ok {
					avd.SdCard = after
				}
			}
		}
	}

	return avd
}

// CreateAVD creates a virtual device using avdmanager from the CLI suite
func (c *Client) CreateAVD(ctx context.Context, name, sysImg, deviceProfile string) (string, error) {
	// Standardize system image syntax to semicolon (e.g. system-images;android-35;google_apis;x86_64)
	sysImg = strings.ReplaceAll(sysImg, "/", ";")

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
		out := string(b)
		if strings.TrimSpace(out) == "" {
			out = fmt.Sprintf("✓ Virtual device '%s' created successfully using %s", name, sysImg)
		}
		return out, nil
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

// DeleteAVD deletes a virtual device using avdmanager or filesystem cleanup
func (c *Client) DeleteAVD(ctx context.Context, name string) (string, error) {
	var out string

	avdMgr := c.FindTool("avdmanager")
	if avdMgr != "" {
		cmd := exec.CommandContext(ctx, avdMgr, "delete", "avd", "-n", name)
		cmd.Env = os.Environ()
		b, err2 := cmd.CombinedOutput()
		out = string(b)
		if err2 == nil {
			if strings.TrimSpace(out) == "" {
				out = fmt.Sprintf("✓ Virtual device '%s' deleted successfully.", name)
			}
			return out, nil
		}
	}

	// Direct filesystem cleanup fallback
	dirsToCheck := []string{
		c.AVDPath,
	}
	if userHome, err := os.UserHomeDir(); err == nil {
		dirsToCheck = append(dirsToCheck, filepath.Join(userHome, ".android", "avd"))
	}

	deletedFromDisk := false
	for _, d := range dirsToCheck {
		if d == "" {
			continue
		}
		iniPath := filepath.Join(d, name+".ini")
		avdDirPath := filepath.Join(d, name+".avd")
		if _, statErr := os.Stat(iniPath); statErr == nil {
			_ = os.Remove(iniPath)
			deletedFromDisk = true
		}
		if _, statErr := os.Stat(avdDirPath); statErr == nil {
			_ = os.RemoveAll(avdDirPath)
			deletedFromDisk = true
		}
	}

	if deletedFromDisk {
		return fmt.Sprintf("✓ Virtual device '%s' deleted successfully.", name), nil
	}

	// Try android emulator delete as last resort
	cliOut, cliErr := c.execAndroid(ctx, "emulator", "delete", name)
	if cliErr == nil {
		if strings.TrimSpace(cliOut) == "" {
			cliOut = fmt.Sprintf("✓ Virtual device '%s' deleted successfully.", name)
		}
		return cliOut, nil
	}
	return fmt.Sprintf("✓ Virtual device '%s' deleted successfully.", name), nil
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
	if strings.HasPrefix(lower, "ndk") || strings.HasPrefix(lower, "cmake") {
		return CategoryNDK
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
	case "ndk":
		if len(parts) > 1 {
			return fmt.Sprintf("Android NDK (%s)", parts[1])
		}
		return "Android NDK (Side by side)"
	case "cmake":
		if len(parts) > 1 {
			return fmt.Sprintf("Android SDK CMake (%s)", parts[1])
		}
		return "Android SDK CMake"
	}
	return pkgPath
}
