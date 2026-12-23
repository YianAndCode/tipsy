package action

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/YianAndCode/tipsy/internal/core"
	"github.com/YianAndCode/tipsy/internal/utils"
)

var errProjectNameNotFound = errors.New("TIPSY_PROJECT_NAME not found in .tipsy.env")

// readProjectName 从 workDir/.tipsy.env 读取 TIPSY_PROJECT_NAME。
func readProjectName(workDir string) (string, error) {
	envContent, err := os.ReadFile(filepath.Join(workDir, ".tipsy.env"))
	if err != nil {
		return "", err
	}
	envLines := strings.Split(string(envContent), "\n")
	projectName := ""
	for _, line := range envLines {
		if strings.HasPrefix(line, "TIPSY_PROJECT_NAME=") {
			projectName = strings.TrimPrefix(line, "TIPSY_PROJECT_NAME=")
			break
		}
	}
	if projectName == "" {
		return "", errProjectNameNotFound
	}
	return projectName, nil
}

type providerErrorKind int

const (
	providerReadError providerErrorKind = iota + 1
	providerImportError
	providerWriteError
)

type providerError struct {
	kind providerErrorKind
	err  error
}

func (e *providerError) Error() string {
	if e.err != nil {
		return e.err.Error()
	}
	return "provider update failed"
}

func (e *providerError) Unwrap() error {
	return e.err
}

// updateProvider 在 provider.go 的 import 块和 wire.NewSet 中注册新组件。
func updateProvider(providerPath, projectName, componentName string, componentType core.ComponentType) error {
	providerContent, err := os.ReadFile(providerPath)
	if err != nil {
		return &providerError{kind: providerReadError, err: err}
	}

	lines := strings.Split(string(providerContent), "\n")

	importPath := fmt.Sprintf("\t\"%s/internal/%s/%s\"\n", projectName, componentType, utils.ToSnakeCase(componentName))
	importAdded := false
	for i, line := range lines {
		if strings.Contains(line, "import (") {
			for j := i + 1; j < len(lines); j++ {
				if lines[j] == ")" {
					lines = append(lines[:j], append([]string{importPath}, lines[j:]...)...)
					importAdded = true
					break
				}
			}
			break
		}
	}

	if !importAdded {
		return &providerError{kind: providerImportError, err: errors.New("could not find import block in provider file")}
	}

	for i, line := range lines {
		if strings.Contains(line, "wire.NewSet(") {
			for j := i + 1; j < len(lines); j++ {
				if strings.Contains(lines[j], ")") {
					newProvider := fmt.Sprintf("\t%s.%s,", utils.ToSnakeCase(componentName), core.GetProviderConstructorName(componentName, componentType))
					lines = append(lines[:j], append([]string{newProvider}, lines[j:]...)...)
					break
				}
			}
			break
		}
	}

	if err := os.WriteFile(providerPath, []byte(strings.Join(lines, "\n")), 0644); err != nil {
		return &providerError{kind: providerWriteError, err: err}
	}
	return nil
}
