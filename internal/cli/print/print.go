package print

import "github.com/spf13/cobra"

func PrintCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:  "print",
		RunE: printRun,
	}
	return cmd
}

func printRun(cmd *cobra.Command, args []string) error {
	return nil
}
