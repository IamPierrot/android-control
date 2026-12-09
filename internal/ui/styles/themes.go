package styles

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/iampierrot/androidctl/internal/config"
)

type palette struct {
	background, text        lipgloss.Color
	primary, muted, border  lipgloss.AdaptiveColor
	accent, success, danger lipgloss.AdaptiveColor
}

var themes = map[config.Theme]palette{
	config.ThemeCatppuccin: {
		background: "#1e1e2e", text: "#cdd6f4",
		primary: lipgloss.AdaptiveColor{Light: "#1e66f5", Dark: "#cba6f7"},
		muted:   lipgloss.AdaptiveColor{Light: "#575a6e", Dark: "#a6adc8"},
		border:  lipgloss.AdaptiveColor{Light: "#8c8fa1", Dark: "#6c7086"},
		accent:  lipgloss.AdaptiveColor{Light: "#15637b", Dark: "#89dceb"},
		success: lipgloss.AdaptiveColor{Light: "#35751f", Dark: "#a6e3a1"},
		danger:  lipgloss.AdaptiveColor{Light: "#d20f39", Dark: "#f38ba8"},
	},
	config.ThemeDark: {
		background: "#111318", text: "#e6e8ee",
		primary: lipgloss.AdaptiveColor{Light: "#805023", Dark: "#eab77f"},
		muted:   lipgloss.AdaptiveColor{Light: "#535864", Dark: "#a1a7b5"},
		border:  lipgloss.AdaptiveColor{Light: "#7f8491", Dark: "#535a67"},
		accent:  lipgloss.AdaptiveColor{Light: "#29656c", Dark: "#8bced3"},
		success: lipgloss.AdaptiveColor{Light: "#2a6b46", Dark: "#94ccab"},
		danger:  lipgloss.AdaptiveColor{Light: "#aa3444", Dark: "#ff9f9f"},
	},
	config.ThemeLight: {
		background: "#f5f7fb", text: "#242b37",
		primary: lipgloss.AdaptiveColor{Light: "#2653a9", Dark: "#8fb6ff"},
		muted:   lipgloss.AdaptiveColor{Light: "#535d70", Dark: "#aab5c8"},
		border:  lipgloss.AdaptiveColor{Light: "#7b879d", Dark: "#646f85"},
		accent:  lipgloss.AdaptiveColor{Light: "#7046a0", Dark: "#d0adfb"},
		success: lipgloss.AdaptiveColor{Light: "#1d6851", Dark: "#83d8b4"},
		danger:  lipgloss.AdaptiveColor{Light: "#ad2c53", Dark: "#fa9cb8"},
	},
}
