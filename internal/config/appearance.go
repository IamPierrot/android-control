package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Theme string

const (
	ThemeCatppuccin Theme = "Catppuccin"
	ThemeDark       Theme = "Dark"
	ThemeLight      Theme = "Light"
)

type Appearance struct {
	Theme              Theme `json:"theme"`
	TerminalBackground bool  `json:"terminal_background"`
}

func DefaultAppearance() Appearance {
	return Appearance{Theme: ThemeCatppuccin, TerminalBackground: true}
}

func LoadAppearance() Appearance {
	appearance := DefaultAppearance()
	root, err := os.UserConfigDir()
	if err != nil {
		return appearance
	}
	data, err := os.ReadFile(filepath.Join(root, "androidctl", "appearance.json"))
	if err != nil {
		return appearance
	}
	if err := json.Unmarshal(data, &appearance); err != nil {
		return DefaultAppearance()
	}
	switch appearance.Theme {
	case ThemeCatppuccin, ThemeDark, ThemeLight:
	default:
		appearance.Theme = ThemeCatppuccin
	}
	return appearance
}

func (a Appearance) Save() error {
	root, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(root, "androidctl")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".appearance-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	writeErr := json.NewEncoder(file).Encode(a)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), filepath.Join(dir, "appearance.json"))
}
