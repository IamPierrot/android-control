package app

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/iampierrot/androidctl/internal/android"
	"github.com/iampierrot/androidctl/internal/config"
	"github.com/iampierrot/androidctl/internal/ui/styles"
	"github.com/iampierrot/androidctl/internal/wizard"
)

// Run starts androidctl, verifying the environment and launching the wizard if needed
func Run() error {
	appearance := config.LoadAppearance()
	styles.ApplyAppearance(appearance)

	// 1. Startup Check: verify ANDROID_HOME and Android CLI
	envCfg, isReady := android.CheckCurrentEnv()

	var sdkPath string

	if !isReady {
		// Launch interactive setup wizard
		cfg, err := wizard.RunWizard()
		if err != nil {
			return fmt.Errorf("setup wizard error: %w", err)
		}
		sdkPath = cfg.InstallPath
	} else {
		sdkPath = envCfg.InstallPath
		// Ensure process env has all paths
		_ = android.ApplyEnvironment(sdkPath, false)
	}

	// 2. Launch Main TUI Dashboard
	m := NewModel(sdkPath, appearance)

	p := tea.NewProgram(
		m,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	_, err := p.Run()
	return err
}
