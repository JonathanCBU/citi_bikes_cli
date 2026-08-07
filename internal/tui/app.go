package tui

import (
	"context"
	"fmt"
	"maps"
	"slices"

	tea "charm.land/bubbletea/v2"
	"github.com/JonathanCBU/citi_bike_cli/internal/cache"
	"github.com/JonathanCBU/citi_bike_cli/internal/conf"
	ku "github.com/JonathanCBU/citi_bike_cli/internal/kafka_utils"
	"github.com/JonathanCBU/citi_bike_cli/internal/station"
)

const headerHeight = 1

type App struct {
	config         *conf.Config
	cacheClient    *cache.CacheClient
	cache          *cacheContents
	changeConsumer *ku.KafkaConsumer[*ku.ChangeTopic]
	active         viewId
	views          map[viewId]*view
	width, height  int
}

func NewApp(cc *cache.CacheClient, changeConsumer *ku.KafkaConsumer[*ku.ChangeTopic]) (*App, error) {
	config := conf.GetConfig()

	ctx := context.Background()
	contents, err := loadCache(ctx, cc)
	if err != nil {
		return nil, fmt.Errorf("loading cached station data (is the poller running?): %w", err)
	}

	bikeStations := *contents.bikeStations
	bikesTable, err := newBikeTable(slices.Collect(maps.Values(bikeStations)))
	if err != nil {
		return nil, fmt.Errorf("failed to load bikes table: %w", err)
	}

	var faveBikeStations []station.StationDetails
	for _, f := range config.Favorites {
		if s, ok := bikeStations[f]; ok {
			faveBikeStations = append(faveBikeStations, s)
		}
	}
	faveBikesTable, err := newBikeTable(faveBikeStations)
	if err != nil {
		return nil, err
	}

	views := map[viewId]*view{
		allBikesId:  newView(allBikesId, "1", "All Bike Stations", bikesTable),
		faveBikesId: newView(faveBikesId, "2", "Favorite Bike Stations", faveBikesTable),
	}

	return &App{
		config:         config,
		cacheClient:    cc,
		cache:          contents,
		changeConsumer: changeConsumer,
		active:         allBikesId,
		views:          views,
	}, nil
}

func (a App) Init() tea.Cmd {
	return listenForChanges(a.changeConsumer)
}

// layout sizes every view, not just the active one, so switching views
// never shows a stale/unsized frame — same rule as before, now applied
// generically instead of one field at a time.
func (a *App) layout() {
	contentHeight := max(a.height-headerHeight, 0)
	for _, v := range a.views {
		v.model.SetSize(a.width, contentHeight)
	}
}

// refresh re-fetches cache contents. Rebuilding each view's underlying
// data is necessarily per-view-specific (different views draw from
// different subsets of the cache), so this can't be a blind generic
// loop — but the dispatch/layout/render machinery around it now is.
func (a *App) refresh() error {
	ctx := context.Background()
	contents, err := loadCache(ctx, a.cacheClient)
	if err != nil {
		return fmt.Errorf("loading cached station data (is the poller running?): %w", err)
	}

	bikesTable, err := newBikeTable(slices.Collect(maps.Values(*contents.bikeStations)))
	if err != nil {
		return fmt.Errorf("failed to load bikes table: %w", err)
	}

	a.cache = contents
	a.views[allBikesId].model = bikesTable
	a.layout()
	return nil
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case StationsChangedMsg:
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
		case "r":
			if err := a.refresh(); err != nil {
				return a, nil
			}
			return a, nil
		}
		for id, v := range a.views {
			if msg.String() == v.key {
				a.active = id
				return a, nil
			}
		}
	}

	active := a.views[a.active]
	updated, cmd := active.model.Update(msg)
	active.model = updated.(IModel)
	return a, cmd
}

func (a App) View() tea.View {
	header := renderHeader(a.width, a.views, a.active)
	content := a.views[a.active].model.View().Content

	full := header + "\n" + content

	v := tea.NewView(full)
	v.AltScreen = true
	return v
}
