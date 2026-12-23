package create

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCreateCommandRequiresProjectName(t *testing.T) {
	cmd := NewCreateCommand()
	cmd.SetArgs([]string{})
	if err := cmd.Execute(); err == nil {
		t.Fatal("expected ExactArgs error")
	}
}

func TestCreateCommandParsesFlatFlag(t *testing.T) {
	workDir := t.TempDir()
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(workDir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })

	cmd := NewCreateCommand()
	cmd.SetArgs([]string{"--flat", "demo-app"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(workDir, "go.mod")); err != nil {
		t.Fatalf("expected flat create to write go.mod in cwd: %v", err)
	}
}

func TestCreateCommandCreatesSubdirectory(t *testing.T) {
	workDir := t.TempDir()
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(workDir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })

	cmd := NewCreateCommand()
	cmd.SetArgs([]string{"demo-app"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(workDir, "demo-app", "go.mod")); err != nil {
		t.Fatalf("expected project subdirectory: %v", err)
	}
}
