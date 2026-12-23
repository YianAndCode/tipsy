package new

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/YianAndCode/tipsy/internal/action"
)

func TestNewCommandRequiresTwoArgs(t *testing.T) {
	cmd := NewCommand()
	cmd.SetArgs([]string{"entity"})
	if err := cmd.Execute(); err == nil {
		t.Fatal("expected ExactArgs error")
	}
}

func TestNewCommandEmptyNameReturnsReportedError(t *testing.T) {
	workDir := t.TempDir()
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(workDir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })

	cmd := NewCommand()
	cmd.SetArgs([]string{"entity", ""})
	err = cmd.Execute()
	if err != action.ErrReported {
		t.Fatalf("Execute() error = %v, want ErrReported", err)
	}
}

func TestNewCommandCreatesEntity(t *testing.T) {
	workDir := t.TempDir()
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(workDir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })

	if err := os.WriteFile(".tipsy.env", []byte("TIPSY_PROJECT_NAME=demo-app\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join("internal", "entity"), 0755); err != nil {
		t.Fatal(err)
	}

	cmd := NewCommand()
	cmd.SetArgs([]string{"entity", "Order"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(workDir, "internal", "entity", "order.go")); err != nil {
		t.Fatal(err)
	}
}
