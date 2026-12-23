package flag

import (
	"errors"
	"strings"
	"testing"

	"go.unistack.org/micro/v5/config"
)

type subCmdConfig struct {
	Name    string `flag:"name=name,desc='a name',default=''"`
	Verbose bool   `flag:"name=verbose,desc='verbose output',default='false'"`
	Count   int    `flag:"name=count,desc='a count',default='0'"`
}

func TestSubcommandParse(t *testing.T) {
	cfg := &subCmdConfig{}
	sc := NewSubcommand("test", config.Struct(cfg))

	if err := sc.Parse([]string{"-name", "foo", "-verbose", "-count", "3"}); err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	if cfg.Name != "foo" {
		t.Fatalf("name = %q, want %q", cfg.Name, "foo")
	}
	if !cfg.Verbose {
		t.Fatalf("verbose = %v, want true", cfg.Verbose)
	}
	if cfg.Count != 3 {
		t.Fatalf("count = %d, want 3", cfg.Count)
	}
}

func TestSubcommandParseHelp(t *testing.T) {
	cfg := &subCmdConfig{}
	sc := NewSubcommand("test", config.Struct(cfg))

	for _, arg := range []string{"-h", "--help"} {
		err := sc.Parse([]string{arg})
		if !errors.Is(err, ErrHelp) {
			t.Fatalf("Parse(%q) = %v, want ErrHelp", arg, err)
		}
	}
}

func TestSubcommandUsage(t *testing.T) {
	cfg := &subCmdConfig{}
	sc := NewSubcommand("test", config.Struct(cfg))

	// Capture the FlagSet output by pointing it at a buffer.
	var sb strings.Builder
	sc.FlagSet().SetOutput(&sb)
	sc.Usage()

	out := sb.String()
	if !strings.Contains(out, "Usage of test:") {
		t.Fatalf("usage missing header, got: %q", out)
	}
	for _, want := range []string{"-name", "-verbose", "-count"} {
		if !strings.Contains(out, want) {
			t.Fatalf("usage missing %q, got: %q", want, out)
		}
	}
}

func TestCommandExecuteDispatch(t *testing.T) {
	cfg := &subCmdConfig{}
	sc := NewSubcommand("run", config.Struct(cfg))

	cmd := NewCommand("app")
	cmd.Add(sc)

	if err := cmd.Execute([]string{"run", "-name", "bar", "-count", "7"}); err != nil {
		t.Fatalf("execute failed: %v", err)
	}
	if cfg.Name != "bar" {
		t.Fatalf("name = %q, want %q", cfg.Name, "bar")
	}
	if cfg.Count != 7 {
		t.Fatalf("count = %d, want 7", cfg.Count)
	}
}

func TestCommandExecuteUnknown(t *testing.T) {
	cmd := NewCommand("app")
	cmd.Add(NewSubcommand("run", config.Struct(&subCmdConfig{})))

	err := cmd.Execute([]string{"nope"})
	if err == nil {
		t.Fatalf("expected error for unknown subcommand, got nil")
	}
}

func TestCommandExecuteHelp(t *testing.T) {
	cmd := NewCommand("app")
	cmd.Add(NewSubcommand("run", config.Struct(&subCmdConfig{})))

	for _, args := range [][]string{
		{},
		{"-h"},
		{"--help"},
		{"help"},
	} {
		if err := cmd.Execute(args); err != nil {
			t.Fatalf("Execute(%v) = %v, want nil", args, err)
		}
	}
}

func TestCommandExecuteSubcommandHelp(t *testing.T) {
	cfg := &subCmdConfig{}
	sc := NewSubcommand("run", config.Struct(cfg))
	cmd := NewCommand("app")
	cmd.Add(sc)

	// -h inside a subcommand should print its usage and return nil.
	if err := cmd.Execute([]string{"run", "-h"}); err != nil {
		t.Fatalf("execute run -h = %v, want nil", err)
	}
}
