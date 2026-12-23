package new

import (
	"github.com/YianAndCode/tipsy/internal/action"
	internalcmd "github.com/YianAndCode/tipsy/internal/cmd"
	"github.com/spf13/cobra"
)

func newEntityCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "entity [name]",
		Short: "Create a new entity",
		Args:  cobra.ExactArgs(1),
		RunE: internalcmd.RunAction(func(cmd *cobra.Command, args []string) (action.Action[action.GenerateComponentInput], action.GenerateComponentInput) {
			return action.NewGenerateEntityAction(action.Deps{}), action.GenerateComponentInput{Name: args[0]}
		}),
	}
}
