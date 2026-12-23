package action

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"github.com/YianAndCode/tipsy/internal/template"
	"github.com/YianAndCode/tipsy/internal/utils"
	tplFs "github.com/YianAndCode/tipsy/template"
)

// GenerateHandlerInput 是 new handler 动作的输入。
type GenerateHandlerInput struct {
	ControllerName string
	HandlerName    string
}

// GenerateHandlerAction 向已有 controller 追加 handler，并写入对应 DTO。
type GenerateHandlerAction struct {
	deps Deps
}

// NewGenerateHandlerAction 使用给定依赖构造 GenerateHandlerAction。
func NewGenerateHandlerAction(deps Deps) *GenerateHandlerAction {
	return &GenerateHandlerAction{deps: deps.withDefaults()}
}

// Execute 在已有 controller 上生成 handler 方法及 Request/Response DTO。
func (a *GenerateHandlerAction) Execute(in GenerateHandlerInput) error {
	out := a.deps.Out

	controllerName, err := normalizeControllerName(in.ControllerName)
	if err != nil {
		fmt.Fprintf(out, "Error: %v\n", err)
		return ErrReported
	}
	handlerName, err := normalizeHandlerName(in.HandlerName)
	if err != nil {
		fmt.Fprintf(out, "Error: %v\n", err)
		return ErrReported
	}

	fmt.Fprintf(out, "Creating a new handler named %s on %sController\n", handlerName, controllerName)

	cwd, err := a.deps.workDir()
	if err != nil {
		fmt.Fprintf(out, "Error getting current working directory: %v\n", err)
		return ErrReported
	}

	projectName, err := readProjectName(cwd)
	if err != nil {
		if errors.Is(err, errProjectNameNotFound) {
			fmt.Fprintln(out, "Error: TIPSY_PROJECT_NAME not found in .tipsy.env")
			return ErrReported
		}
		fmt.Fprintf(out, "Error reading .tipsy.env file: %v\n", err)
		return ErrReported
	}

	snake := utils.ToSnakeCase(controllerName)
	controllerPath := filepath.Join(cwd, "internal", "controller", snake, snake+"_controller.go")
	dtoPath := filepath.Join(cwd, "internal", "controller", "dto", snake+".go")
	privateName := unexportIdent(handlerName)
	requestName := controllerName + handlerName + "Request"
	responseName := controllerName + handlerName + "Response"
	structName := controllerName + "Controller"

	controllerSrc, err := os.ReadFile(controllerPath)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Fprintf(out, "Error: controller %s does not exist\n", controllerPath)
			return ErrReported
		}
		fmt.Fprintf(out, "Error reading file %s: %v\n", controllerPath, err)
		return ErrReported
	}

	controllerFile, err := parseGoFile(controllerPath, controllerSrc)
	if err != nil {
		fmt.Fprintf(out, "Error parsing file %s: %v\n", controllerPath, err)
		return ErrReported
	}
	if !hasStructType(controllerFile, structName) {
		fmt.Fprintf(out, "Error: controller %s does not define %s\n", controllerPath, structName)
		return ErrReported
	}
	if hasMethod(controllerFile, handlerName) || hasMethod(controllerFile, privateName) {
		fmt.Fprintf(out, "Error: handler %s already exists on %s\n", handlerName, structName)
		return ErrReported
	}

	dtoExists := true
	dtoSrc, err := os.ReadFile(dtoPath)
	if err != nil {
		if os.IsNotExist(err) {
			dtoExists = false
			dtoSrc = nil
		} else {
			fmt.Fprintf(out, "Error reading file %s: %v\n", dtoPath, err)
			return ErrReported
		}
	}
	if dtoExists {
		dtoFile, err := parseGoFile(dtoPath, dtoSrc)
		if err != nil {
			fmt.Fprintf(out, "Error parsing file %s: %v\n", dtoPath, err)
			return ErrReported
		}
		if hasStructType(dtoFile, requestName) || hasStructType(dtoFile, responseName) {
			fmt.Fprintf(out, "Error: DTO %s or %s already exists in %s\n", requestName, responseName, dtoPath)
			return ErrReported
		}
	}

	tpl := template.New(tplFs.TemplateFS)
	if err := tpl.LoadTemplates(); err != nil {
		fmt.Fprintf(out, "Error loading templates: %v\n", err)
		return ErrReported
	}

	data := map[string]string{
		"ProjectName":        projectName,
		"ControllerName":     controllerName,
		"HandlerName":        handlerName,
		"PrivateHandlerName": privateName,
		"RequestName":        requestName,
		"ResponseName":       responseName,
	}

	handlerSrc, err := tpl.Execute("internal/controller/handler.base.tpl", data)
	if err != nil {
		fmt.Fprintf(out, "Error executing template %s: %v\n", "internal/controller/handler.base.tpl", err)
		return ErrReported
	}
	dtoTypesSrc, err := tpl.Execute("internal/controller/dto/handler.base.tpl", data)
	if err != nil {
		fmt.Fprintf(out, "Error executing template %s: %v\n", "internal/controller/dto/handler.base.tpl", err)
		return ErrReported
	}

	updatedController, err := ensureControllerImports(string(controllerSrc), projectName)
	if err != nil {
		fmt.Fprintf(out, "Error updating imports in %s: %v\n", controllerPath, err)
		return ErrReported
	}
	updatedController, err = appendAndFormat(updatedController, handlerSrc)
	if err != nil {
		fmt.Fprintf(out, "Error formatting file %s: %v\n", controllerPath, err)
		return ErrReported
	}

	var updatedDTO string
	if dtoExists {
		updatedDTO, err = appendAndFormat(string(dtoSrc), dtoTypesSrc)
		if err != nil {
			fmt.Fprintf(out, "Error formatting file %s: %v\n", dtoPath, err)
			return ErrReported
		}
	} else {
		updatedDTO, err = formatGo("package dto\n\n" + dtoTypesSrc)
		if err != nil {
			fmt.Fprintf(out, "Error formatting file %s: %v\n", dtoPath, err)
			return ErrReported
		}
	}

	if !dtoExists {
		if err := os.MkdirAll(filepath.Dir(dtoPath), 0755); err != nil {
			fmt.Fprintf(out, "Error creating directory for %s: %v\n", dtoPath, err)
			return ErrReported
		}
	}

	originalDTO := dtoSrc
	if err := os.WriteFile(dtoPath, []byte(updatedDTO), 0644); err != nil {
		fmt.Fprintf(out, "Error writing file %s: %v\n", dtoPath, err)
		return ErrReported
	}
	if err := os.WriteFile(controllerPath, []byte(updatedController), 0644); err != nil {
		fmt.Fprintf(out, "Error writing file %s: %v\n", controllerPath, err)
		if dtoExists {
			_ = os.WriteFile(dtoPath, originalDTO, 0644)
		} else {
			_ = os.Remove(dtoPath)
		}
		return ErrReported
	}

	if dtoExists {
		fmt.Fprintf(out, "Updated file: %s\n", dtoPath)
	} else {
		fmt.Fprintf(out, "Generated file: %s\n", dtoPath)
	}
	fmt.Fprintf(out, "Updated file: %s\n", controllerPath)
	return nil
}

func normalizeControllerName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("controller name cannot be empty")
	}
	name = firstLetterUpper(name)
	name = strings.TrimSuffix(name, "Controller")
	if name == "" {
		return "", errors.New("controller name cannot be empty")
	}
	if !token.IsIdentifier(name) || !ast.IsExported(name) {
		return "", fmt.Errorf("invalid controller name %q", name)
	}
	return name, nil
}

func normalizeHandlerName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("handler name cannot be empty")
	}
	name = firstLetterUpper(name)
	if !token.IsIdentifier(name) || !ast.IsExported(name) {
		return "", fmt.Errorf("invalid handler name %q", name)
	}
	return name, nil
}

func unexportIdent(s string) string {
	if s == "" {
		return s
	}
	runes := []rune(s)
	runes[0] = unicode.ToLower(runes[0])
	return string(runes)
}

func parseGoFile(path string, src []byte) (*ast.File, error) {
	fset := token.NewFileSet()
	return parser.ParseFile(fset, path, src, parser.ParseComments)
}

func hasStructType(file *ast.File, name string) bool {
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok || ts.Name.Name != name {
				continue
			}
			if _, ok := ts.Type.(*ast.StructType); ok {
				return true
			}
		}
	}
	return false
}

func hasMethod(file *ast.File, name string) bool {
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if ok && fn.Name.Name == name {
			return true
		}
	}
	return false
}

func appendAndFormat(existing, addition string) (string, error) {
	combined := strings.TrimRight(existing, "\n") + "\n\n" + strings.TrimSpace(addition) + "\n"
	return formatGo(combined)
}

func formatGo(src string) (string, error) {
	formatted, err := format.Source([]byte(src))
	if err != nil {
		return "", err
	}
	return string(formatted), nil
}

type requiredImport struct {
	path  string
	alias string
}

func ensureControllerImports(src, projectName string) (string, error) {
	required := []requiredImport{
		{path: "github.com/gin-gonic/gin"},
		{path: projectName + "/internal/contract/constant/errcode"},
		{path: projectName + "/internal/contract/error", alias: "apperr"},
		{path: projectName + "/internal/controller/dto"},
	}

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", src, parser.ParseComments)
	if err != nil {
		return "", err
	}

	existing := map[string]bool{}
	for _, imp := range file.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			return "", err
		}
		existing[path] = true
	}

	var missing []requiredImport
	for _, req := range required {
		if !existing[req.path] {
			missing = append(missing, req)
		}
	}
	if len(missing) == 0 {
		return src, nil
	}

	updated, err := insertImports(src, fset, file, missing)
	if err != nil {
		return "", err
	}
	return formatGo(updated)
}

func insertImports(src string, fset *token.FileSet, file *ast.File, missing []requiredImport) (string, error) {
	var block *ast.GenDecl
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if ok && gen.Tok == token.IMPORT {
			block = gen
			break
		}
	}

	var buf bytes.Buffer
	for _, req := range missing {
		if req.alias != "" {
			fmt.Fprintf(&buf, "\t%s %q\n", req.alias, req.path)
		} else {
			fmt.Fprintf(&buf, "\t%q\n", req.path)
		}
	}
	insert := buf.String()

	tokFile := fset.File(file.FileStart)
	if tokFile == nil {
		return "", errors.New("invalid file position")
	}

	if block != nil && block.Lparen.IsValid() {
		offset := tokFile.Offset(block.Rparen)
		if offset < 0 || offset > len(src) {
			return "", errors.New("invalid import block")
		}
		return src[:offset] + insert + src[offset:], nil
	}

	pkgEnd := tokFile.Offset(file.Name.End())
	if pkgEnd < 0 || pkgEnd > len(src) {
		return "", errors.New("invalid package clause")
	}
	return src[:pkgEnd] + "\n\nimport (\n" + insert + ")\n" + src[pkgEnd:], nil
}
