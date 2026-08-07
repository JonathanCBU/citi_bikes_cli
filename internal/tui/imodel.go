package tui

import tea "charm.land/bubbletea/v2"

type IModel interface {
	SetSize(w, h int)
	Init() tea.Cmd
	Update(msg tea.Msg) (tea.Model, tea.Cmd)
	View() tea.View
}
