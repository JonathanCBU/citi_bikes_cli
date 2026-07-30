package tui

import (
	"strconv"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/JonathanCBU/citi_bike_cli/internal/cli/stations"
)

type colSpec struct {
	Title  string
	Weight float64
	Min    int
}

var columnSpecs = []colSpec{
	{Title: "Name", Weight: 0.30, Min: 12},
	{Title: "Capacity", Weight: 0.15, Min: 10},
	{Title: "Available Bikes", Weight: 0.25, Min: 16},
	{Title: "Available E-Bikes", Weight: 0.30, Min: 18},
}

func buildColumns(totalWidth int) []table.Column {
	cols := make([]table.Column, len(columnSpecs))
	used := 0
	for i, spec := range columnSpecs {
		w := int(float64(totalWidth) * spec.Weight)
		w = max(w, spec.Min)
		cols[i] = table.Column{Title: spec.Title, Width: w}
		used += w
	}
	if diff := totalWidth - used; len(cols) > 0 {
		last := len(cols) - 1
		cols[last].Width += diff
		if cols[last].Width < columnSpecs[last].Min {
			cols[last].Width = columnSpecs[last].Min
		}
	}
	return cols
}

var baseStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.NormalBorder()).
	BorderForeground(lipgloss.Color("240"))

const (
	borderWidth  = 2
	borderHeight = 2
)

type TableModel struct {
	table         table.Model
	width, height int
}

func (m *TableModel) SetSize(width, height int) {
	m.width = width
	m.height = height

	innerWidth := width - borderWidth
	innerHeight := height - borderHeight - 1 // -1 for help line
	if innerWidth < 0 {
		innerWidth = 0
	}
	if innerHeight < 0 {
		innerHeight = 0
	}

	m.table.SetColumns(buildColumns(innerWidth))
	m.table.SetWidth(innerWidth)
	m.table.SetHeight(innerHeight)
}

func (m TableModel) Init() tea.Cmd { return nil }

func (m TableModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc":
			if m.table.Focused() {
				m.table.Blur()
			} else {
				m.table.Focus()
			}
		}
	}
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m TableModel) View() tea.View {
	return tea.NewView(baseStyle.Render(m.table.View()) + "\n  " + m.table.HelpView())
}

func getTable(rows []table.Row) (TableModel, error) {
	t := table.New(
		table.WithColumns(buildColumns(80)),
		table.WithRows(rows),
		table.WithFocused(true),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false).
		Padding(0, 0) // remove default horizontal padding
	s.Cell = s.Cell.
		Padding(0, 0) // remove default horizontal padding
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false).
		Padding(0, 0) // keep consistent with Cell
	t.SetStyles(s)
	return TableModel{table: t}, nil
}

func convertDetailsToRows(details stations.DetailsMapName) ([]table.Row, error) {
	rows := make([]table.Row, 0, len(details))
	for _, s := range details {
		rows = append(rows, table.Row{s.Name, strconv.Itoa(s.Capacity), strconv.Itoa(s.NumBikesAvailable), strconv.Itoa(s.NumEBikesAvailable)})
	}
	return rows, nil
}
