package new

import (
	"github.com/YianAndCode/tipsy/internal/action"
	internalcmd "github.com/YianAndCode/tipsy/internal/cmd"
	"github.com/spf13/cobra"
)

func newMiddlewareCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "middleware [name]",
		Short: "Create a new middleware",
		Args:  cobra.ExactArgs(1),
		RunE: internalcmd.RunAction(func(cmd *cobra.Command, args []string) (action.Action[action.GenerateComponentInput], action.GenerateComponentInput) {
			return action.NewGenerateMiddlewareAction(action.Deps{}), action.GenerateComponentInput{Name: args[0]}
		}),
	}
}
