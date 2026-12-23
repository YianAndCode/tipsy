package action

import (
	"fmt"
	"path/filepath"

	tplEng "github.com/YianAndCode/tipsy/internal/template"
	"github.com/YianAndCode/tipsy/internal/utils"
)

// GenerateServiceAction 生成 service 组件并更新 provider.go。
type GenerateServiceAction struct {
	gen GenerateComponent
}

// NewGenerateServiceAction 使用给定依赖构造 GenerateServiceAction。
func NewGenerateServiceAction(deps Deps) *GenerateServiceAction {
	return &GenerateServiceAction{
		gen: GenerateComponent{deps: deps.withDefaults(), kind: serviceKind{}},
	}
}

// Execute 生成 service 文件并注册 provider。
func (a *GenerateServiceAction) Execute(in GenerateComponentInput) error {
	return a.gen.Execute(in)
}

type serviceKind struct{}

func (serviceKind) label() string { return "service" }

func (serviceKind) dataKey() string { return "ServiceName" }

func (serviceKind) dir(workDir string) string {
	return filepath.Join(workDir, "internal", "service")
}

func (serviceKind) templateNeedle() string { return "internal/service/base.tpl" }

func (serviceKind) targetPath(componentDir, componentName string) string {
	snake := utils.ToSnakeCase(componentName)
	return filepath.Join(componentDir, snake, snake+"_service.go")
}

func (serviceKind) afterGenerate(g *GenerateComponent, _, componentDir, projectName, componentName string, _ *tplEng.Engine, _ map[string]string) (bool, error) {
	providerPath := filepath.Join(componentDir, "provider.go")
	return g.registerProvider(providerPath, projectName, "service", componentName, fmt.Sprintf("New%sService", componentName)), nil
}
