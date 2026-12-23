package new

import (
	"fmt"

	"github.com/spf13/cobra"
)

// NewCommand 创建 new 父命令，并注册各组件子命令。
// 后续若增加非组件生成的子命令（例如 handler），只需在此继续 AddCommand。
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "new",
		Short: "Create a new component",
		Long: `Create a new component for your Gin project.
	Supported types: entity, repo, controller, middleware, service, handler
	For example:
	  tipsy new entity User
	  tipsy new repo User
	  tipsy new controller User
	  tipsy new middleware Auth
	  tipsy new service User
	  tipsy new handler User Login`,
		// cobra 默认只对 root 做未知子命令检查。new 作为子命令时必须自己校验，
		// 否则未知类型会落到 help。同时让命令可运行，以便参数校验生效。
		Args: unknownSubcommandArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(newEntityCommand())
	cmd.AddCommand(newRepoCommand())
	cmd.AddCommand(newControllerCommand())
	cmd.AddCommand(newMiddlewareCommand())
	cmd.AddCommand(newServiceCommand())
	cmd.AddCommand(newHandlerCommand())
	return cmd
}

func unknownSubcommandArgs(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}
	msg := fmt.Sprintf("unknown command %q for %q", args[0], cmd.CommandPath())
	if suggestions := cmd.SuggestionsFor(args[0]); len(suggestions) > 0 {
		msg += "\n\nDid you mean this?\n"
		for _, s := range suggestions {
			msg += fmt.Sprintf("\t%v\n", s)
		}
	}
	return fmt.Errorf("%s", msg)
}
