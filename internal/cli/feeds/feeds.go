package feeds

import (
	"fmt"

	"github.com/JonathanCBU/citi_bike_cli/internal/api"
	"github.com/spf13/cobra"
)

func FeedsCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "feeds",
		Short: "Get citi bike info feeds",
		RunE:  FeedsRun,
	}
	return cmd
}

func FeedsRun(cmd *cobra.Command, args []string) error {
	feeds, err := api.ReadGbfs()
	if err != nil {
		return err
	}
	fmt.Printf("Version: %s, TTL: %d, LastUpdated: %d\n", feeds.Version, feeds.TTL, feeds.LastUpdated)

	for lang, langFeeds := range feeds.Data {
		fmt.Printf("\nLanguage: %s\n", lang)
		for _, feed := range langFeeds.Feeds {
			fmt.Printf("  %-25s %s\n", feed.Name, feed.URL)
		}
	}
	return nil
}
