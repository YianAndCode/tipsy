package action

import (
	"fmt"
	"path/filepath"

	tplEng "github.com/YianAndCode/tipsy/internal/template"
	"github.com/YianAndCode/tipsy/internal/utils"
)

// GenerateRepoAction 生成 repo 组件并更新 provider.go。
type GenerateRepoAction struct {
	gen GenerateComponent
}

// NewGenerateRepoAction 使用给定依赖构造 GenerateRepoAction。
func NewGenerateRepoAction(deps Deps) *GenerateRepoAction {
	return &GenerateRepoAction{
		gen: GenerateComponent{deps: deps.withDefaults(), kind: repoKind{}},
	}
}

// Execute 生成 repo 文件并注册 provider。
func (a *GenerateRepoAction) Execute(in GenerateComponentInput) error {
	return a.gen.Execute(in)
}

type repoKind struct{}

func (repoKind) label() string { return "repo" }

func (repoKind) dataKey() string { return "RepoName" }

func (repoKind) dir(workDir string) string {
	return filepath.Join(workDir, "internal", "repo")
}

func (repoKind) templateNeedle() string { return "internal/repo/base.tpl" }

func (repoKind) targetPath(componentDir, componentName string) string {
	snake := utils.ToSnakeCase(componentName)
	return filepath.Join(componentDir, snake, snake+"_repo.go")
}

func (repoKind) afterGenerate(g *GenerateComponent, _, componentDir, projectName, componentName string, _ *tplEng.Engine, _ map[string]string) (bool, error) {
	providerPath := filepath.Join(componentDir, "provider.go")
	return g.registerProvider(providerPath, projectName, "repo", componentName, fmt.Sprintf("New%sRepo", componentName)), nil
}
