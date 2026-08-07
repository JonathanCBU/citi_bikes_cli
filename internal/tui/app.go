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
)

const (
	tabBarHeight = 1 // tab row + its bottom border
)

type App struct {
	config         *conf.Config
	cacheClient    *cache.CacheClient
	cache          *cacheContents
	changeConsumer *ku.KafkaConsumer[*ku.ChangeTopic]
	active         viewId
	bikesView      TableView
	width, height  int
}

func NewApp(cc *cache.CacheClient, changeConsumer *ku.KafkaConsumer[*ku.ChangeTopic]) (*App, error) {
	config := conf.GetConfig()

	ctx := context.Background()
	contents, err := loadCache(ctx, cc)
	if err != nil {
		return nil, fmt.Errorf("loading cached station data (is the poller running?): %w", err)
	}

	bikesTable, err := newBikeTable(slices.Collect(maps.Values(*contents.bikeStations)))
	if err != nil {
		return nil, fmt.Errorf("Failed to load bikes table: %w", err)
	}

	return &App{
		config:         config,
		cacheClient:    cc,
		cache:          contents,
		changeConsumer: changeConsumer,
		active:         allBikesId,
		bikesView:      bikesTable,
	}, nil
}

func (a App) Init() tea.Cmd {
	return listenForChanges(a.changeConsumer)
}

func (a *App) layout() {
	contentHeight := a.height - tabBarHeight
	contentHeight = max(contentHeight, 0)
	a.bikesView.SetSize(a.width, contentHeight)
}

func (a *App) refresh() error {
	ctx := context.Background()
	contents, err := loadCache(ctx, a.cacheClient)
	if err != nil {
		return fmt.Errorf("loading cached station data (is the poller running?): %w", err)
	}

	bikesTable, err := newBikeTable(slices.Collect(maps.Values(*contents.bikeStations)))
	if err != nil {
		return fmt.Errorf("Failed to load bikes table: %w", err)
	}

	a.cache = contents
	a.bikesView = bikesTable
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
		for _, v := range views {
			if msg.String() == v.key {
				a.active = v.id
				return a, nil
			}
		}
	}

	var cmd tea.Cmd
	switch a.active {
	case allBikesId:
		updated, c := a.bikesView.Update(msg)
		a.bikesView = updated.(TableView)
		cmd = c
	}
	return a, cmd
}

func (a App) View() tea.View {
	header := renderHeader(a.width, a.active)

	var content string
	switch a.active {
	case allBikesId:
		content = a.bikesView.View().Content
	}
	full := header + "\n" + content

	v := tea.NewView(full)
	v.AltScreen = true
	return v
}
