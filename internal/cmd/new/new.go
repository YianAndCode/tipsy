package new

import (
	"github.com/YianAndCode/tipsy/internal/action"
	internalcmd "github.com/YianAndCode/tipsy/internal/cmd"
	"github.com/spf13/cobra"
)

// NewCommand 创建 new 命令
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "new [type] [name]",
		Short: "Create a new component",
		Long: `Create a new component for your Gin project.
	Supported types: entity, repo, controller, middleware, service
	For example:
	  tipsy new entity User
	  tipsy new repo User
	  tipsy new controller UserController
	  tipsy new middleware Auth
	  tipsy new service UserService`,
		Args: cobra.ExactArgs(2),
		RunE: internalcmd.RunAction(func(cmd *cobra.Command, args []string) (action.Action[action.NewComponentInput], action.NewComponentInput) {
			return action.NewNewComponentAction(action.Deps{}), action.NewComponentInput{
				Type: args[0],
				Name: args[1],
			}
		}),
	}

	return cmd
}
