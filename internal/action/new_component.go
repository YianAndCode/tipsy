package action

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/YianAndCode/tipsy/internal/core"
	tplEng "github.com/YianAndCode/tipsy/internal/template"
	"github.com/YianAndCode/tipsy/internal/utils"
	tplFs "github.com/YianAndCode/tipsy/template"
)

// NewComponentInput 是 new 动作的输入参数。
type NewComponentInput struct {
	Type string
	Name string
}

// NewComponentAction 在现有项目中生成组件。
type NewComponentAction struct {
	deps Deps
}

// NewNewComponentAction 使用给定依赖构造 NewComponentAction。
func NewNewComponentAction(deps Deps) *NewComponentAction {
	return &NewComponentAction{deps: deps.withDefaults()}
}

func firstLetterUpper(s string) string {
	return strings.ToUpper(s[:1]) + s[1:]
}

// Execute 按组件类型渲染模板、写入文件，并在需要时更新 provider.go。
// 部分失败（打印后 continue）保持原样，最终仍返回成功。
func (a *NewComponentAction) Execute(in NewComponentInput) error {
	out := a.deps.Out
	componentTypeStr := in.Type

	if in.Name == "" {
		fmt.Fprintln(out, "Error: component name cannot be empty")
		return ErrReported
	}
	componentName := firstLetterUpper(in.Name)

	if !core.IsValidComponent(componentTypeStr) {
		fmt.Fprintf(out, "Error: unsupported component type '%s'. Supported types are: entity, repo, controller, middleware, service\n", componentTypeStr)
		return ErrReported
	}

	fmt.Fprintf(out, "Creating a new %s named %s\n", componentTypeStr, componentName)

	componentType := core.GetComponentType(componentTypeStr)

	cwd, err := a.deps.workDir()
	if err != nil {
		fmt.Fprintf(out, "Error getting current working directory: %v\n", err)
		return ErrReported
	}
	componentDir := core.GetComponentDir(cwd, componentType)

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
		if strings.Contains(tplPath, fmt.Sprintf("%s/base.tpl", core.GetComponentDir("", componentType))) {
			matchedTemplates = append(matchedTemplates, tplPath)
		}
	}

	if len(matchedTemplates) == 0 {
		fmt.Fprintf(out, "No templates found for component type: %s\n", componentType)
		return ErrReported
	}

	data := map[string]string{
		"ProjectName": projectName,
	}

	switch componentType {
	case core.Entity:
		data["Name"] = componentName
	case core.Repo:
		data["RepoName"] = componentName
	case core.Controller:
		data["ControllerName"] = componentName
	case core.Middleware:
		data["MiddlewareName"] = componentName
	case core.Service:
		data["ServiceName"] = componentName
	}

	for _, tplPath := range matchedTemplates {
		if !strings.HasSuffix(tplPath, "base.tpl") {
			continue
		}

		var targetPath string
		switch componentType {
		case core.Entity:
			targetPath = filepath.Join(componentDir, utils.ToSnakeCase(componentName)+".go")
		case core.Repo:
			targetPath = filepath.Join(componentDir, utils.ToSnakeCase(componentName), utils.ToSnakeCase(componentName)+"_repo.go")
		case core.Controller:
			targetPath = filepath.Join(componentDir, utils.ToSnakeCase(componentName), utils.ToSnakeCase(componentName)+"_controller.go")
		case core.Middleware:
			targetPath = filepath.Join(componentDir, utils.ToSnakeCase(componentName), utils.ToSnakeCase(componentName)+"_middleware.go")
		case core.Service:
			targetPath = filepath.Join(componentDir, utils.ToSnakeCase(componentName), utils.ToSnakeCase(componentName)+"_service.go")
		}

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

		if componentType != core.Entity {
			providerPath := filepath.Join(componentDir, "provider.go")
			if err := updateProvider(providerPath, projectName, componentName, componentType); err != nil {
				var perr *providerError
				if errors.As(err, &perr) {
					switch perr.kind {
					case providerReadError:
						fmt.Fprintf(out, "Error reading provider file: %v\n", perr.err)
						continue
					case providerImportError:
						fmt.Fprintf(out, "Error: could not find import block in provider file\n")
						continue
					case providerWriteError:
						fmt.Fprintf(out, "Error updating provider file: %v\n", perr.err)
					}
				} else {
					fmt.Fprintf(out, "Error reading provider file: %v\n", err)
					continue
				}
			}
		}

		if componentType == core.Controller {
			dtoPath := filepath.Join(cwd, "internal", "controller", "dto", fmt.Sprintf("%s.go", utils.ToSnakeCase(componentName)))
			if _, err := os.Stat(dtoPath); err == nil {
				fmt.Fprintf(out, "DTO file %s exists, skip\n", dtoPath)
			} else if !os.IsNotExist(err) {
				fmt.Fprintf(out, "Error checking file %s: %v\n", dtoPath, err)
				return ErrReported
			} else {
				targetDir := filepath.Dir(dtoPath)
				if err := os.MkdirAll(targetDir, 0755); err != nil {
					fmt.Fprintf(out, "Error creating directory for %s: %v\n", dtoPath, err)
					continue
				}
				result, err := tpl.Execute("internal/controller/dto/base.tpl", data)
				if err != nil {
					fmt.Fprintf(out, "Error executing template %s: %v\n", "internal/controller/dto/base.tpl", err)
					continue
				}
				if err := os.WriteFile(dtoPath, []byte(result), 0644); err != nil {
					fmt.Fprintf(out, "Error writing file %s: %v\n", dtoPath, err)
					continue
				}
			}
		}
	}
	return nil
}
