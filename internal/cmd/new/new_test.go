package new

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/YianAndCode/tipsy/internal/action"
	"github.com/spf13/cobra"
)

func chdirTemp(t *testing.T) string {
	t.Helper()
	workDir := t.TempDir()
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(workDir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })
	return workDir
}

func rootWithNew() *cobra.Command {
	root := &cobra.Command{Use: "tipsy"}
	root.AddCommand(NewCommand())
	return root
}

func TestNewCommandWithoutSubcommandShowsHelp(t *testing.T) {
	cmd := rootWithNew()
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetArgs([]string{"new"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	out := stdout.String()
	for _, name := range []string{"entity", "repo", "controller", "middleware", "service"} {
		if !strings.Contains(out, name) {
			t.Errorf("help missing subcommand %s:\n%s", name, out)
		}
	}
}

func TestNewCommandUnknownType(t *testing.T) {
	cmd := rootWithNew()
	var stderr bytes.Buffer
	cmd.SetErr(&stderr)
	cmd.SetOut(&stderr)
	cmd.SetArgs([]string{"new", "foo", "Bar"})
	if err := cmd.Execute(); err == nil {
		t.Fatal("expected unknown command error")
	}
	if !strings.Contains(stderr.String(), `unknown command "foo"`) {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestNewEntityCommandRequiresName(t *testing.T) {
	cmd := rootWithNew()
	cmd.SetArgs([]string{"new", "entity"})
	if err := cmd.Execute(); err == nil {
		t.Fatal("expected ExactArgs error")
	}
}

func TestNewEntityCommandEmptyNameReturnsReportedError(t *testing.T) {
	chdirTemp(t)

	cmd := rootWithNew()
	cmd.SetArgs([]string{"new", "entity", ""})
	err := cmd.Execute()
	if err != action.ErrReported {
		t.Fatalf("Execute() error = %v, want ErrReported", err)
	}
}

func TestNewEntityCommandCreatesEntity(t *testing.T) {
	workDir := chdirTemp(t)

	if err := os.WriteFile(".tipsy.env", []byte("TIPSY_PROJECT_NAME=demo-app\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join("internal", "entity"), 0755); err != nil {
		t.Fatal(err)
	}

	cmd := rootWithNew()
	cmd.SetArgs([]string{"new", "entity", "Order"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(workDir, "internal", "entity", "order.go")); err != nil {
		t.Fatal(err)
	}
}

func TestNewSubcommandsAreRegistered(t *testing.T) {
	cmd := NewCommand()
	got := map[string]bool{}
	for _, c := range cmd.Commands() {
		got[c.Name()] = true
	}
	for _, name := range []string{"entity", "repo", "controller", "middleware", "service"} {
		if !got[name] {
			t.Errorf("missing subcommand %s", name)
		}
	}
	if got["handler"] {
		t.Error("handler should not be registered yet")
	}
}
