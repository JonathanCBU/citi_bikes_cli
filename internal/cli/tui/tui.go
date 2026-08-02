package tui

import (
	"fmt"
	"log"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/JonathanCBU/citi_bike_cli/internal/cache"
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
	cc, err := cache.NewCacheClient(os.Getenv("CACHE_ADDR"))
	if err != nil {
		log.Fatal(err)
	}
	defer cc.Close()

	app, err := NewApp(cc)
	if err != nil {
		return err
	}

	if _, err := tea.NewProgram(app).Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
	return nil
}
