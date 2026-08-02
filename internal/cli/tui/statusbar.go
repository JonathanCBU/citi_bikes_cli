package tui

import (
	"fmt"
	"time"

	"charm.land/lipgloss/v2"
)

type statusBarData struct {
	lastRefreshed time.Time // last time user hit refresh
	lastUpdated   time.Time // last time gbfs times were updated
}

var statusBarStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(lipgloss.Color("229")).
	Background(lipgloss.Color("62")).
	Padding(0, 1)

func renderStatusBar(width int, data *statusBarData) string {
	text := fmt.Sprintf("Citi Bike Stations  |  Last updated: %s  |  Last refreshed %s", data.lastUpdated.Format("15:04:05"), data.lastRefreshed.Format("15:04:05"))
	return statusBarStyle.Width(width).Render(text)
}
