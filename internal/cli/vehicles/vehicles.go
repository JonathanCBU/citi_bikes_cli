package vehicles

import (
	"fmt"

	"github.com/JonathanCBU/citi_bike_cli/internal/api"
	"github.com/spf13/cobra"
)

const (
	typesFlag string = "types"
)

func VehiclesCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "vehicles",
		Short: "Get vehicles info",
		RunE:  VehiclesRun,
	}
	cmd.Flags().Bool(typesFlag, false, "List different vehicle types")
	return cmd
}

func vehicleTypesCommand() error {
	types, err := api.ReadVehicleTypes()
	if err != nil {
		return err
	}
	for _, t := range types.Data.VehicleTypes {
		fmt.Printf("\tID: %s, Form: %s, Prop: %s\n\n", t.VehicleTypeID, t.FormFactor, t.PropulsionType)
	}

	fmt.Println(types.Url)

	return nil
}

func VehiclesRun(cmd *cobra.Command, args []string) error {
	fmt.Println("")

	runTypes, err := cmd.Flags().GetBool(typesFlag)
	if err != nil {
		return err
	}
	if runTypes {
		return vehicleTypesCommand()
	}

	return nil
}
