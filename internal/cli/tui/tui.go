package tui

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/JonathanCBU/citi_bike_cli/internal/api"
	"github.com/JonathanCBU/citi_bike_cli/internal/cli/stations"
	"github.com/spf13/cobra"
)

func TuiCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "tui",
		Short: "Launch the interactive station browser",
		RunE:  runTui,
	}
}

func runTui(cmd *cobra.Command, args []string) error {
	stationStatus, err := api.ReadStationStatus()
	if err != nil {
		return err
	}

	activeStations, err := stations.ActiveStationStatusMap(stationStatus.Data.Stations)
	if err != nil {
		return err
	}

	stationInfo, err := api.ReadStationInfo()
	if err != nil {
		return err
	}

	infoMap, err := stations.AllInfoMap(stationInfo.Data.Stations)
	if err != nil {
		return err
	}

	details, err := stations.EnrichStationDetails(infoMap, activeStations)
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

	app := NewApp(table, stationStatus.LastUpdated.Time) // adjust field per your GbfsTimestamp shape

	if _, err := tea.NewProgram(app).Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
	return nil
}
