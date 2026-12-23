package new

import (
	"github.com/YianAndCode/tipsy/internal/action"
	internalcmd "github.com/YianAndCode/tipsy/internal/cmd"
	"github.com/spf13/cobra"
)

func newServiceCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "service [name]",
		Short: "Create a new service",
		Args:  cobra.ExactArgs(1),
		RunE: internalcmd.RunAction(func(cmd *cobra.Command, args []string) (action.Action[action.GenerateComponentInput], action.GenerateComponentInput) {
			return action.NewGenerateServiceAction(action.Deps{}), action.GenerateComponentInput{Name: args[0]}
		}),
	}
}
