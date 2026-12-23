package action

import (
	"fmt"
	"os"
	"path/filepath"

	tplEng "github.com/YianAndCode/tipsy/internal/template"
	"github.com/YianAndCode/tipsy/internal/utils"
)

// GenerateControllerAction 生成 controller 组件，并更新 provider.go 与 dto。
type GenerateControllerAction struct {
	gen GenerateComponent
}

// NewGenerateControllerAction 使用给定依赖构造 GenerateControllerAction。
func NewGenerateControllerAction(deps Deps) *GenerateControllerAction {
	return &GenerateControllerAction{
		gen: GenerateComponent{deps: deps.withDefaults(), kind: controllerKind{}},
	}
}

// Execute 生成 controller 文件、注册 provider，并按需写入 dto。
func (a *GenerateControllerAction) Execute(in GenerateComponentInput) error {
	return a.gen.Execute(in)
}

type controllerKind struct{}

func (controllerKind) label() string { return "controller" }

func (controllerKind) dataKey() string { return "ControllerName" }

func (controllerKind) dir(workDir string) string {
	return filepath.Join(workDir, "internal", "controller")
}

func (controllerKind) templateNeedle() string { return "internal/controller/base.tpl" }

func (controllerKind) targetPath(componentDir, componentName string) string {
	snake := utils.ToSnakeCase(componentName)
	return filepath.Join(componentDir, snake, snake+"_controller.go")
}

func (controllerKind) afterGenerate(g *GenerateComponent, cwd, componentDir, projectName, componentName string, tpl *tplEng.Engine, data map[string]string) (bool, error) {
	providerPath := filepath.Join(componentDir, "provider.go")
	if g.registerProvider(providerPath, projectName, "controller", componentName, fmt.Sprintf("New%sController", componentName)) {
		return true, nil
	}
	return writeControllerDTO(g, cwd, componentName, tpl, data)
}

func writeControllerDTO(g *GenerateComponent, cwd, componentName string, tpl *tplEng.Engine, data map[string]string) (bool, error) {
	out := g.deps.Out
	dtoPath := filepath.Join(cwd, "internal", "controller", "dto", fmt.Sprintf("%s.go", utils.ToSnakeCase(componentName)))
	if _, err := os.Stat(dtoPath); err == nil {
		fmt.Fprintf(out, "DTO file %s exists, skip\n", dtoPath)
		return false, nil
	} else if !os.IsNotExist(err) {
		fmt.Fprintf(out, "Error checking file %s: %v\n", dtoPath, err)
		return false, ErrReported
	}

	targetDir := filepath.Dir(dtoPath)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		fmt.Fprintf(out, "Error creating directory for %s: %v\n", dtoPath, err)
		return true, nil
	}
	result, err := tpl.Execute("internal/controller/dto/base.tpl", data)
	if err != nil {
		fmt.Fprintf(out, "Error executing template %s: %v\n", "internal/controller/dto/base.tpl", err)
		return true, nil
	}
	if err := os.WriteFile(dtoPath, []byte(result), 0644); err != nil {
		fmt.Fprintf(out, "Error writing file %s: %v\n", dtoPath, err)
		return true, nil
	}
	return false, nil
}
