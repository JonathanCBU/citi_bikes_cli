package tui

import "charm.land/lipgloss/v2"

const (
	borderWidth  = 2
	borderHeight = 2
)

var baseStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.NormalBorder()).
	BorderForeground(lipgloss.Color("240"))
