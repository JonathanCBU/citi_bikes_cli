package tui

import (
	"context"
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/JonathanCBU/citi_bike_cli/internal/cache"
	"github.com/JonathanCBU/citi_bike_cli/internal/conf"
	ku "github.com/JonathanCBU/citi_bike_cli/internal/kafka_utils"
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
	config         *conf.Config
	cache          *cache.CacheClient
	changeConsumer *ku.KafkaConsumer[*ku.ChangeTopic]
	active         tabKind
	stations       station.DetailsMap
	statusBar      *statusBarData
	table          TableModel
	favorites      CardsModel
	width, height  int
}

func NewApp(cc *cache.CacheClient, changeConsumer *ku.KafkaConsumer[*ku.ChangeTopic]) (*App, error) {
	config := conf.GetConfig()

	ctx := context.Background()
	details, headline, err := loadFromCache(ctx, cc)
	if err != nil {
		return nil, fmt.Errorf("loading cached station data (is the poller running?): %w", err)
	}

	rows, err := convertDetailsToRows(details)
	if err != nil {
		return nil, err
	}
	table, err := getTable(rows)
	if err != nil {
		return nil, err
	}

	faveCards := buildFaveCards(config, details)
	faves, err := newCardsModel(faveCards)
	if err != nil {
		return nil, err
	}

	return &App{
		config:         config,
		cache:          cc,
		changeConsumer: changeConsumer,
		table:          table,
		favorites:      faves,
		statusBar: &statusBarData{
			lastUpdated:   headline.LastUpdated,
			lastRefreshed: headline.LastUpdated,
		},
		active:   tabAllStations,
		stations: details,
	}, nil
}

func loadFromCache(ctx context.Context, cc *cache.CacheClient) (station.DetailsMap, *station.StationsHeadline, error) {
	var details station.DetailsMap
	if err := cc.GetJSON(ctx, "station-details", &details); err != nil {
		return nil, nil, err
	}
	var headline station.StationsHeadline
	if err := cc.GetJSON(ctx, "station-headline", &headline); err != nil {
		return nil, nil, err
	}
	return details, &headline, nil
}

func buildFaveCards(config *conf.Config, details station.DetailsMap) []CardStation {
	var faveCards []CardStation
	if config != nil {
		faveCards = make([]CardStation, 0, len(config.Favorites))
		for _, f := range config.Favorites {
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
	return faveCards
}

func (a App) Init() tea.Cmd {
	return listenForChanges(a.changeConsumer)
}

func (a *App) layout() {
	contentHeight := a.height - statusBarHeight - tabBarHeight
	contentHeight = max(contentHeight, 0)
	a.table.SetSize(a.width, contentHeight)
	a.favorites.SetSize(a.width, contentHeight)
}

func (a *App) refresh() error {
	details, headline, err := loadFromCache(context.Background(), a.cache)
	if err != nil {
		return err
	}

	rows, err := convertDetailsToRows(details)
	if err != nil {
		return err
	}
	table, err := getTable(rows)
	if err != nil {
		return err
	}

	faves, err := newCardsModel(buildFaveCards(a.config, details))
	if err != nil {
		return err
	}

	a.table = table
	a.favorites = faves
	a.stations = details
	a.statusBar.lastUpdated = headline.LastUpdated
	a.statusBar.lastRefreshed = time.Now()
	a.layout()
	return nil
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case StationsChangedMsg: // NEW
		if err := a.refresh(); err != nil {
			// same "how to surface a failed refresh" question as the "r" key
		}
		return a, listenForChanges(a.changeConsumer)

	case kafkaErrMsg:
		return a, listenForChanges(a.changeConsumer)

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
