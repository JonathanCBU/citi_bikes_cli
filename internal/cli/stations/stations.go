package stations

import (
	"fmt"

	"github.com/JonathanCBU/citi_bike_cli/internal/api"
	"github.com/spf13/cobra"
)

func StationsCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stations-info",
		Short: "Get local station info",
		RunE:  StationsRun,
	}
	return cmd
}

func StationsRun(cmd *cobra.Command, args []string) error {
	stationInfo, err := api.ReadStationInfo()
	if err != nil {
		return err
	}
	fmt.Printf("Version: %s, TTL: %d, LastUpdated: %d\n", stationInfo.Version, stationInfo.TTL, stationInfo.LastUpdated)

	return nil
}
