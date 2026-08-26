package config

import (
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
