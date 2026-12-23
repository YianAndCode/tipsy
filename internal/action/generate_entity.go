package action

import (
	"path/filepath"

	tplEng "github.com/YianAndCode/tipsy/internal/template"
	"github.com/YianAndCode/tipsy/internal/utils"
)

// GenerateEntityAction 生成 entity 组件。
type GenerateEntityAction struct {
	gen GenerateComponent
}

// NewGenerateEntityAction 使用给定依赖构造 GenerateEntityAction。
func NewGenerateEntityAction(deps Deps) *GenerateEntityAction {
	return &GenerateEntityAction{
		gen: GenerateComponent{deps: deps.withDefaults(), kind: entityKind{}},
	}
}

// Execute 生成 entity 文件。
func (a *GenerateEntityAction) Execute(in GenerateComponentInput) error {
	return a.gen.Execute(in)
}

type entityKind struct{}

func (entityKind) label() string { return "entity" }

func (entityKind) dataKey() string { return "Name" }

func (entityKind) dir(workDir string) string {
	return filepath.Join(workDir, "internal", "entity")
}

func (entityKind) templateNeedle() string { return "internal/entity/base.tpl" }

func (entityKind) targetPath(componentDir, componentName string) string {
	return filepath.Join(componentDir, utils.ToSnakeCase(componentName)+".go")
}

func (entityKind) afterGenerate(*GenerateComponent, string, string, string, string, *tplEng.Engine, map[string]string) (bool, error) {
	return false, nil
}
