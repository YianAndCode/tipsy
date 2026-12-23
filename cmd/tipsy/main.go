package main

import (
	"fmt"
	"os"
	"runtime/debug"

	internalcmd "github.com/YianAndCode/tipsy/internal/cmd"
)

// 编译时通过 ldflags 注入
var Version = "dev"

func init() {
	if Version == "dev" {
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
			Version = info.Main.Version
		}
	}
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		if !internalcmd.IsReported(err) {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
	}
}
