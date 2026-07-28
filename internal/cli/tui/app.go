package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

type tabKind int

const (
	tabAllStations tabKind = iota
	tabFavorites
)

var tabTitles = []string{"All Stations", "Favorites"}

const (
	statusBarHeight = 1
	tabBarHeight    = 2 // tab row + its bottom border
)

type App struct {
	active tabKind

	table     TableModel
	favorites FavoritesModel

	lastUpdated time.Time

	width, height int
}

func NewApp(table TableModel, lastUpdated time.Time) App {
	return App{
		table:       table,
		favorites:   newFavoritesModel(),
		lastUpdated: lastUpdated,
		active:      tabAllStations,
	}
}

func (a App) Init() tea.Cmd { return nil }

// layout tells every tab how much content space it has, once, on
// resize. Both tabs get sized regardless of which is active, so
// switching tabs never needs a re-layout.
func (a *App) layout() {
	contentHeight := a.height - statusBarHeight - tabBarHeight
	contentHeight = max(contentHeight, 0)
	a.table.SetSize(a.width, contentHeight)
	a.favorites.SetSize(a.width, contentHeight)
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.layout()
		return a, nil

	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return a, tea.Quit
		case "tab", "right", "l":
			a.active = (a.active + 1) % tabKind(len(tabTitles))
			return a, nil
		case "shift+tab", "left", "h":
			a.active = (a.active - 1 + tabKind(len(tabTitles))) % tabKind(len(tabTitles))
			return a, nil
		}
	}

	// Not a global key — forward to whichever tab is active.
	var cmd tea.Cmd
	switch a.active {
	case tabAllStations:
		updated, c := a.table.Update(msg)
		a.table = updated.(TableModel)
		cmd = c
	case tabFavorites:
		updated, c := a.favorites.Update(msg)
		a.favorites = updated.(FavoritesModel)
		cmd = c
	}
	return a, cmd
}

func (a App) View() tea.View {
	status := renderStatusBar(a.width, a.lastUpdated)
	tabs := renderTabBar(a.width, tabTitles, int(a.active))

	var content string
	switch a.active {
	case tabAllStations:
		content = a.table.View().Content
	case tabFavorites:
		content = a.favorites.View().Content
	}

	full := status + "\n" + tabs + "\n" + content

	v := tea.NewView(full)
	v.AltScreen = true
	return v
}
