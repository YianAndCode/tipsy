package cmd

import (
	"bytes"
	"errors"
	"testing"

	"github.com/YianAndCode/tipsy/internal/action"
	"github.com/spf13/cobra"
)

type stubAction struct {
	err error
	in  string
}

func (s *stubAction) Execute(in string) error {
	s.in = in
	return s.err
}

func TestRunActionSuccess(t *testing.T) {
	stub := &stubAction{}
	cmd := &cobra.Command{
		Use:  "demo",
		Args: cobra.ExactArgs(1),
		RunE: RunAction(func(cmd *cobra.Command, args []string) (action.Action[string], string) {
			return stub, args[0]
		}),
	}
	cmd.SetArgs([]string{"hello"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if stub.in != "hello" {
		t.Errorf("input = %q, want hello", stub.in)
	}
	if cmd.SilenceUsage {
		t.Errorf("successful run should not silence usage")
	}
}

func TestRunActionBusinessErrorSilencesUsage(t *testing.T) {
	stub := &stubAction{err: action.ErrReported}
	cmd := &cobra.Command{
		Use:  "demo",
		Args: cobra.ExactArgs(1),
		RunE: RunAction(func(cmd *cobra.Command, args []string) (action.Action[string], string) {
			return stub, args[0]
		}),
	}
	var stderr bytes.Buffer
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"hello"})
	err := cmd.Execute()
	if !errors.Is(err, action.ErrReported) {
		t.Fatalf("Execute() error = %v, want ErrReported", err)
	}
	if !cmd.SilenceUsage || !cmd.SilenceErrors {
		t.Errorf("business error should silence cobra usage and errors")
	}
	if bytes.Contains(stderr.Bytes(), []byte("Usage:")) {
		t.Errorf("business error should not print usage, stderr=%q", stderr.String())
	}
	if !IsReported(err) {
		t.Errorf("IsReported() = false")
	}
}

func TestExactArgsStillPrintsUsage(t *testing.T) {
	cmd := &cobra.Command{
		Use:  "demo",
		Args: cobra.ExactArgs(1),
		RunE: RunAction(func(cmd *cobra.Command, args []string) (action.Action[string], string) {
			return &stubAction{}, args[0]
		}),
	}
	var stderr bytes.Buffer
	cmd.SetErr(&stderr)
	cmd.SetOut(&stderr)
	cmd.SetArgs([]string{})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected args error")
	}
	if IsReported(err) {
		t.Fatal("cobra args error should not be treated as reported")
	}
	if cmd.SilenceUsage {
		t.Fatal("args error should keep usage enabled")
	}
	if !bytes.Contains(stderr.Bytes(), []byte("Usage:")) {
		t.Errorf("expected usage in stderr, got %q", stderr.String())
	}
}
