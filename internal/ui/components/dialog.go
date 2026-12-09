package components

import (
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/iampierrot/androidctl/internal/config"
	"github.com/iampierrot/androidctl/internal/ui/styles"
)

func (m ModalState) View() string {
	view, _, _, _ := m.dialog()
	return view
}

func (m *ModalState) dialog() (view string, buttons Controls, start, rows int) {
	boxWidth := min(config.ModalDefaultWidth, m.Width-2)
	buttons.Width = boxWidth - 2
	primary := "Enter OK"
	switch m.Type {
	case ModalInstallSDK:
		primary = "Enter Install"
	case ModalCreateAVD:
		primary = "Enter Create"
	case config.ModalCreatePreset:
		primary = "Enter Save"
	case config.ModalExportPreset:
		primary = "Enter Export"
	case config.ModalImportPreset:
		primary = "Enter Import"
	}
	switch m.Type {
	case ModalConfirm:
		yes, no := "Yes, proceed", "Cancel"
		if m.ConfirmButtonIndex == 0 {
			yes = "* " + yes
		} else {
			no = "* " + no
		}
		buttons.Buttons(Button{yes, "y"}, Button{no, "esc"})
	case ModalHelp, ModalOutputLog:
		buttons.Buttons(Button{"Esc Close", "esc"})
	default:
		buttons.Buttons(Button{primary, "enter"}, Button{"Esc Cancel", "esc"})
	}

	body := strings.Split(m.dialogBody(boxWidth), "\n")
	for i, line := range body {
		body[i] = styles.FitLine(line, buttons.Width)
	}

	limit := max(1, m.Height-2-len(buttons.Lines))
	start = min(max(0, m.focusRow()-limit+1), max(0, len(body)-limit))
	if m.Type == ModalHelp || m.Type == ModalOutputLog {
		start = min(m.Scroll, max(0, len(body)-limit))
	}
	body = body[start:min(len(body), start+limit)]
	view = styles.ModalBox.Width(boxWidth).Render(strings.Join(append(body, buttons.Lines...), "\n"))
	return view, buttons, start, len(body)
}

func (m *ModalState) ScrollBy(delta int) {
	_, _, start, _ := m.dialog()
	m.Scroll = max(0, start+delta)
}

func (m *ModalState) sdkCategories(width int) Controls {
	bar := Controls{Width: width}
	names := []string{"API", "Build", "Images", "Tools"}
	for i := range names {
		if i == m.SDKCategoryIndex {
			names[i] = "*" + names[i]
		}
	}
	bar.Buttons(Button{names[0], "0"}, Button{names[1], "1"}, Button{names[2], "2"}, Button{names[3], "3"})
	return bar
}

func (m *ModalState) sdkOptionPage() (start, end, visible int) {
	if m.SDKCategoryIndex < len(m.SDKOptions) {
		start, end = pageBounds(m.SDKOptionIndex, len(m.SDKOptions[m.SDKCategoryIndex]), 4)
	}
	visible = end - start
	if visible == 0 {
		visible = 4 // Empty category message occupies four lines.
	}
	return
}

func (m *ModalState) focusRow() int {
	switch m.Type {
	case ModalInstallSDK:
		start, _, visible := m.sdkOptionPage()
		if m.FocusIndex == 1 {
			return 7 + visible
		}
		return 5 + m.SDKOptionIndex - start
	case ModalCreateAVD:
		switch m.FocusIndex {
		case 1:
			return 7 + m.DeviceIndex%3
		case 2:
			return 9 + min(3, len(m.DeviceOptions)) + m.ImageIndex%3
		}
		return 4
	case config.ModalCreatePreset:
		return 4 + m.FocusIndex*3
	case config.ModalExportPreset, config.ModalImportPreset:
		return 7
	}
	return 0
}

func (m *ModalState) FocusPresetField() tea.Cmd {
	inputs := []*textinput.Model{
		&m.PresetTitleInput, &m.PresetTagInput, &m.PresetDescInput,
		&m.PresetPkgsInput, &m.PresetAVDInput, &m.PresetImgInput,
	}
	for _, input := range inputs {
		input.Blur()
	}
	return inputs[m.FocusIndex].Focus()
}

func (m *ModalState) Click(x, y int) (string, tea.Cmd) {
	view, buttons, start, rows := m.dialog()
	x -= max(0, m.Width-lipgloss.Width(view))/2 + 2
	y -= max(0, m.Height-lipgloss.Height(view))/2 + 1
	if x < 0 || x >= buttons.Width || y < 0 {
		return "", nil
	}
	if y >= rows {
		return buttons.KeyAt(x, y-rows), nil
	}
	y += start

	switch m.Type {
	case ModalInstallSDK:
		first, end, visible := m.sdkOptionPage()
		switch {
		case y == 3:
			if index, err := strconv.Atoi(m.sdkCategories(buttons.Width).KeyAt(x, 0)); err == nil {
				m.SDKCategoryIndex, m.SDKOptionIndex, m.FocusIndex = index, 0, 0
				m.CustomInput.Blur()
			}
		case y >= 5 && y < 5+end-first:
			m.SDKOptionIndex, m.FocusIndex = first+y-5, 0
			m.CustomInput.Blur()
		case y == 6+visible || y == 7+visible:
			m.FocusIndex = 1
			return "", m.CustomInput.Focus()
		}
	case ModalCreateAVD:
		deviceStart, deviceEnd := pageBounds(m.DeviceIndex, len(m.DeviceOptions), 3)
		imageStart, imageEnd := pageBounds(m.ImageIndex, len(m.ImageOptions), 3)
		imageRow := 9 + deviceEnd - deviceStart
		switch {
		case y == 3 || y == 4:
			m.FocusIndex = 0
			return "", m.AVDNameInput.Focus()
		case y >= 7 && y < 7+deviceEnd-deviceStart:
			m.DeviceIndex, m.FocusIndex = deviceStart+y-7, 1
			m.AVDNameInput.Blur()
		case y >= imageRow && y < imageRow+imageEnd-imageStart:
			m.ImageIndex, m.FocusIndex = imageStart+y-imageRow, 2
			m.AVDNameInput.Blur()
		}
	case config.ModalCreatePreset:
		if y >= 3 && y < 21 && (y-3)%3 < 2 {
			m.FocusIndex = (y - 3) / 3
			return "", m.FocusPresetField()
		}
	}
	return "", nil
}
