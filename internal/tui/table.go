package tui

import (
	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type column struct {
	title  string
	weight float64
	min    int
}

func getTableColumns(totalWidth int, cols []column) []table.Column {
	tableCols := make([]table.Column, len(cols))
	usedWidth := 0

	// calc width for each column
	for i, c := range cols {
		w := int(float64(totalWidth) * c.weight)
		w = max(w, c.min)
		tableCols[i] = table.Column{Title: c.title, Width: w}
		usedWidth += w
	}

	return tableCols
}

func getTableStyle() table.Styles {
	s := table.DefaultStyles()

	// header
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false).
		Padding(0, 0) // remove default horizontal padding

	// cells
	s.Cell = s.Cell.
		Padding(0, 0) // remove default horizontal padding

	// row focus
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false).
		Padding(0, 0) // keep consistent with Cell
	return s
}

type TableView struct {
	model         table.Model
	cols          []column
	width, height int
}

func newTableView(cols []column, rows []table.Row) (*TableView, error) {
	c := getTableColumns(80, cols)
	s := getTableStyle()

	t := table.New(
		table.WithColumns(c),
		table.WithRows(rows),
		table.WithFocused(true),
	)

	t.SetStyles(s)
	return &TableView{model: t, cols: cols}, nil // store cols
}

func (m *TableView) SetSize(w, h int) {
	m.width = w
	m.height = h

	innerWidth := w - borderWidth
	innerHeight := h - borderHeight - 1
	if innerWidth < 0 {
		innerWidth = 0
	}
	if innerHeight < 0 {
		innerHeight = 0
	}

	m.model.SetColumns(getTableColumns(innerWidth, m.cols)) // recompute + apply
	m.model.SetWidth(innerWidth)
	m.model.SetHeight(innerHeight)
}

func (m *TableView) Init() tea.Cmd {
	return nil
}

func (m *TableView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc":
			if m.model.Focused() {
				m.model.Blur()
			} else {
				m.model.Focus()
			}
		}
	}
	m.model, cmd = m.model.Update(msg)
	return m, cmd
}

func (m *TableView) View() tea.View {
	return tea.NewView(baseStyle.Render(m.model.View()) + "\n  " + m.model.HelpView())
}
