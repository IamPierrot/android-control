package components

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/iampierrot/androidctl/internal/ui/styles"
)

type Button struct {
	Label string
	Key   string
}

type controlHit struct {
	x, y, width int
	key         string
}

// Controls keeps clickable columns in sync with their rendered terminal cells.
type Controls struct {
	Width int
	Lines []string
	hits  []controlHit
}

func (c *Controls) Line(text string) {
	c.Lines = append(c.Lines, styles.FitLine(text, c.Width))
}

func (c *Controls) Choice(text, key string) {
	c.hits = append(c.hits, controlHit{0, len(c.Lines), c.Width, key})
	c.Line(text)
}

func (c *Controls) Buttons(buttons ...Button) {
	line, column := "", 0
	for _, button := range buttons {
		label := styles.FitLine("["+button.Label+"]", c.Width)
		width := lipgloss.Width(label)
		if column > 0 && column+1+width > c.Width {
			c.Line(line)
			line, column = "", 0
		}
		if column > 0 {
			line += " "
			column++
		}
		if button.Key != "" {
			c.hits = append(c.hits, controlHit{column, len(c.Lines), width, button.Key})
		}
		if strings.HasPrefix(button.Label, "*") {
			line += styles.HeaderStyle.Render(label)
		} else {
			line += styles.KeyStyle.Render(label)
		}
		column += width
	}
	if line != "" {
		c.Line(line)
	}
}

func (c Controls) KeyAt(x, y int) string {
	for _, hit := range c.hits {
		if y == hit.y && x >= hit.x && x < hit.x+hit.width {
			return hit.key
		}
	}
	return ""
}

func (c Controls) View() string {
	return strings.Join(c.Lines, "\n")
}

func pageBounds(cursor, total, size int) (start, end int) {
	size = max(1, size)
	cursor = max(0, min(cursor, total-1))
	start = cursor / size * size
	return start, min(start+size, total)
}

func paneHeading(width int, title, summary string, active bool) string {
	titleStyle := styles.TextStyle.Bold(true)
	if active {
		titleStyle = styles.TitleStyle
	}
	gap := width - lipgloss.Width(title) - lipgloss.Width(summary)
	if summary == "" || gap < 2 {
		return styles.FitLine(titleStyle.Render(title), width)
	}
	return titleStyle.Render(title) + strings.Repeat(" ", gap) + styles.SubtitleStyle.Render(summary)
}

func paneRow(text string, selected bool) string {
	if selected {
		return styles.SelectedItemStyle.Render("› " + text)
	}
	return "  " + text
}
