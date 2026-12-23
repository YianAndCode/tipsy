package action

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
)

// ErrReported 表示错误已经打印给用户。main 遇到它只需以非 0 退出，不要再打印一遍。
var ErrReported = errors.New("error already reported")

// Action 是命令动作的公共抽象。I 为该动作的输入参数。
type Action[I any] interface {
	Execute(in I) error
}

// Deps 是动作的公共依赖。零值字段会在 normalize 时填上合理默认值。
type Deps struct {
	Out       io.Writer
	WorkDir   string
	GoVersion func() (string, error)
}

func (d Deps) withDefaults() Deps {
	if d.Out == nil {
		d.Out = os.Stdout
	}
	if d.GoVersion == nil {
		d.GoVersion = defaultGoVersion
	}
	return d
}

func (d Deps) workDir() (string, error) {
	if d.WorkDir != "" {
		return d.WorkDir, nil
	}
	return os.Getwd()
}

func defaultGoVersion() (string, error) {
	goVersionCmd := exec.Command("go", "version")
	goVersionOutput, err := goVersionCmd.Output()
	if err != nil {
		return "", err
	}
	// 解析 Go 版本输出，格式类似 "go version go1.20.3 darwin/amd64"
	versionStr := string(goVersionOutput)
	versionParts := strings.Split(versionStr, " ")
	goVersion := ""
	if len(versionParts) >= 3 {
		goVersion = strings.TrimPrefix(versionParts[2], "go")
	}
	return goVersion, nil
}
