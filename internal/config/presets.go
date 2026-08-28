package config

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
