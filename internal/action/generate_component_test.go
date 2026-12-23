package action

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func scaffoldProject(t *testing.T) string {
	t.Helper()
	workDir := t.TempDir()
	deps, _ := testDeps(t, workDir)
	if err := NewCreateAction(deps).Execute(CreateInput{ProjectName: "demo-app", Flat: true}); err != nil {
		t.Fatalf("scaffold create: %v", err)
	}
	return workDir
}

func TestGenerateEntityAction(t *testing.T) {
	workDir := scaffoldProject(t)
	deps, buf := testDeps(t, workDir)

	err := NewGenerateEntityAction(deps).Execute(GenerateComponentInput{Name: "order"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	path := filepath.Join(workDir, "internal", "entity", "order.go")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "type Order struct") {
		t.Errorf("entity file missing type Order: %s", content)
	}
	want := "Creating a new entity named Order\nGenerated file: " + path + "\n"
	if buf.String() != want {
		t.Errorf("stdout = %q, want %q", buf.String(), want)
	}
}

func TestGenerateRepoActionUpdatesProvider(t *testing.T) {
	workDir := scaffoldProject(t)
	deps, buf := testDeps(t, workDir)

	err := NewGenerateRepoAction(deps).Execute(GenerateComponentInput{Name: "Order"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	repoFile := filepath.Join(workDir, "internal", "repo", "order", "order_repo.go")
	if _, err := os.Stat(repoFile); err != nil {
		t.Fatal(err)
	}
	provider, err := os.ReadFile(filepath.Join(workDir, "internal", "repo", "provider.go"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(provider)
	if !strings.Contains(text, `"demo-app/internal/repo/order"`) {
		t.Errorf("provider missing import:\n%s", text)
	}
	if !strings.Contains(text, "order.NewOrderRepo,") {
		t.Errorf("provider missing constructor:\n%s", text)
	}
	if !strings.Contains(buf.String(), "Generated file: "+repoFile) {
		t.Errorf("stdout = %q", buf.String())
	}
}

func TestGenerateControllerActionCreatesDTO(t *testing.T) {
	workDir := scaffoldProject(t)
	deps, _ := testDeps(t, workDir)

	err := NewGenerateControllerAction(deps).Execute(GenerateComponentInput{Name: "Invoice"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(workDir, "internal", "controller", "invoice", "invoice_controller.go")); err != nil {
		t.Fatal(err)
	}
	dtoPath := filepath.Join(workDir, "internal", "controller", "dto", "invoice.go")
	dto, err := os.ReadFile(dtoPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(dto), "type InvoiceSomeMethodRequest struct") {
		t.Errorf("dto missing InvoiceSomeMethodRequest:\n%s", dto)
	}
	if !strings.Contains(string(dto), "type InvoiceSomeMethodResponse struct") {
		t.Errorf("dto missing InvoiceSomeMethodResponse:\n%s", dto)
	}
	controller, err := os.ReadFile(filepath.Join(workDir, "internal", "controller", "invoice", "invoice_controller.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(controller), "dto.InvoiceSomeMethodRequest") {
		t.Errorf("controller missing InvoiceSomeMethodRequest:\n%s", controller)
	}
	provider, err := os.ReadFile(filepath.Join(workDir, "internal", "controller", "provider.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(provider), "invoice.NewInvoiceController,") {
		t.Errorf("provider missing constructor:\n%s", provider)
	}
}

func TestGenerateControllerActionSkipsExistingDTO(t *testing.T) {
	workDir := scaffoldProject(t)
	dtoPath := filepath.Join(workDir, "internal", "controller", "dto", "invoice.go")
	if err := os.WriteFile(dtoPath, []byte("package dto\n"), 0644); err != nil {
		t.Fatal(err)
	}
	deps, buf := testDeps(t, workDir)

	err := NewGenerateControllerAction(deps).Execute(GenerateComponentInput{Name: "Invoice"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !strings.Contains(buf.String(), "DTO file "+dtoPath+" exists, skip\n") {
		t.Errorf("expected dto skip message, got:\n%s", buf.String())
	}
}

func TestGenerateMiddlewareAndServiceActions(t *testing.T) {
	workDir := scaffoldProject(t)
	deps, _ := testDeps(t, workDir)

	if err := NewGenerateMiddlewareAction(deps).Execute(GenerateComponentInput{Name: "Cors"}); err != nil {
		t.Fatalf("middleware: %v", err)
	}
	if _, err := os.Stat(filepath.Join(workDir, "internal", "middleware", "cors", "cors_middleware.go")); err != nil {
		t.Fatal(err)
	}

	if err := NewGenerateServiceAction(deps).Execute(GenerateComponentInput{Name: "Payment"}); err != nil {
		t.Fatalf("service: %v", err)
	}
	if _, err := os.Stat(filepath.Join(workDir, "internal", "service", "payment", "payment_service.go")); err != nil {
		t.Fatal(err)
	}
}

func TestGenerateComponentEmptyName(t *testing.T) {
	workDir := scaffoldProject(t)
	deps, buf := testDeps(t, workDir)

	err := NewGenerateEntityAction(deps).Execute(GenerateComponentInput{Name: ""})
	if err != ErrReported {
		t.Fatalf("Execute() error = %v, want ErrReported", err)
	}
	if buf.String() != "Error: component name cannot be empty\n" {
		t.Errorf("stdout = %q", buf.String())
	}
}

func TestGenerateComponentMissingEnv(t *testing.T) {
	workDir := t.TempDir()
	deps, buf := testDeps(t, workDir)

	err := NewGenerateEntityAction(deps).Execute(GenerateComponentInput{Name: "User"})
	if err != ErrReported {
		t.Fatalf("Execute() error = %v, want ErrReported", err)
	}
	out := buf.String()
	if !strings.HasPrefix(out, "Creating a new entity named User\n") {
		t.Errorf("stdout = %q", out)
	}
	if !strings.Contains(out, "Error reading .tipsy.env file:") {
		t.Errorf("stdout = %q", out)
	}
}

func TestGenerateComponentMissingProjectName(t *testing.T) {
	workDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(workDir, ".tipsy.env"), []byte("FOO=bar\n"), 0644); err != nil {
		t.Fatal(err)
	}
	deps, buf := testDeps(t, workDir)

	err := NewGenerateEntityAction(deps).Execute(GenerateComponentInput{Name: "User"})
	if err != ErrReported {
		t.Fatalf("Execute() error = %v, want ErrReported", err)
	}
	want := "Creating a new entity named User\nError: TIPSY_PROJECT_NAME not found in .tipsy.env\n"
	if buf.String() != want {
		t.Errorf("stdout = %q, want %q", buf.String(), want)
	}
}

func TestGenerateEntityActionAlreadyExists(t *testing.T) {
	workDir := scaffoldProject(t)
	deps, _ := testDeps(t, workDir)
	if err := NewGenerateEntityAction(deps).Execute(GenerateComponentInput{Name: "Order"}); err != nil {
		t.Fatal(err)
	}

	deps, buf := testDeps(t, workDir)
	err := NewGenerateEntityAction(deps).Execute(GenerateComponentInput{Name: "Order"})
	if err != ErrReported {
		t.Fatalf("Execute() error = %v, want ErrReported", err)
	}
	path := filepath.Join(workDir, "internal", "entity", "order.go")
	want := "Creating a new entity named Order\nError: " + path + " already exists\n"
	if buf.String() != want {
		t.Errorf("stdout = %q, want %q", buf.String(), want)
	}
}

func TestGenerateRepoActionMissingProviderContinues(t *testing.T) {
	workDir := scaffoldProject(t)
	if err := os.Remove(filepath.Join(workDir, "internal", "repo", "provider.go")); err != nil {
		t.Fatal(err)
	}
	deps, buf := testDeps(t, workDir)

	err := NewGenerateRepoAction(deps).Execute(GenerateComponentInput{Name: "Order"})
	if err != nil {
		t.Fatalf("partial provider failure should still succeed, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(workDir, "internal", "repo", "order", "order_repo.go")); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "Error reading provider file:") {
		t.Errorf("stdout = %q", buf.String())
	}
}
