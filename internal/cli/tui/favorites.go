package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// FavoriteStation is a placeholder shape until the real
// favorites-filtering logic exists on the API side.
type FavoriteStation struct {
	Name            string
	Capacity        int
	BikesAvailable  int
	EBikesAvailable int
}

var dummyFavorites = []FavoriteStation{
	{"Berry St & N 8 St", 27, 6, 2},
	{"Bedford Ave & N 4 St", 41, 12, 1},
	{"Kent Ave & N 3 St", 55, 3, 0},
	{"Metropolitan Ave & Bedford Ave", 54, 9, 4},
	{"Driggs Ave & N 9 St", 51, 0, 0},
}

var cardStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("240")).
	Padding(0, 1)

const cardWidth = 26

func renderCard(f FavoriteStation) string {
	body := fmt.Sprintf(
		"%s\n\nCapacity:  %d\nBikes:     %d\nE-Bikes:   %d",
		f.Name, f.Capacity, f.BikesAvailable, f.EBikesAvailable,
	)
	return cardStyle.Width(cardWidth).Render(body)
}

type FavoritesModel struct {
	favorites     []FavoriteStation
	width, height int
}

func newFavoritesModel() FavoritesModel {
	return FavoritesModel{favorites: dummyFavorites}
}

// SetSize mirrors TableModel's contract: the parent tells this tab
// how much space it's been given, this tab has no opinion on
// terminal size itself.
func (m *FavoritesModel) SetSize(width, height int) {
	m.width = width
	m.height = height
}

func (m FavoritesModel) Init() tea.Cmd { return nil }

func (m FavoritesModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// No interactive state yet (no scrolling/selection) — just a
	// static grid render for now.
	return m, nil
}

func (m FavoritesModel) View() tea.View {
	return tea.NewView(m.renderGrid())
}

func (m FavoritesModel) renderGrid() string {
	width := m.width
	if width <= 0 {
		width = 80
	}
	cols := width / (cardWidth + 2)
	cols = max(cols, 1)

	var rows []string
	var row []string
	for i, f := range m.favorites {
		row = append(row, renderCard(f))
		if len(row) == cols || i == len(m.favorites)-1 {
			rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, row...))
			row = nil
		}
	}
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}
