package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type CardStation struct {
	Name               string
	Capacity           int
	NumBikesAvailable  int
	NumEBikesAvailable int
}

var cardStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("240")).
	Padding(0, 1)

const cardWidth = 26

func renderCard(f CardStation) string {
	body := fmt.Sprintf(
		"%s\n\nCapacity:  %d\nBikes:     %d\nE-Bikes:   %d",
		f.Name, f.Capacity, f.NumBikesAvailable, f.NumEBikesAvailable,
	)
	return cardStyle.Width(cardWidth).Render(body)
}

type CardsModel struct {
	cards         []CardStation
	width, height int
}

func newCardsModel(cards []CardStation) (CardsModel, error) {
	return CardsModel{cards: cards}, nil
}

func (m *CardsModel) SetSize(width, height int) {
	m.width = width
	m.height = height
}

func (m CardsModel) Init() tea.Cmd { return nil }

func (m CardsModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, nil
}

func (m CardsModel) View() tea.View {
	return tea.NewView(m.renderGrid())
}

func (m CardsModel) renderGrid() string {
	width := m.width
	if width <= 0 {
		width = 80
	}
	cols := width / (cardWidth + 2)
	cols = max(cols, 1)

	var rows []string
	var row []string
	for i, f := range m.cards {
		row = append(row, renderCard(f))
		if len(row) == cols || i == len(m.cards)-1 {
			rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, row...))
			row = nil
		}
	}
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}
