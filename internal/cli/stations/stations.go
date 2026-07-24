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
	stationInfo, err := api.ReadStationInfo()
	if err != nil {
		return err
	}

	infoMap, err := filterInfoByZone(*stationInfo, zone)
	if err != nil {
		return err
	}

	stationStatus, err := api.ReadStationStatus()
	if err != nil {
		return err
	}

	stationsMap, err := createStationsMap(*stationStatus, infoMap)
	if err != nil {
		return err
	}

	for _, station := range stationsMap {
		fmt.Printf("\t%s\n\t\tCap: %d\n\t\tBikes Available: %d\n\t\tDocks Available: %d\n\t\tDisabled Bikes: %d\n\n", station.Name, station.Capacity, station.NumVehiclesAvailable, station.NumDocksAvailable, station.NumVehiclesDisabled)
	}

	fmt.Printf("Zone: %s, Version: %s, TTL: %d, LastUpdated: %s\n\n", zone, stationInfo.Version, stationInfo.TTL, stationInfo.LastUpdated)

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
