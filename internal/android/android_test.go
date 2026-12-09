package android

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestAVDSystemImagePackage(t *testing.T) {
	dir := t.TempDir()
	ini := filepath.Join(dir, "Test.ini")
	if err := os.WriteFile(ini, []byte("path="+dir), 0600); err != nil {
		t.Fatal(err)
	}
	config := `image.sysdir.1=system-images\android-35\google_apis\x86_64\`
	if err := os.WriteFile(filepath.Join(dir, "config.ini"), []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	device := (&Client{}).parseAVDConfigFile(ini, "Test")
	if want := "system-images;android-35;google_apis;x86_64"; device.SystemImage != want {
		t.Fatalf("system image = %q, want %q", device.SystemImage, want)
	}
}

func TestDetectOS(t *testing.T) {
	osInfo := DetectOS()
	if osInfo.OS != runtime.GOOS {
		t.Errorf("expected OS %s, got %s", runtime.GOOS, osInfo.OS)
	}

	if runtime.GOOS == "windows" {
		if osInfo.BinaryName != "android.exe" {
			t.Errorf("expected android.exe on windows, got %s", osInfo.BinaryName)
		}
		if !strings.Contains(osInfo.DownloadURL, "windows") {
			t.Errorf("expected windows download URL, got %s", osInfo.DownloadURL)
		}
	} else {
		if osInfo.BinaryName != "android" {
			t.Errorf("expected android on unix, got %s", osInfo.BinaryName)
		}
	}
}

func TestGetDefaultInstallPath(t *testing.T) {
	path := GetDefaultInstallPath()
	if path == "" {
		t.Errorf("expected non-empty default install path")
	}
	if !strings.Contains(strings.ToLower(path), "android") {
		t.Errorf("expected install path to contain 'android', got %s", path)
	}
}

func TestCategorizeSDK(t *testing.T) {
	tests := []struct {
		pkg      string
		expected SDKPackageCategory
	}{
		{"platforms;android-34", CategoryPlatform},
		{"platforms;android-35", CategoryPlatform},
		{"build-tools;34.0.0", CategoryBuildTools},
		{"platform-tools", CategoryPlatformTools},
		{"emulator", CategoryEmulator},
		{"system-images;android-34;google_apis;x86_64", CategorySystemImage},
		{"cmdline-tools;latest", CategoryCmdlineTools},
		{"ndk;26.1.10909125", CategoryNDK},
		{"cmake;3.22.1", CategoryNDK},
	}

	for _, tt := range tests {
		t.Run(tt.pkg, func(t *testing.T) {
			cat := categorizeSDK(tt.pkg)
			if cat != tt.expected {
				t.Errorf("expected %s for %s, got %s", tt.expected, tt.pkg, cat)
			}
		})
	}
}

func TestExtractVersion(t *testing.T) {
	v := extractVersion("platforms;android-34")
	if v != "android-34" {
		t.Errorf("expected android-34, got %s", v)
	}

	v2 := extractVersion("build-tools;35.0.0")
	if v2 != "35.0.0" {
		t.Errorf("expected 35.0.0, got %s", v2)
	}
}

func TestParseAvdManagerListOutput(t *testing.T) {
	sampleOutput := `Available Android Virtual Devices:
    Name: Pixel_7_API_34
  Device: pixel_7 (Google)
    Path: C:\Users\user\.android\avd\Pixel_7_API_34.avd
  Target: Google APIs (Google Inc.)
          Based on: Android 14.0 (UpsideDownCake) Tag/ABI: google_apis/x86_64
    Skin: 1080 x 2400
  Sdcard: 512M
---------
    Name: Pixel_8_API_35
  Device: pixel_8 (Google)
    Path: C:\Users\user\.android\avd\Pixel_8_API_35.avd
  Target: Google Play (Google Inc.)
          Based on: Android 15.0 Tag/ABI: google_apis/arm64-v8a
    Skin: 1080 x 2400
  Sdcard: 1024M
`
	avds := parseAvdManagerListOutput(sampleOutput)
	if len(avds) != 2 {
		t.Fatalf("expected 2 AVDs, got %d", len(avds))
	}

	if avds[0].Name != "Pixel_7_API_34" {
		t.Errorf("expected name Pixel_7_API_34, got %s", avds[0].Name)
	}
	if avds[0].Device != "pixel_7 (Google)" {
		t.Errorf("expected device pixel_7 (Google), got %s", avds[0].Device)
	}
	if avds[0].TagABI != "google_apis/x86_64" {
		t.Errorf("expected tag/abi google_apis/x86_64, got %s", avds[0].TagABI)
	}

	if avds[1].Name != "Pixel_8_API_35" {
		t.Errorf("expected name Pixel_8_API_35, got %s", avds[1].Name)
	}
	if avds[1].TagABI != "google_apis/arm64-v8a" {
		t.Errorf("expected tag/abi google_apis/arm64-v8a, got %s", avds[1].TagABI)
	}
}

func TestParseSDKListOutput(t *testing.T) {
	sampleOutput := `Installed packages:
Path               | Version | Description
-------            | ------- | -------
build-tools;34.0.0 | 34.0.0  | Android SDK Build-Tools 34
platforms;android-34| 1      | Android SDK Platform 34

Available Packages:
Path                                      | Version | Description
-------                                   | ------- | -------
build-tools;35.0.0                        | 35.0.0  | Android SDK Build-Tools 35
platforms;android-35                      | 1       | Android SDK Platform 35
system-images;android-35;google_apis;x86_64| 1      | Google APIs Intel x86_64 Atom System Image
`
	pkgs := parseSDKListOutput(sampleOutput)
	if len(pkgs) < 5 {
		t.Fatalf("expected at least 5 packages, got %d", len(pkgs))
	}

	if pkgs[0].Path != "build-tools;34.0.0" || !pkgs[0].Installed {
		t.Errorf("expected installed build-tools;34.0.0, got %+v", pkgs[0])
	}
	if pkgs[1].Path != "platforms;android-34" || !pkgs[1].Installed {
		t.Errorf("expected installed platforms;android-34, got %+v", pkgs[1])
	}
	if pkgs[2].Path != "build-tools;35.0.0" || pkgs[2].Installed {
		t.Errorf("expected available build-tools;35.0.0, got %+v", pkgs[2])
	}
	if pkgs[3].Path != "platforms;android-35" || pkgs[3].Installed {
		t.Errorf("expected available platforms;android-35, got %+v", pkgs[3])
	}
}
