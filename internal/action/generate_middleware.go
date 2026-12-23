package action

import (
	"fmt"
	"path/filepath"

	tplEng "github.com/YianAndCode/tipsy/internal/template"
	"github.com/YianAndCode/tipsy/internal/utils"
)

// GenerateMiddlewareAction 生成 middleware 组件并更新 provider.go。
type GenerateMiddlewareAction struct {
	gen GenerateComponent
}

// NewGenerateMiddlewareAction 使用给定依赖构造 GenerateMiddlewareAction。
func NewGenerateMiddlewareAction(deps Deps) *GenerateMiddlewareAction {
	return &GenerateMiddlewareAction{
		gen: GenerateComponent{deps: deps.withDefaults(), kind: middlewareKind{}},
	}
}

// Execute 生成 middleware 文件并注册 provider。
func (a *GenerateMiddlewareAction) Execute(in GenerateComponentInput) error {
	return a.gen.Execute(in)
}

type middlewareKind struct{}

func (middlewareKind) label() string { return "middleware" }

func (middlewareKind) dataKey() string { return "MiddlewareName" }

func (middlewareKind) dir(workDir string) string {
	return filepath.Join(workDir, "internal", "middleware")
}

func (middlewareKind) templateNeedle() string { return "internal/middleware/base.tpl" }

func (middlewareKind) targetPath(componentDir, componentName string) string {
	snake := utils.ToSnakeCase(componentName)
	return filepath.Join(componentDir, snake, snake+"_middleware.go")
}

func (middlewareKind) afterGenerate(g *GenerateComponent, _, componentDir, projectName, componentName string, _ *tplEng.Engine, _ map[string]string) (bool, error) {
	providerPath := filepath.Join(componentDir, "provider.go")
	return g.registerProvider(providerPath, projectName, "middleware", componentName, fmt.Sprintf("New%sMiddleware", componentName)), nil
}
