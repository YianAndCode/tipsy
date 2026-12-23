package cmd

import (
	"errors"

	"github.com/YianAndCode/tipsy/internal/action"
	"github.com/spf13/cobra"
)

// RunAction 把 cobra 的 RunE 接到 action 层：先由 build 解析参数并构造动作，再执行。
// 业务错误返回前会关闭当前命令的 SilenceErrors/SilenceUsage，避免 cobra 再打 usage；
// 参数个数、未知 flag、未知命令等仍走 cobra 默认处理，usage 保持不变。
func RunAction[I any](build func(cmd *cobra.Command, args []string) (action.Action[I], I)) func(*cobra.Command, []string) error {
	return func(c *cobra.Command, args []string) error {
		act, in := build(c, args)
		if err := act.Execute(in); err != nil {
			c.SilenceErrors = true
			c.SilenceUsage = true
			return err
		}
		return nil
	}
}

// IsReported 判断错误是否已由业务层打印给用户。
func IsReported(err error) bool {
	return errors.Is(err, action.ErrReported)
}
