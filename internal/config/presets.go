package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// PresetProfile defines a recommended development stack profile.
type PresetProfile struct {
	ID            string   `json:"id"`
	Title         string   `json:"title"`
	Tag           string   `json:"tag"`
	Description   string   `json:"description"`
	Packages      []string `json:"packages"`
	AVDName       string   `json:"avd_name"`
	DeviceProfile string   `json:"device_profile"`
	SystemImage   string   `json:"system_image"`
	IsCustom      bool     `json:"is_custom,omitempty"`
}

// RecommendedPresets returns curated development profiles
// with required SDKs and emulator configurations.
var RecommendedPresets = []PresetProfile{
	{
		ID:          "react-native",
		Title:       "React Native",
		Tag:         "Mobile (JS / TS / Hermes)",
		Description: "Modern React Native 0.87 development environment with New Architecture, TurboModules, and native NDK support.",
		Packages: []string{
			"platforms;android-36",
			"platforms;android-35",
			"build-tools;36.0.0",
			"platform-tools",
			"cmdline-tools;latest",
			"emulator",
			"system-images;android-36;google_apis;x86_64",
			"ndk;27.3.13750724",
			"cmake;3.22.1",
		},
		AVDName:       "Pixel_8_ReactNative_API36",
		DeviceProfile: "pixel_8",
		SystemImage:   "system-images;android-36;google_apis;x86_64",
	},
	{
		ID:          "cpp-native",
		Title:       "C++ Native (NDK & CMake)",
		Tag:         "Gaming, JNI & Native Libs",
		Description: "Modern Android native toolchain with stable NDK r29, CMake, and native development support for high-performance applications.",
		Packages: []string{
			"platforms;android-36",
			"platforms;android-35",
			"build-tools;36.0.0",
			"platform-tools",
			"cmdline-tools;latest",
			"emulator",
			"system-images;android-36;google_apis;x86_64",
			"ndk;29.0.14206865",
			"cmake;3.22.1",
		},
		AVDName:       "Pixel_8_Pro_Native_API36",
		DeviceProfile: "pixel_8_pro",
		SystemImage:   "system-images;android-36;google_apis;x86_64",
	},

	{
		ID:          "maui",
		Title:       ".NET MAUI",
		Tag:         "C# / .NET 10",
		Description: "Modern .NET MAUI Android environment targeting Android 16 with API 36 and JDK 21 support.",
		Packages: []string{
			"platforms;android-36",
			"platforms;android-35",
			"build-tools;36.0.0",
			"platform-tools",
			"cmdline-tools;latest",
			"emulator",
			"system-images;android-36;google_apis;x86_64",
		},
		AVDName:       "Pixel_7_MAUI_API36",
		DeviceProfile: "pixel_7",
		SystemImage:   "system-images;android-36;google_apis;x86_64",
	},

	{
		ID:          "flutter",
		Title:       "Flutter (Dart)",
		Tag:         "Cross-Platform UI",
		Description: "Modern Flutter Android environment using Android 16 SDK and Google APIs emulator support.",
		Packages: []string{
			"platforms;android-36",
			"platforms;android-35",
			"build-tools;36.0.0",
			"platform-tools",
			"cmdline-tools;latest",
			"emulator",
			"system-images;android-36;google_apis;x86_64",
		},
		AVDName:       "Pixel_8_Flutter_API36",
		DeviceProfile: "pixel_8",
		SystemImage:   "system-images;android-36;google_apis;x86_64",
	},

	{
		ID:          "android-native",
		Title:       "Android Native (Kotlin & Compose)",
		Tag:         "Kotlin / Java / Jetpack Compose",
		Description: "Latest Android native development stack targeting Android 16 and API 37 for next-generation SDK testing.",
		Packages: []string{
			"platforms;android-37",
			"platforms;android-36",
			"platforms;android-35",
			"build-tools;36.0.0",
			"platform-tools",
			"cmdline-tools;latest",
			"emulator",
			"system-images;android-37;google_apis;x86_64",
		},
		AVDName:       "Pixel_8_Native_API37",
		DeviceProfile: "pixel_8",
		SystemImage:   "system-images;android-37;google_apis;x86_64",
	},
}

// GetCustomPresetsFilePath returns path to local custom presets file
func GetCustomPresetsFilePath() string {
	if home, err := os.UserHomeDir(); err == nil {
		androidDir := filepath.Join(home, ".android")
		_ = os.MkdirAll(androidDir, 0755)
		return filepath.Join(androidDir, "androidctl_presets.json")
	}
	return ".androidctl_presets.json"
}

// LoadCustomPresets reads user custom presets from disk
func LoadCustomPresets() []PresetProfile {
	path := GetCustomPresetsFilePath()
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var custom []PresetProfile
	if err := json.Unmarshal(data, &custom); err != nil {
		return nil
	}
	for i := range custom {
		custom[i].IsCustom = true
	}
	return custom
}

// SaveCustomPresets writes user custom presets to disk
func SaveCustomPresets(custom []PresetProfile) error {
	path := GetCustomPresetsFilePath()
	data, err := json.MarshalIndent(custom, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// LoadAllPresets returns all presets (built-in recommended + user custom presets)
func LoadAllPresets() []PresetProfile {
	var all []PresetProfile
	all = append(all, RecommendedPresets...)
	custom := LoadCustomPresets()
	all = append(all, custom...)
	return all
}

// SaveNewPreset adds and persists a new custom preset
func SaveNewPreset(p PresetProfile) ([]PresetProfile, error) {
	p.IsCustom = true
	if p.ID == "" {
		p.ID = "custom-" + strings.ToLower(strings.ReplaceAll(p.Title, " ", "-"))
	}
	custom := LoadCustomPresets()
	// Replace if ID already exists, otherwise append
	found := false
	for i, cp := range custom {
		if cp.ID == p.ID {
			custom[i] = p
			found = true
			break
		}
	}
	if !found {
		custom = append(custom, p)
	}

	if err := SaveCustomPresets(custom); err != nil {
		return nil, err
	}
	return LoadAllPresets(), nil
}

// DeleteCustomPreset deletes a custom preset by ID
func DeleteCustomPreset(id string) ([]PresetProfile, error) {
	custom := LoadCustomPresets()
	var updated []PresetProfile
	for _, cp := range custom {
		if cp.ID != id {
			updated = append(updated, cp)
		}
	}
	if err := SaveCustomPresets(updated); err != nil {
		return nil, err
	}
	return LoadAllPresets(), nil
}

// ExportPresets exports presets to the specified file path and returns (absPath, count, error)
func ExportPresets(targetPath string, includeBuiltin bool) (string, int, error) {
	if strings.TrimSpace(targetPath) == "" {
		targetPath = "androidctl_presets_export.json"
	}
	absPath, err := filepath.Abs(targetPath)
	if err != nil {
		absPath = targetPath
	}

	var presetsToExport []PresetProfile
	if includeBuiltin {
		presetsToExport = LoadAllPresets()
	} else {
		presetsToExport = LoadCustomPresets()
	}

	if len(presetsToExport) == 0 {
		presetsToExport = LoadAllPresets()
	}

	if dir := filepath.Dir(absPath); dir != "" {
		_ = os.MkdirAll(dir, 0755)
	}

	data, err := json.MarshalIndent(presetsToExport, "", "  ")
	if err != nil {
		return absPath, 0, err
	}

	if err := os.WriteFile(absPath, data, 0644); err != nil {
		return absPath, 0, err
	}

	return absPath, len(presetsToExport), nil
}

// ImportPresets imports presets from a JSON file and returns (absPath, count, updatedAll, error)
func ImportPresets(sourcePath string) (string, int, []PresetProfile, error) {
	absPath, err := filepath.Abs(sourcePath)
	if err != nil {
		absPath = sourcePath
	}

	data, err := os.ReadFile(absPath)
	if err != nil {
		return absPath, 0, nil, err
	}

	var imported []PresetProfile
	// Try parsing as array
	if err := json.Unmarshal(data, &imported); err != nil {
		// Try parsing as single object
		var single PresetProfile
		if err2 := json.Unmarshal(data, &single); err2 != nil {
			return absPath, 0, nil, fmt.Errorf("invalid JSON preset format: %v", err)
		}
		imported = []PresetProfile{single}
	}

	if len(imported) == 0 {
		return absPath, 0, LoadAllPresets(), fmt.Errorf("no presets found in %s", absPath)
	}

	custom := LoadCustomPresets()
	count := 0

	for _, p := range imported {
		if strings.TrimSpace(p.Title) == "" {
			continue
		}
		p.IsCustom = true
		if p.ID == "" {
			p.ID = "custom-" + strings.ToLower(strings.ReplaceAll(p.Title, " ", "-"))
		}

		found := false
		for i, cp := range custom {
			if cp.ID == p.ID || cp.Title == p.Title {
				custom[i] = p
				found = true
				break
			}
		}
		if !found {
			custom = append(custom, p)
		}
		count++
	}

	if err := SaveCustomPresets(custom); err != nil {
		return absPath, 0, nil, err
	}

	return absPath, count, LoadAllPresets(), nil
}
