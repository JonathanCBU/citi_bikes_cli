package tui

import "charm.land/lipgloss/v2"

var (
	activeHotkeyStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("229")).
				Background(lipgloss.Color("57")).
				Padding(0, 2)

	inactiveHotkeyStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("245")).
				Padding(0, 2)

	hotkeyBarStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(lipgloss.Color("240"))
)

func renderHeader(width int, active viewId) string {
	rendered := make([]string, len(views))
	for i, v := range views {
		label := "[" + v.key + "] " + v.label
		if v.id == active {
			rendered[i] = activeHotkeyStyle.Render(label)
		} else {
			rendered[i] = inactiveHotkeyStyle.Render(label)
		}
	}
	hotKeysRow := lipgloss.JoinHorizontal(lipgloss.Top, rendered...)

	header := hotKeysRow
	return hotkeyBarStyle.Width(width).Render(header)
}
