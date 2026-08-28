package config

import (
	"os"
	"testing"
)

func TestConfigConstants(t *testing.T) {
	if EnvAndroidHome != "ANDROID_HOME" {
		t.Errorf("unexpected EnvAndroidHome: %s", EnvAndroidHome)
	}
	if EnvAndroidAvdHome != "ANDROID_AVD_HOME" {
		t.Errorf("unexpected EnvAndroidAvdHome: %s", EnvAndroidAvdHome)
	}
	if EnvAndroidSdkHome != "ANDROID_SDK_HOME" {
		t.Errorf("unexpected EnvAndroidSdkHome: %s", EnvAndroidSdkHome)
	}
	if EnvAndroidSdkRoot != "ANDROID_SDK_ROOT" {
		t.Errorf("unexpected EnvAndroidSdkRoot: %s", EnvAndroidSdkRoot)
	}

	if URLAndroidCLIWindows == "" || URLAndroidCLIDarwinArm64 == "" || URLAndroidCLILinux == "" {
		t.Errorf("download URLs must not be empty")
	}

	if len(StandardPackages) == 0 {
		t.Errorf("StandardPackages should have default essential packages")
	}

	if InitialSDKBatch <= 0 || LoadMoreBatch <= 0 {
		t.Errorf("batch constants must be positive integers")
	}

	if SmallWidthBreakpoint <= 0 || SmallHeightBreakpoint <= 0 {
		t.Errorf("responsive breakpoints must be positive integers")
	}
}

func TestSDKPackageCategories(t *testing.T) {
	categories := []SDKPackageCategory{
		CategoryPlatform,
		CategoryBuildTools,
		CategoryPlatformTools,
		CategorySystemImage,
		CategoryNDK,
		CategoryCmdlineTools,
		CategoryEmulator,
		CategoryOther,
	}

	for _, c := range categories {
		if string(c) == "" {
			t.Errorf("category string must not be empty")
		}
	}
}

func TestRecommendedPresets(t *testing.T) {
	if len(RecommendedPresets) == 0 {
		t.Fatalf("RecommendedPresets should not be empty")
	}

	expectedIDs := map[string]bool{
		"react-native":   false,
		"cpp-native":     false,
		"maui":           false,
		"flutter":        false,
		"android-native": false,
	}

	for _, p := range RecommendedPresets {
		if p.ID == "" || p.Title == "" || p.Description == "" {
			t.Errorf("preset %s missing required metadata", p.ID)
		}
		if len(p.Packages) == 0 {
			t.Errorf("preset %s should contain packages", p.ID)
		}
		if _, ok := expectedIDs[p.ID]; ok {
			expectedIDs[p.ID] = true
		}
	}

	for id, found := range expectedIDs {
		if !found {
			t.Errorf("expected preset '%s' not found in RecommendedPresets", id)
		}
	}
}

func TestCustomPresetPersistence(t *testing.T) {
	testPreset := PresetProfile{
		ID:          "test-custom-stack",
		Title:       "Test Custom Stack",
		Tag:         "Testing / CI",
		Description: "A custom test preset",
		Packages:    []string{"platforms;android-35", "emulator"},
		AVDName:     "Test_AVD",
		IsCustom:    true,
	}

	all, err := SaveNewPreset(testPreset)
	if err != nil {
		t.Fatalf("failed to save custom preset: %v", err)
	}

	found := false
	for _, p := range all {
		if p.ID == "test-custom-stack" && p.IsCustom {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected test preset in all presets")
	}

	// Test deletion
	updated, err := DeleteCustomPreset("test-custom-stack")
	if err != nil {
		t.Fatalf("failed to delete custom preset: %v", err)
	}

	for _, p := range updated {
		if p.ID == "test-custom-stack" {
			t.Errorf("custom preset was not deleted")
		}
	}
}

func TestExportImportPresets(t *testing.T) {
	tempExportFile := "test_export_presets.json"
	defer os.Remove(tempExportFile)

	// 1. Test Export
	absPath, count, err := ExportPresets(tempExportFile, true)
	if err != nil {
		t.Fatalf("failed to export presets: %v", err)
	}
	if count == 0 {
		t.Errorf("expected count > 0 on export")
	}
	if absPath == "" {
		t.Errorf("expected non-empty absolute path on export")
	}

	// 2. Test Import
	importPath, impCount, allPresets, err := ImportPresets(tempExportFile)
	if err != nil {
		t.Fatalf("failed to import presets: %v", err)
	}
	if impCount == 0 {
		t.Errorf("expected impCount > 0 on import")
	}
	if importPath == "" {
		t.Errorf("expected non-empty import path")
	}
	if len(allPresets) == 0 {
		t.Errorf("expected presets in allPresets after import")
	}
}
