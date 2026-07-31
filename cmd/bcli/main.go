package bcli

import (
	"os"

	"github.com/JonathanCBU/citi_bike_cli/internal/cli/feeds"
	"github.com/JonathanCBU/citi_bike_cli/internal/cli/stations"
	"github.com/JonathanCBU/citi_bike_cli/internal/cli/tui"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{Use: "bcli"}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(feeds.FeedsCommand())
	rootCmd.AddCommand(stations.StationsCommand())
	rootCmd.AddCommand(tui.TuiCommand())
}
