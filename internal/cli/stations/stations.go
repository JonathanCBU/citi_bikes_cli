package stations

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/JonathanCBU/citi_bike_cli/internal/api"
	"github.com/JonathanCBU/citi_bike_cli/internal/geo"
	"github.com/spf13/cobra"
)

const (
	showZonesFlag string = "show-zones"
	zoneFlag      string = "zone"
)

func StationsCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stations",
		Short: "Get local station info",
		RunE:  StationsRun,
	}

	cmd.Flags().Bool(showZonesFlag, false, "List available zones for more defined searching")
	cmd.Flags().String(zoneFlag, "soho", "List stations in an area")

	return cmd
}

func stationZonesCommand() error {
	zones := slices.Collect(maps.Keys(geo.Neighborhoods))
	for _, z := range zones {
		fmt.Println(z)
	}
	fmt.Println("")
	return nil
}

func stationZoneCommand(zone string) error {
	stationStatus, err := api.ReadStationStatus()
	if err != nil {
		return err
	}

	activeStations, err := ActiveStationStatusMap(stationStatus.Data.Stations)
	if err != nil {
		return err
	}

	stationInfo, err := api.ReadStationInfo()
	if err != nil {
		return err
	}

	zoneInfo, err := InfoInZone(stationInfo.Data.Stations, zone)
	if err != nil {
		return err
	}

	details, err := EnrichStationDetails(zoneInfo, activeStations)
	if err != nil {
		return err
	}

	for _, station := range details {
		fmt.Printf("%s\n\tCap: %d\n\tBikes: %d\n\tE-Bikes: %d\n\tDocks: %d\n\tDisabled Bikes: %d\n\tDisabled Docks: %d\n\n", station.Name, station.Capacity, station.NumBikesAvailable-station.NumEBikesAvailable, station.NumEBikesAvailable, station.NumDocksAvailable, station.NumBikesDisabled, station.NumDocksDisabled)
	}

	fmt.Printf("Zone: %s, Version: %s, TTL: %d, LastUpdated: %s\n\n", zone, stationInfo.Version, stationInfo.TTL, stationInfo.LastUpdated)

	fmt.Printf("Stations Info data source: %s\n", stationInfo.Url)
	fmt.Printf("Stations Status data source: %s\n", stationStatus.Url)

	return nil
}

func StationsRun(cmd *cobra.Command, args []string) error {
	fmt.Println("")
	runZones, err := cmd.Flags().GetBool(showZonesFlag)
	if err != nil {
		return err
	}

	if runZones {
		res := stationZonesCommand()
		return res
	}

	zone, err := cmd.Flags().GetString(zoneFlag)
	if err != nil {
		return err
	}
	res := stationZoneCommand(strings.ToLower(zone))

	return res
}
