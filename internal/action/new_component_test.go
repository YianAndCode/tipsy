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

func TestNewComponentActionEntity(t *testing.T) {
	workDir := scaffoldProject(t)
	deps, buf := testDeps(t, workDir)

	err := NewNewComponentAction(deps).Execute(NewComponentInput{Type: "entity", Name: "order"})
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

func TestNewComponentActionRepoUpdatesProvider(t *testing.T) {
	workDir := scaffoldProject(t)
	deps, buf := testDeps(t, workDir)

	err := NewNewComponentAction(deps).Execute(NewComponentInput{Type: "repo", Name: "Order"})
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

func TestNewComponentActionControllerCreatesDTO(t *testing.T) {
	workDir := scaffoldProject(t)
	deps, _ := testDeps(t, workDir)

	err := NewNewComponentAction(deps).Execute(NewComponentInput{Type: "controller", Name: "Invoice"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(workDir, "internal", "controller", "invoice", "invoice_controller.go")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(workDir, "internal", "controller", "dto", "invoice.go")); err != nil {
		t.Fatal(err)
	}
}

func TestNewComponentActionControllerSkipsExistingDTO(t *testing.T) {
	workDir := scaffoldProject(t)
	dtoPath := filepath.Join(workDir, "internal", "controller", "dto", "invoice.go")
	if err := os.WriteFile(dtoPath, []byte("package dto\n"), 0644); err != nil {
		t.Fatal(err)
	}
	deps, buf := testDeps(t, workDir)

	err := NewNewComponentAction(deps).Execute(NewComponentInput{Type: "controller", Name: "Invoice"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !strings.Contains(buf.String(), "DTO file "+dtoPath+" exists, skip\n") {
		t.Errorf("expected dto skip message, got:\n%s", buf.String())
	}
}

func TestNewComponentActionMiddlewareAndService(t *testing.T) {
	workDir := scaffoldProject(t)
	deps, _ := testDeps(t, workDir)
	act := NewNewComponentAction(deps)

	if err := act.Execute(NewComponentInput{Type: "middleware", Name: "Cors"}); err != nil {
		t.Fatalf("middleware: %v", err)
	}
	if _, err := os.Stat(filepath.Join(workDir, "internal", "middleware", "cors", "cors_middleware.go")); err != nil {
		t.Fatal(err)
	}

	if err := act.Execute(NewComponentInput{Type: "service", Name: "Payment"}); err != nil {
		t.Fatalf("service: %v", err)
	}
	if _, err := os.Stat(filepath.Join(workDir, "internal", "service", "payment", "payment_service.go")); err != nil {
		t.Fatal(err)
	}
}

func TestNewComponentActionInvalidType(t *testing.T) {
	workDir := scaffoldProject(t)
	deps, buf := testDeps(t, workDir)

	err := NewNewComponentAction(deps).Execute(NewComponentInput{Type: "foo", Name: "User"})
	if err != ErrReported {
		t.Fatalf("Execute() error = %v, want ErrReported", err)
	}
	want := "Error: unsupported component type 'foo'. Supported types are: entity, repo, controller, middleware, service\n"
	if buf.String() != want {
		t.Errorf("stdout = %q, want %q", buf.String(), want)
	}
}

func TestNewComponentActionEmptyName(t *testing.T) {
	workDir := scaffoldProject(t)
	deps, buf := testDeps(t, workDir)

	err := NewNewComponentAction(deps).Execute(NewComponentInput{Type: "entity", Name: ""})
	if err != ErrReported {
		t.Fatalf("Execute() error = %v, want ErrReported", err)
	}
	if buf.String() != "Error: component name cannot be empty\n" {
		t.Errorf("stdout = %q", buf.String())
	}
}

func TestNewComponentActionMissingEnv(t *testing.T) {
	workDir := t.TempDir()
	deps, buf := testDeps(t, workDir)

	err := NewNewComponentAction(deps).Execute(NewComponentInput{Type: "entity", Name: "User"})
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

func TestNewComponentActionMissingProjectName(t *testing.T) {
	workDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(workDir, ".tipsy.env"), []byte("FOO=bar\n"), 0644); err != nil {
		t.Fatal(err)
	}
	deps, buf := testDeps(t, workDir)

	err := NewNewComponentAction(deps).Execute(NewComponentInput{Type: "entity", Name: "User"})
	if err != ErrReported {
		t.Fatalf("Execute() error = %v, want ErrReported", err)
	}
	want := "Creating a new entity named User\nError: TIPSY_PROJECT_NAME not found in .tipsy.env\n"
	if buf.String() != want {
		t.Errorf("stdout = %q, want %q", buf.String(), want)
	}
}

func TestNewComponentActionAlreadyExists(t *testing.T) {
	workDir := scaffoldProject(t)
	deps, _ := testDeps(t, workDir)
	if err := NewNewComponentAction(deps).Execute(NewComponentInput{Type: "entity", Name: "Order"}); err != nil {
		t.Fatal(err)
	}

	deps, buf := testDeps(t, workDir)
	err := NewNewComponentAction(deps).Execute(NewComponentInput{Type: "entity", Name: "Order"})
	if err != ErrReported {
		t.Fatalf("Execute() error = %v, want ErrReported", err)
	}
	path := filepath.Join(workDir, "internal", "entity", "order.go")
	want := "Creating a new entity named Order\nError: " + path + " already exists\n"
	if buf.String() != want {
		t.Errorf("stdout = %q, want %q", buf.String(), want)
	}
}

func TestNewComponentActionMissingProviderContinues(t *testing.T) {
	workDir := scaffoldProject(t)
	if err := os.Remove(filepath.Join(workDir, "internal", "repo", "provider.go")); err != nil {
		t.Fatal(err)
	}
	deps, buf := testDeps(t, workDir)

	err := NewNewComponentAction(deps).Execute(NewComponentInput{Type: "repo", Name: "Order"})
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
