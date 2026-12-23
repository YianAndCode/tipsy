package action

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tplEng "github.com/YianAndCode/tipsy/internal/template"
	tplFs "github.com/YianAndCode/tipsy/template"
)

// GenerateComponentInput 是组件生成动作的输入。类型由具体子命令选定，这里只传名称。
type GenerateComponentInput struct {
	Name string
}

// componentKind 描述某一种组件与共用生成流程的差异。
type componentKind interface {
	label() string
	dataKey() string
	dir(workDir string) string
	templateNeedle() string
	targetPath(componentDir, componentName string) string
	afterGenerate(g *GenerateComponent, cwd, componentDir, projectName, componentName string, tpl *tplEng.Engine, data map[string]string) (continueLoop bool, err error)
}

// GenerateComponent 执行所有组件类型共用的生成流程。
type GenerateComponent struct {
	deps Deps
	kind componentKind
}

func firstLetterUpper(s string) string {
	return strings.ToUpper(s[:1]) + s[1:]
}

// Execute 拒绝空名称，渲染匹配的 base.tpl 并写入目标文件。
// 部分失败仍打印后 continue，最终返回成功，与原先行为一致。
func (g *GenerateComponent) Execute(in GenerateComponentInput) error {
	out := g.deps.Out

	if in.Name == "" {
		fmt.Fprintln(out, "Error: component name cannot be empty")
		return ErrReported
	}
	componentName := firstLetterUpper(in.Name)

	fmt.Fprintf(out, "Creating a new %s named %s\n", g.kind.label(), componentName)

	cwd, err := g.deps.workDir()
	if err != nil {
		fmt.Fprintf(out, "Error getting current working directory: %v\n", err)
		return ErrReported
	}
	componentDir := g.kind.dir(cwd)

	projectName, err := readProjectName(cwd)
	if err != nil {
		if errors.Is(err, errProjectNameNotFound) {
			fmt.Fprintln(out, "Error: TIPSY_PROJECT_NAME not found in .tipsy.env")
			return ErrReported
		}
		fmt.Fprintf(out, "Error reading .tipsy.env file: %v\n", err)
		return ErrReported
	}

	tpl := tplEng.New(tplFs.TemplateFS)
	if err := tpl.LoadTemplates(); err != nil {
		fmt.Fprintf(out, "Error loading templates: %v\n", err)
		return ErrReported
	}

	templates := tpl.GetTemplates()

	var matchedTemplates []string
	for tplPath := range templates {
		if strings.Contains(tplPath, g.kind.templateNeedle()) {
			matchedTemplates = append(matchedTemplates, tplPath)
		}
	}

	if len(matchedTemplates) == 0 {
		fmt.Fprintf(out, "No templates found for component type: %s\n", g.kind.label())
		return ErrReported
	}

	data := map[string]string{
		"ProjectName":    projectName,
		g.kind.dataKey(): componentName,
	}

	for _, tplPath := range matchedTemplates {
		if !strings.HasSuffix(tplPath, "base.tpl") {
			continue
		}

		targetPath := g.kind.targetPath(componentDir, componentName)

		if _, err := os.Stat(targetPath); err == nil {
			fmt.Fprintf(out, "Error: %s already exists\n", targetPath)
			return ErrReported
		} else if !os.IsNotExist(err) {
			fmt.Fprintf(out, "Error checking file %s: %v\n", targetPath, err)
			return ErrReported
		}

		targetDir := filepath.Dir(targetPath)
		if err := os.MkdirAll(targetDir, 0755); err != nil {
			fmt.Fprintf(out, "Error creating directory for %s: %v\n", targetPath, err)
			continue
		}

		result, err := tpl.Execute(tplPath, data)
		if err != nil {
			fmt.Fprintf(out, "Error executing template %s: %v\n", tplPath, err)
			continue
		}

		if err := os.WriteFile(targetPath, []byte(result), 0644); err != nil {
			fmt.Fprintf(out, "Error writing file %s: %v\n", targetPath, err)
			continue
		}

		fmt.Fprintf(out, "Generated file: %s\n", targetPath)

		continueLoop, err := g.kind.afterGenerate(g, cwd, componentDir, projectName, componentName, tpl, data)
		if err != nil {
			return err
		}
		if continueLoop {
			continue
		}
	}
	return nil
}

func (g *GenerateComponent) registerProvider(providerPath, projectName, componentType, componentName, constructorName string) (continueLoop bool) {
	out := g.deps.Out
	if err := updateProvider(providerPath, projectName, componentType, componentName, constructorName); err != nil {
		var perr *providerError
		if errors.As(err, &perr) {
			switch perr.kind {
			case providerReadError:
				fmt.Fprintf(out, "Error reading provider file: %v\n", perr.err)
				return true
			case providerImportError:
				fmt.Fprintf(out, "Error: could not find import block in provider file\n")
				return true
			case providerWriteError:
				fmt.Fprintf(out, "Error updating provider file: %v\n", perr.err)
				return false
			}
		}
		fmt.Fprintf(out, "Error reading provider file: %v\n", err)
		return true
	}
	return false
}
