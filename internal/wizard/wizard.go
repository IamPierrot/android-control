package wizard

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/iampierrot/androidctl/internal/android"
	"github.com/iampierrot/androidctl/internal/config"
	"github.com/iampierrot/androidctl/internal/ui/styles"
)

// WizardStep re-exports stage identifier from config
type WizardStep = config.WizardStep

const (
	StepWelcome     = config.StepWelcome
	StepPathInput   = config.StepPathInput
	StepScopeSelect = config.StepScopeSelect
	StepDownloading = config.StepDownloading
	StepComplete    = config.StepComplete
)

// ProgressMsg carries download progress information
type ProgressMsg struct {
	Downloaded int64
	Total      int64
	Percent    float64
	Speed      string
}

// DownloadDoneMsg signals that the binary download is finished
type DownloadDoneMsg struct {
	BinaryPath string
	Err        error
}

// Model represents the Bubbletea model for setup wizard
type Model struct {
	width       int
	height      int
	step        WizardStep
	osInfo      android.OSInfo
	currentEnv  android.EnvConfig
	pathInput   textinput.Model
	isGlobal    bool
	progress    progress.Model
	spinner     spinner.Model
	downloading bool
	statusMsg   string
	err         error
	finished    bool
	result      android.EnvConfig
}

// New creates and initializes a new setup Wizard model
func New() Model {
	osInfo := android.DetectOS()
	currentEnv, _ := android.CheckCurrentEnv()

	ti := textinput.New()
	ti.Placeholder = android.GetDefaultInstallPath()
	ti.SetValue(android.GetDefaultInstallPath())
	ti.Focus()
	ti.CharLimit = 256
	ti.Width = 50

	prog := progress.New(
		progress.WithDefaultGradient(),
		progress.WithWidth(48),
	)

	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(styles.ColorSecondary)

	return Model{
		step:       StepWelcome,
		osInfo:     osInfo,
		currentEnv: currentEnv,
		pathInput:  ti,
		progress:   prog,
		spinner:    sp,
		isGlobal:   false,
	}
}

// Init starts the wizard
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		textinput.Blink,
		m.spinner.Tick,
	)
}

// Update handles events for the wizard
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.progress.Width = msg.Width - 16
		if m.progress.Width > 55 {
			m.progress.Width = 55
		}

	case ProgressMsg:
		cmd := m.progress.SetPercent(msg.Percent / 100.0)
		m.statusMsg = fmt.Sprintf("Downloading %s: %.1f MB / %.1f MB (%s)",
			m.osInfo.BinaryName,
			float64(msg.Downloaded)/(1024*1024),
			float64(msg.Total)/(1024*1024),
			msg.Speed,
		)
		return m, cmd

	case DownloadDoneMsg:
		m.downloading = false
		if msg.Err != nil {
			m.err = msg.Err
			m.statusMsg = fmt.Sprintf("Download failed: %v", msg.Err)
			return m, nil
		}
		m.result.AndroidCliPath = msg.BinaryPath
		m.result.IsConfigured = true
		m.step = StepComplete
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case progress.FrameMsg:
		progressModel, cmd := m.progress.Update(msg)
		m.progress = progressModel.(progress.Model)
		return m, cmd

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit

		case "q":
			if m.step != StepPathInput {
				return m, tea.Quit
			}

		case "enter":
			switch m.step {
			case StepWelcome:
				m.step = StepPathInput
				m.pathInput.Focus()
				return m, textinput.Blink

			case StepPathInput:
				if strings.TrimSpace(m.pathInput.Value()) == "" {
					m.pathInput.SetValue(android.GetDefaultInstallPath())
				}
				m.step = StepScopeSelect
				return m, nil

			case StepScopeSelect:
				m.step = StepDownloading
				m.downloading = true
				m.statusMsg = "Applying environment variables and preparing download..."
				return m, tea.Batch(
					m.spinner.Tick,
					m.startSetupAndDownloadCmd(),
				)

			case StepComplete:
				m.finished = true
				return m, tea.Quit
			}

		case "1":
			if m.step == StepScopeSelect {
				m.isGlobal = false
			}

		case "2":
			if m.step == StepScopeSelect {
				m.isGlobal = true
			}

		case "up", "down", "tab", "shift+tab":
			if m.step == StepScopeSelect {
				m.isGlobal = !m.isGlobal
			}

		case "esc":
			switch m.step {
			case StepPathInput:
				m.step = StepWelcome
			case StepScopeSelect:
				m.step = StepPathInput
				m.pathInput.Focus()
			}
		}
	}

	if m.step == StepPathInput {
		var cmd tea.Cmd
		m.pathInput, cmd = m.pathInput.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m Model) startSetupAndDownloadCmd() tea.Cmd {
	return func() tea.Msg {
		sdkPath := strings.TrimSpace(m.pathInput.Value())
		if sdkPath == "" {
			sdkPath = android.GetDefaultInstallPath()
		}

		// 1. Set environment variables
		if err := android.ApplyEnvironment(sdkPath, m.isGlobal); err != nil {
			return DownloadDoneMsg{Err: fmt.Errorf("failed to configure environment: %w", err)}
		}

		// 2. Download Android CLI
		ctx := context.Background()
		binPath, err := android.DownloadAndroidCLI(ctx, sdkPath, func(dl, total int64, pct float64, spd string) {
		})
		if err != nil {
			return DownloadDoneMsg{Err: err}
		}

		return DownloadDoneMsg{
			BinaryPath: binPath,
		}
	}
}

// View renders the wizard interface
func (m Model) View() string {
	var content string

	banner := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#11111b")).
		Background(styles.ColorSecondary).
		Padding(0, 2).
		Render("🤖 androidctl - Android CLI & SDK Setup Wizard")

	switch m.step {
	case StepWelcome:
		content = m.viewWelcome()
	case StepPathInput:
		content = m.viewPathInput()
	case StepScopeSelect:
		content = m.viewScopeSelect()
	case StepDownloading:
		content = m.viewDownloading()
	case StepComplete:
		content = m.viewComplete()
	}

	frame := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorPrimary).
		Padding(1, 2).
		Width(68).
		Render(content)

	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		lipgloss.JoinVertical(lipgloss.Center, banner, "", frame),
	)
}

func (m Model) viewWelcome() string {
	osBadge := styles.BadgeInfo.Render("OS: " + m.osInfo.DisplayName)
	envBadge := styles.BadgeDanger.Render("ANDROID_HOME: Not Set")
	if m.currentEnv.AndroidHome != "" {
		envBadge = styles.BadgeSuccess.Render("ANDROID_HOME: " + m.currentEnv.AndroidHome)
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		styles.TitleStyle.Render("Welcome to androidctl!"),
		styles.SubtitleStyle.Render("Streamlined Terminal UI for Android SDK, AVDs & Emulators"),
		"",
		"Environment Status:",
		"  • "+osBadge,
		"  • "+envBadge,
		"",
		styles.TextStyle.Render("Before opening the dashboard, androidctl will configure the required"),
		styles.TextStyle.Render("Android environment variables and fetch the official Android CLI."),
		"",
		styles.DescStyle.Render("Download Source: ")+styles.KeyStyle.Render(m.osInfo.DownloadURL),
		"",
		lipgloss.JoinHorizontal(lipgloss.Left,
			styles.KeyStyle.Render("[Enter]"),
			styles.DescStyle.Render(" Start Setup  •  "),
			styles.KeyStyle.Render("[q]"),
			styles.DescStyle.Render(" Quit"),
		),
	)
}

func (m Model) viewPathInput() string {
	return lipgloss.JoinVertical(lipgloss.Left,
		styles.TitleStyle.Render("Step 1/2: Path to Install Android SDK"),
		styles.SubtitleStyle.Render("Specify where Android SDK and CLI tools should reside on your disk:"),
		"",
		styles.DescStyle.Render("Default recommendation for your OS:"),
		m.pathInput.View(),
		"",
		styles.DescStyle.Render("Variables configured with this path:"),
		fmt.Sprintf("  • %s = %s", styles.KeyStyle.Render("ANDROID_HOME"), m.pathInput.Value()),
		fmt.Sprintf("  • %s = %s/avd", styles.KeyStyle.Render("ANDROID_AVD_HOME"), m.pathInput.Value()),
		fmt.Sprintf("  • %s = %s", styles.KeyStyle.Render("ANDROID_SDK_ROOT"), m.pathInput.Value()),
		fmt.Sprintf("  • %s = %s", styles.KeyStyle.Render("ANDROID_SDK_HOME"), m.pathInput.Value()),
		"",
		lipgloss.JoinHorizontal(lipgloss.Left,
			styles.KeyStyle.Render("[Enter]"),
			styles.DescStyle.Render(" Continue  •  "),
			styles.KeyStyle.Render("[Esc]"),
			styles.DescStyle.Render(" Back"),
		),
	)
}

func (m Model) viewScopeSelect() string {
	localOpt := " [1] Local User Install (Recommended)"
	globalOpt := " [2] Global System Install (All Users)"

	if !m.isGlobal {
		localOpt = styles.SelectedItemStyle.Render(" → [1] Local User Install (Recommended) ")
		globalOpt = "   [2] Global System Install (All Users)"
	} else {
		localOpt = "   [1] Local User Install (Recommended)"
		globalOpt = styles.SelectedItemStyle.Render(" → [2] Global System Install (All Users) ")
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		styles.TitleStyle.Render("Step 2/2: Installation Scope"),
		styles.SubtitleStyle.Render("Choose how environment variables and PATH should be persisted:"),
		"",
		localOpt,
		styles.DescStyle.Render("      Applies to current user profile without requiring administrator rights."),
		"",
		globalOpt,
		styles.DescStyle.Render("      Applies system-wide to all user accounts (may require admin privileges)."),
		"",
		lipgloss.JoinHorizontal(lipgloss.Left,
			styles.KeyStyle.Render("[↑/↓/1/2]"),
			styles.DescStyle.Render(" Select  •  "),
			styles.KeyStyle.Render("[Enter]"),
			styles.DescStyle.Render(" Start Download & Setup  •  "),
			styles.KeyStyle.Render("[Esc]"),
			styles.DescStyle.Render(" Back"),
		),
	)
}

func (m Model) viewDownloading() string {
	if m.err != nil {
		return lipgloss.JoinVertical(lipgloss.Left,
			styles.BadgeDanger.Render("Setup Failed"),
			"",
			styles.DangerStyle.Render(m.err.Error()),
			"",
			styles.KeyStyle.Render("[q]")+styles.DescStyle.Render(" Quit"),
		)
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		styles.TitleStyle.Render("Setting up Android CLI & Environment..."),
		"",
		fmt.Sprintf(" %s %s", m.spinner.View(), m.statusMsg),
		"",
		m.progress.View(),
		"",
		styles.DescStyle.Render("Configuring variables and fetching official android binary for "+m.osInfo.DisplayName),
	)
}

func (m Model) viewComplete() string {
	return lipgloss.JoinVertical(lipgloss.Left,
		styles.BadgeSuccess.Render(" Setup Complete! "),
		"",
		styles.TitleStyle.Render("Android Environment is Ready"),
		styles.SubtitleStyle.Render("All environment variables and Android CLI binary have been configured."),
		"",
		"Configured Paths:",
		fmt.Sprintf("  • ANDROID_HOME:     %s", styles.KeyStyle.Render(m.pathInput.Value())),
		fmt.Sprintf("  • ANDROID_AVD_HOME: %s/avd", styles.KeyStyle.Render(m.pathInput.Value())),
		fmt.Sprintf("  • ANDROID CLI:      %s", styles.KeyStyle.Render(m.result.AndroidCliPath)),
		"",
		lipgloss.JoinHorizontal(lipgloss.Left,
			styles.KeyStyle.Render("[Enter]"),
			styles.DescStyle.Render(" Launch Androidctl TUI Dashboard"),
		),
	)
}

// RunWizard launches the setup wizard and blocks until complete
func RunWizard() (android.EnvConfig, error) {
	m := New()
	p := tea.NewProgram(m, tea.WithAltScreen())
	finalModel, err := p.Run()
	if err != nil {
		return android.EnvConfig{}, err
	}

	wm := finalModel.(Model)
	if wm.err != nil {
		return android.EnvConfig{}, wm.err
	}

	return wm.result, nil
}
