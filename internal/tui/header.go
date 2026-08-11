package tui

import (
	"maps"
	"slices"

	"charm.land/lipgloss/v2"
)

var (
	activeKeyStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("229")).
			Background(lipgloss.Color("57")).
			Padding(0, 2)

	inactiveKeyStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("245")).
				Padding(0, 2)

	headerBarStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(lipgloss.Color("240"))
)

func renderHeader(width int, views map[viewId]*view, active viewId) string {
	ids := slices.Sorted(maps.Keys(views)) // stable left-to-right order by id

	rendered := make([]string, len(ids))
	for i, id := range ids {
		v := views[id]
		label := "[" + v.key + "] " + v.name
		if id == active {
			rendered[i] = activeKeyStyle.Render(label)
		} else {
			rendered[i] = inactiveKeyStyle.Render(label)
		}
	}
	// TODO: add last refreshed and last updated times based on view
	row := lipgloss.JoinHorizontal(lipgloss.Top, rendered...)
	return headerBarStyle.Width(width).Render(row)
}
