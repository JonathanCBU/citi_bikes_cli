package cmd

import (
	"os"

	"github.com/JonathanCBU/citi_bike_cli/internal/cli/feeds"
	"github.com/JonathanCBU/citi_bike_cli/internal/cli/stations"
	"github.com/JonathanCBU/citi_bike_cli/internal/cli/tui"
	"github.com/JonathanCBU/citi_bike_cli/internal/cli/vehicles"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{Use: "myapp"}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(feeds.FeedsCommand())
	rootCmd.AddCommand(stations.StationsCommand())
	rootCmd.AddCommand(vehicles.VehiclesCommand())
	rootCmd.AddCommand(tui.TuiCommand())
}
