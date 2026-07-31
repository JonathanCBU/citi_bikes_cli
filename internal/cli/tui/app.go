package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/JonathanCBU/citi_bike_cli/internal/api"
	"github.com/JonathanCBU/citi_bike_cli/internal/conf"
	"github.com/JonathanCBU/citi_bike_cli/internal/station"
)

type tabKind int

const (
	tabAllStations tabKind = iota
	tabCards
)

var tabTitles = []string{"All Stations", "Favorites"}

const (
	statusBarHeight = 1
	tabBarHeight    = 2 // tab row + its bottom border
)

type App struct {
	config        *conf.Config
	active        tabKind
	stations      station.DetailsMap
	statusBar     *statusBarData
	table         TableModel
	favorites     CardsModel
	lastUpdated   time.Time
	width, height int
}

func NewApp() (*App, error) {
	config := conf.GetConfig()

	rawStatus, err := api.ReadStationStatus()
	if err != nil {
		return nil, err
	}

	rawInfo, err := api.ReadStationInfo()
	if err != nil {
		return nil, err
	}

	stationManager := station.NewStationManager(*rawInfo, *rawStatus, true, nil)
	details := stationManager.MapByName

	rows, err := convertDetailsToRows(details)
	if err != nil {
		return nil, err
	}

	table, err := getTable(rows)
	if err != nil {
		return nil, err
	}

	var faveCards []CardStation

	if config != nil {
		faveCards = make([]CardStation, len(config.Favorites))
		for idx, f := range config.Favorites {
			if station, ok := details[f]; ok {
				faveCards[idx] = CardStation{
					Name:               f,
					Capacity:           station.Capacity,
					NumBikesAvailable:  station.NumBikesAvailable,
					NumEBikesAvailable: station.NumEBikesAvailable,
				}
			}
		}
	}

	faves, err := newCardsModel(faveCards)
	if err != nil {
		return nil, err
	}

	statusBar := &statusBarData{
		lastUpdated: stationManager.Headline.LastUpdated,
	}

	return &App{
		config:    config,
		table:     table,
		favorites: faves,
		statusBar: statusBar,
		active:    tabAllStations,
		stations:  stationManager.MapByName,
	}, nil
}

func (a App) Init() tea.Cmd { return nil }

func (a *App) layout() {
	contentHeight := a.height - statusBarHeight - tabBarHeight
	contentHeight = max(contentHeight, 0)
	a.table.SetSize(a.width, contentHeight)
	a.favorites.SetSize(a.width, contentHeight)
}

func (a *App) refresh() error {
	rawStatus, err := api.ReadStationStatus()
	if err != nil {
		return err
	}

	rawInfo, err := api.ReadStationInfo()
	if err != nil {
		return err
	}

	stationManager := station.NewStationManager(*rawInfo, *rawStatus, true, nil)
	details := stationManager.MapByName

	rows, err := convertDetailsToRows(details)
	if err != nil {
		return err
	}

	table, err := getTable(rows)
	if err != nil {
		return err
	}

	var faveCards []CardStation
	if a.config != nil {
		faveCards = make([]CardStation, 0, len(a.config.Favorites))
		for _, f := range a.config.Favorites {
			if station, ok := details[f]; ok {
				faveCards = append(faveCards, CardStation{
					Name:               f,
					Capacity:           station.Capacity,
					NumBikesAvailable:  station.NumBikesAvailable,
					NumEBikesAvailable: station.NumEBikesAvailable,
				})
			}
		}
	}

	faves, err := newCardsModel(faveCards)
	if err != nil {
		return err
	}

	a.table = table
	a.favorites = faves
	a.stations = details
	a.statusBar.lastUpdated = stationManager.Headline.LastUpdated

	a.layout() // call layout on new tabs
	return nil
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
		case "ctrl+c":
			return a, tea.Quit
		case "tab", "right", "l":
			a.active = (a.active + 1) % tabKind(len(tabTitles))
			return a, nil
		case "shift+tab", "left", "h":
			a.active = (a.active - 1 + tabKind(len(tabTitles))) % tabKind(len(tabTitles))
			return a, nil
		case "r":
			if err := a.refresh(); err != nil {
				// decide how to surface refresh failures
				return a, nil
			}
			return a, nil
		}
	}

	var cmd tea.Cmd
	switch a.active {
	case tabAllStations:
		updated, c := a.table.Update(msg)
		a.table = updated.(TableModel)
		cmd = c
	case tabCards:
		updated, c := a.favorites.Update(msg)
		a.favorites = updated.(CardsModel)
		cmd = c
	}
	return a, cmd
}

func (a App) View() tea.View {
	status := renderStatusBar(a.width, a.statusBar)
	tabs := renderTabBar(a.width, tabTitles, int(a.active))

	var content string
	switch a.active {
	case tabAllStations:
		content = a.table.View().Content
	case tabCards:
		content = a.favorites.View().Content
	}

	full := status + "\n" + tabs + "\n" + content

	v := tea.NewView(full)
	v.AltScreen = true
	return v
}
