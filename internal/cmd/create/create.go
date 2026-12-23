package create

import (
	"github.com/YianAndCode/tipsy/internal/action"
	internalcmd "github.com/YianAndCode/tipsy/internal/cmd"
	"github.com/spf13/cobra"
)

// NewCreateCommand 创建 create 命令
func NewCreateCommand() *cobra.Command {
	var flat bool
	cmd := &cobra.Command{
		Use:   "create [project-name]",
		Short: "Create a new Gin project",
		Long: `Create a new Gin project with a standard directory structure and necessary files.
	For example:
	  tipsy create my-gin-app`,
		Args: cobra.ExactArgs(1),
		RunE: internalcmd.RunAction(func(cmd *cobra.Command, args []string) (action.Action[action.CreateInput], action.CreateInput) {
			return action.NewCreateAction(action.Deps{}), action.CreateInput{
				ProjectName: args[0],
				Flat:        flat,
			}
		}),
	}

	cmd.Flags().BoolVarP(&flat, "flat", "f", false, "Create project skeleton in current directory directly instead of creating a subdirectory")
	return cmd
}
