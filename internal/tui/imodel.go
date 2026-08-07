package tui

import tea "charm.land/bubbletea/v2"

type IModel interface {
	tea.Model
	SetSize(w, h int)
}
