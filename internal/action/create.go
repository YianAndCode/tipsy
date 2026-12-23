package action

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	tplEng "github.com/YianAndCode/tipsy/internal/template"
	tplFs "github.com/YianAndCode/tipsy/template"
)

// CreateInput 是 create 动作的输入参数。
type CreateInput struct {
	ProjectName string
	Flat        bool
}

// CreateAction 创建新的 Gin 项目骨架。
type CreateAction struct {
	deps Deps
}

// NewCreateAction 使用给定依赖构造 CreateAction。零值依赖会回落到 stdout、当前目录和本机 go version。
func NewCreateAction(deps Deps) *CreateAction {
	return &CreateAction{deps: deps.withDefaults()}
}

// Execute 渲染项目模板并写入目标目录。部分文件失败时打印错误并继续，与原命令行为一致。
func (a *CreateAction) Execute(in CreateInput) error {
	out := a.deps.Out
	projectName := in.ProjectName
	fmt.Fprintf(out, "Creating new Gin project: %s\n", projectName)

	cwd, err := a.deps.workDir()
	if err != nil {
		fmt.Fprintf(out, "Error getting current working directory: %v\n", err)
		return ErrReported
	}

	var projectDir string
	if in.Flat {
		projectDir = cwd
	} else {
		dirName := path.Base(projectName)
		projectDir = filepath.Join(cwd, dirName)
	}

	if err := os.MkdirAll(projectDir, 0755); err != nil {
		fmt.Fprintf(out, "Error creating project directory: %v\n", err)
		return ErrReported
	}

	tpl := tplEng.New(tplFs.TemplateFS)
	if err := tpl.LoadTemplates(); err != nil {
		fmt.Fprintf(out, "Error loading templates: %v\n", err)
		return ErrReported
	}

	templates := tpl.GetTemplates()

	goVersion, err := a.deps.GoVersion()
	if err != nil {
		fmt.Fprintf(out, "Error getting Go version: %v\n", err)
		return ErrReported
	}

	data := map[string]string{
		"ProjectName": projectName,
		"GoVersion":   goVersion,
	}

	for tplPath := range templates {
		// 如果模板文件名是 base.tpl 则跳过，这是用于 new 命令的
		if strings.HasSuffix(tplPath, "base.tpl") {
			continue
		}

		result, err := tpl.Execute(tplPath, data)
		if err != nil {
			fmt.Fprintf(out, "Error executing template %s: %v\n", tplPath, err)
			continue
		}

		targetPath := strings.TrimSuffix(tplPath, ".tpl")
		targetPath = filepath.Join(projectDir, targetPath)

		targetDir := filepath.Dir(targetPath)
		if err := os.MkdirAll(targetDir, 0755); err != nil {
			fmt.Fprintf(out, "Error creating directory for %s: %v\n", targetPath, err)
			continue
		}

		if err := os.WriteFile(targetPath, []byte(result), 0644); err != nil {
			fmt.Fprintf(out, "Error writing file %s: %v\n", targetPath, err)
			continue
		}

		fmt.Fprintf(out, "Generated file: %s\n", targetPath)
	}

	if in.Flat {
		fmt.Fprintf(out, "\nProject %s created successfully!\nDon't forget to exec: \tgo mod tidy\n\tcd cmd/api && wire\n", projectName)
	} else {
		dirName := path.Base(projectName)
		fmt.Fprintf(out, "\nProject %s created successfully!\nDon't forget to exec: \tcd %s && go mod tidy\n\tcd cmd/api && wire\n", projectName, dirName)
	}
	return nil
}
