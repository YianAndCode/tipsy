package new

import (
	"github.com/YianAndCode/tipsy/internal/action"
	internalcmd "github.com/YianAndCode/tipsy/internal/cmd"
	"github.com/spf13/cobra"
)

func newHandlerCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "handler <ControllerName> <HandlerName>",
		Short: "Create a new handler on an existing controller",
		Long: `Add a handler method to an existing controller and create the matching request and response DTOs.
	For example:
	  tipsy new handler User Login`,
		Args: cobra.ExactArgs(2),
		RunE: internalcmd.RunAction(func(cmd *cobra.Command, args []string) (action.Action[action.GenerateHandlerInput], action.GenerateHandlerInput) {
			return action.NewGenerateHandlerAction(action.Deps{}), action.GenerateHandlerInput{
				ControllerName: args[0],
				HandlerName:    args[1],
			}
		}),
	}
}
