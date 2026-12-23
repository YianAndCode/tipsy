package action

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateHandlerActionAddsMethodAndDTO(t *testing.T) {
	workDir := scaffoldProject(t)
	deps, _ := testDeps(t, workDir)
	if err := NewGenerateControllerAction(deps).Execute(GenerateComponentInput{Name: "Invoice"}); err != nil {
		t.Fatalf("controller: %v", err)
	}

	deps, buf := testDeps(t, workDir)
	err := NewGenerateHandlerAction(deps).Execute(GenerateHandlerInput{
		ControllerName: "Invoice",
		HandlerName:    "Create",
	})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	controllerPath := filepath.Join(workDir, "internal", "controller", "invoice", "invoice_controller.go")
	controller, err := os.ReadFile(controllerPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(controller)
	for _, want := range []string{
		"func (c *InvoiceController) Create(ctx *gin.Context) (any, error)",
		"return c.create(ctx)",
		"func (c *InvoiceController) create(ctx *gin.Context) (*dto.InvoiceCreateResponse, error)",
		"var req dto.InvoiceCreateRequest",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("controller missing %q:\n%s", want, text)
		}
	}

	dtoPath := filepath.Join(workDir, "internal", "controller", "dto", "invoice.go")
	dto, err := os.ReadFile(dtoPath)
	if err != nil {
		t.Fatal(err)
	}
	dtoText := string(dto)
	if !strings.Contains(dtoText, "type InvoiceCreateRequest struct") {
		t.Errorf("dto missing InvoiceCreateRequest:\n%s", dtoText)
	}
	if !strings.Contains(dtoText, "type InvoiceCreateResponse struct") {
		t.Errorf("dto missing InvoiceCreateResponse:\n%s", dtoText)
	}
	if !strings.Contains(dtoText, "type InvoiceSomeMethodRequest struct") {
		t.Errorf("dto lost scaffold types:\n%s", dtoText)
	}

	out := buf.String()
	if !strings.Contains(out, "Creating a new handler named Create on InvoiceController\n") {
		t.Errorf("stdout = %q", out)
	}
	if !strings.Contains(out, "Updated file: "+controllerPath) {
		t.Errorf("stdout = %q", out)
	}
}

func TestGenerateHandlerActionAcceptsControllerSuffix(t *testing.T) {
	workDir := scaffoldProject(t)
	deps, _ := testDeps(t, workDir)
	if err := NewGenerateControllerAction(deps).Execute(GenerateComponentInput{Name: "Invoice"}); err != nil {
		t.Fatal(err)
	}

	deps, _ = testDeps(t, workDir)
	if err := NewGenerateHandlerAction(deps).Execute(GenerateHandlerInput{
		ControllerName: "InvoiceController",
		HandlerName:    "create",
	}); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	controller, err := os.ReadFile(filepath.Join(workDir, "internal", "controller", "invoice", "invoice_controller.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(controller), "func (c *InvoiceController) Create(") {
		t.Errorf("expected Create handler:\n%s", controller)
	}
}

func TestGenerateHandlerActionMissingController(t *testing.T) {
	workDir := scaffoldProject(t)
	deps, buf := testDeps(t, workDir)

	err := NewGenerateHandlerAction(deps).Execute(GenerateHandlerInput{
		ControllerName: "Invoice",
		HandlerName:    "Create",
	})
	if err != ErrReported {
		t.Fatalf("Execute() error = %v, want ErrReported", err)
	}
	path := filepath.Join(workDir, "internal", "controller", "invoice", "invoice_controller.go")
	if !strings.Contains(buf.String(), "Error: controller "+path+" does not exist\n") {
		t.Errorf("stdout = %q", buf.String())
	}
	if _, err := os.Stat(filepath.Join(workDir, "internal", "controller", "dto", "invoice.go")); !os.IsNotExist(err) {
		t.Fatal("missing controller should not create dto file")
	}
}

func TestGenerateHandlerActionAlreadyExists(t *testing.T) {
	workDir := scaffoldProject(t)
	deps, _ := testDeps(t, workDir)
	if err := NewGenerateControllerAction(deps).Execute(GenerateComponentInput{Name: "Invoice"}); err != nil {
		t.Fatal(err)
	}
	if err := NewGenerateHandlerAction(deps).Execute(GenerateHandlerInput{ControllerName: "Invoice", HandlerName: "Create"}); err != nil {
		t.Fatal(err)
	}

	controllerPath := filepath.Join(workDir, "internal", "controller", "invoice", "invoice_controller.go")
	dtoPath := filepath.Join(workDir, "internal", "controller", "dto", "invoice.go")
	beforeController, err := os.ReadFile(controllerPath)
	if err != nil {
		t.Fatal(err)
	}
	beforeDTO, err := os.ReadFile(dtoPath)
	if err != nil {
		t.Fatal(err)
	}

	deps, buf := testDeps(t, workDir)
	err = NewGenerateHandlerAction(deps).Execute(GenerateHandlerInput{ControllerName: "Invoice", HandlerName: "Create"})
	if err != ErrReported {
		t.Fatalf("Execute() error = %v, want ErrReported", err)
	}
	if !strings.Contains(buf.String(), "Error: handler Create already exists on InvoiceController\n") {
		t.Errorf("stdout = %q", buf.String())
	}

	afterController, _ := os.ReadFile(controllerPath)
	afterDTO, _ := os.ReadFile(dtoPath)
	if string(afterController) != string(beforeController) {
		t.Error("repeated handler generation modified controller file")
	}
	if string(afterDTO) != string(beforeDTO) {
		t.Error("repeated handler generation modified dto file")
	}
}

func TestGenerateHandlerActionCreatesMissingDTOFile(t *testing.T) {
	workDir := scaffoldProject(t)
	deps, _ := testDeps(t, workDir)
	if err := NewGenerateControllerAction(deps).Execute(GenerateComponentInput{Name: "Invoice"}); err != nil {
		t.Fatal(err)
	}
	dtoPath := filepath.Join(workDir, "internal", "controller", "dto", "invoice.go")
	if err := os.Remove(dtoPath); err != nil {
		t.Fatal(err)
	}

	deps, buf := testDeps(t, workDir)
	if err := NewGenerateHandlerAction(deps).Execute(GenerateHandlerInput{ControllerName: "Invoice", HandlerName: "Create"}); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	dto, err := os.ReadFile(dtoPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(dto), "package dto") {
		t.Errorf("created dto missing package clause:\n%s", dto)
	}
	if !strings.Contains(string(dto), "type InvoiceCreateRequest struct") {
		t.Errorf("created dto missing InvoiceCreateRequest:\n%s", dto)
	}
	if !strings.Contains(buf.String(), "Generated file: "+dtoPath+"\n") {
		t.Errorf("stdout = %q", buf.String())
	}
}

func TestGenerateHandlerActionDTONamesExist(t *testing.T) {
	workDir := scaffoldProject(t)
	deps, _ := testDeps(t, workDir)
	if err := NewGenerateControllerAction(deps).Execute(GenerateComponentInput{Name: "Invoice"}); err != nil {
		t.Fatal(err)
	}
	dtoPath := filepath.Join(workDir, "internal", "controller", "dto", "invoice.go")
	if err := os.WriteFile(dtoPath, []byte("package dto\n\ntype InvoiceCreateRequest struct{}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	controllerPath := filepath.Join(workDir, "internal", "controller", "invoice", "invoice_controller.go")
	beforeController, err := os.ReadFile(controllerPath)
	if err != nil {
		t.Fatal(err)
	}

	deps, buf := testDeps(t, workDir)
	err = NewGenerateHandlerAction(deps).Execute(GenerateHandlerInput{ControllerName: "Invoice", HandlerName: "Create"})
	if err != ErrReported {
		t.Fatalf("Execute() error = %v, want ErrReported", err)
	}
	if !strings.Contains(buf.String(), "Error: DTO InvoiceCreateRequest or InvoiceCreateResponse already exists in "+dtoPath+"\n") {
		t.Errorf("stdout = %q", buf.String())
	}
	afterController, _ := os.ReadFile(controllerPath)
	if string(afterController) != string(beforeController) {
		t.Error("existing DTO names should leave controller unchanged")
	}
}

func TestGenerateHandlerActionEmptyNames(t *testing.T) {
	workDir := scaffoldProject(t)
	deps, buf := testDeps(t, workDir)

	err := NewGenerateHandlerAction(deps).Execute(GenerateHandlerInput{})
	if err != ErrReported {
		t.Fatalf("Execute() error = %v, want ErrReported", err)
	}
	if buf.String() != "Error: controller name cannot be empty\n" {
		t.Errorf("stdout = %q", buf.String())
	}
}

func TestGenerateTwoControllersAndHandlersBuild(t *testing.T) {
	workDir := scaffoldProject(t)
	deps, _ := testDeps(t, workDir)

	if err := NewGenerateControllerAction(deps).Execute(GenerateComponentInput{Name: "Invoice"}); err != nil {
		t.Fatalf("invoice controller: %v", err)
	}
	if err := NewGenerateControllerAction(deps).Execute(GenerateComponentInput{Name: "Order"}); err != nil {
		t.Fatalf("order controller: %v", err)
	}
	if err := NewGenerateHandlerAction(deps).Execute(GenerateHandlerInput{ControllerName: "Invoice", HandlerName: "Create"}); err != nil {
		t.Fatalf("invoice handler: %v", err)
	}
	if err := NewGenerateHandlerAction(deps).Execute(GenerateHandlerInput{ControllerName: "Order", HandlerName: "List"}); err != nil {
		t.Fatalf("order handler: %v", err)
	}

	invoiceDTO, err := os.ReadFile(filepath.Join(workDir, "internal", "controller", "dto", "invoice.go"))
	if err != nil {
		t.Fatal(err)
	}
	orderDTO, err := os.ReadFile(filepath.Join(workDir, "internal", "controller", "dto", "order.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(invoiceDTO), "type InvoiceSomeMethodRequest struct") {
		t.Errorf("invoice dto:\n%s", invoiceDTO)
	}
	if !strings.Contains(string(orderDTO), "type OrderSomeMethodRequest struct") {
		t.Errorf("order dto:\n%s", orderDTO)
	}

	runCmd(t, workDir, "go", "mod", "tidy")
	runCmd(t, filepath.Join(workDir, "cmd", "api"), "go", "run", "github.com/google/wire/cmd/wire@v0.7.0")
	runCmd(t, workDir, "go", "build", "./...")
}

func runCmd(t *testing.T, dir, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
	}
}
