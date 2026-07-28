package tui

import (
	"fmt"
	"time"

	"charm.land/lipgloss/v2"
)

var statusBarStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(lipgloss.Color("229")).
	Background(lipgloss.Color("62")).
	Padding(0, 1)

func renderStatusBar(width int, lastUpdated time.Time) string {
	text := fmt.Sprintf("Citi Bike Stations  •  Last updated: %s", lastUpdated.Format("15:04:05"))
	return statusBarStyle.Width(width).Render(text)
}
