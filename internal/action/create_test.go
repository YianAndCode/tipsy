package action

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testDeps(t *testing.T, workDir string) (Deps, *bytes.Buffer) {
	t.Helper()
	var buf bytes.Buffer
	return Deps{
		Out:     &buf,
		WorkDir: workDir,
		GoVersion: func() (string, error) {
			return "1.23.0", nil
		},
	}, &buf
}

func TestCreateActionCreatesProject(t *testing.T) {
	workDir := t.TempDir()
	deps, buf := testDeps(t, workDir)

	err := NewCreateAction(deps).Execute(CreateInput{ProjectName: "demo-app"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	projectDir := filepath.Join(workDir, "demo-app")
	for _, rel := range []string{"go.mod", ".tipsy.env", "internal/entity/user.go", "cmd/api/main.go"} {
		if _, err := os.Stat(filepath.Join(projectDir, rel)); err != nil {
			t.Errorf("expected generated file %s: %v", rel, err)
		}
	}

	gomod, err := os.ReadFile(filepath.Join(projectDir, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gomod), "module demo-app") {
		t.Errorf("go.mod missing module name: %s", gomod)
	}
	if !strings.Contains(string(gomod), "go 1.23.0") {
		t.Errorf("go.mod missing injected Go version: %s", gomod)
	}

	out := buf.String()
	if !strings.Contains(out, "Creating new Gin project: demo-app\n") {
		t.Errorf("missing creating message, got:\n%s", out)
	}
	if !strings.Contains(out, "Generated file: ") {
		t.Errorf("missing generated file lines, got:\n%s", out)
	}
	wantTail := "\nProject demo-app created successfully!\nDon't forget to exec: \tcd demo-app && go mod tidy\n\tcd cmd/api && wire\n"
	if !strings.HasSuffix(out, wantTail) {
		t.Errorf("success message mismatch, got suffix:\n%q", out[max(0, len(out)-len(wantTail)-20):])
	}
}

func TestCreateActionFlat(t *testing.T) {
	workDir := t.TempDir()
	deps, buf := testDeps(t, workDir)

	err := NewCreateAction(deps).Execute(CreateInput{ProjectName: "demo-app", Flat: true})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if _, err := os.Stat(filepath.Join(workDir, "go.mod")); err != nil {
		t.Fatalf("flat create should write into work dir: %v", err)
	}
	if _, err := os.Stat(filepath.Join(workDir, "demo-app")); !os.IsNotExist(err) {
		t.Fatalf("flat create should not create a subdirectory")
	}

	wantTail := "\nProject demo-app created successfully!\nDon't forget to exec: \tgo mod tidy\n\tcd cmd/api && wire\n"
	if !strings.HasSuffix(buf.String(), wantTail) {
		t.Errorf("flat success message mismatch, got:\n%s", buf.String())
	}
}

func TestCreateActionNamespacedProjectUsesBaseDir(t *testing.T) {
	workDir := t.TempDir()
	deps, buf := testDeps(t, workDir)

	err := NewCreateAction(deps).Execute(CreateInput{ProjectName: "github.com/acme/demo-app"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(workDir, "demo-app", ".tipsy.env")); err != nil {
		t.Fatalf("expected project in base dir: %v", err)
	}
	env, _ := os.ReadFile(filepath.Join(workDir, "demo-app", ".tipsy.env"))
	if strings.TrimSpace(string(env)) != "TIPSY_PROJECT_NAME=github.com/acme/demo-app" {
		t.Errorf(".tipsy.env = %q", env)
	}
	if !strings.Contains(buf.String(), "cd demo-app && go mod tidy") {
		t.Errorf("expected cd hint to use base dir, got:\n%s", buf.String())
	}
}

func TestCreateActionGoVersionError(t *testing.T) {
	workDir := t.TempDir()
	var buf bytes.Buffer
	deps := Deps{
		Out:     &buf,
		WorkDir: workDir,
		GoVersion: func() (string, error) {
			return "", os.ErrNotExist
		},
	}

	err := NewCreateAction(deps).Execute(CreateInput{ProjectName: "demo-app"})
	if err != ErrReported {
		t.Fatalf("Execute() error = %v, want ErrReported", err)
	}
	if !strings.Contains(buf.String(), "Error getting Go version:") {
		t.Errorf("expected go version error on stdout, got:\n%s", buf.String())
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
