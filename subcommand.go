package flag

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"go.unistack.org/micro/v5/config"
)

// ErrHelp is returned by Subcommand.Parse (and surfaced by Command.Execute)
// when the user passes -h or --help. Callers should print the subcommand's
// usage in response.
var ErrHelp = errors.New("help requested")

// Subcommand is a named subcommand of a CLI program. It owns a flag.FlagSet
// and a bound config struct, and parses its own argument slice.
//
// A Subcommand is the building block for multi-command CLIs: each subcommand
// has its own flag set (so flags do not collide across subcommands) and its
// own usage, generated automatically from the bound struct's flag tags.
type Subcommand struct {
	name        string
	fset        *flag.FlagSet
	cfg         *flagConfig
	initialized bool
}

// NewSubcommand creates a subcommand named name. The bound struct and its
// flags are configured via opts (typically config.Struct(cfg) plus any flag
// options such as SliceDelim or TimeFormat).
//
// The subcommand's FlagSet uses ContinueOnError, so Parse returns errors
// instead of exiting the process.
func NewSubcommand(name string, opts ...config.Option) *Subcommand {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	all := append([]config.Option{FlagSet(fs)}, opts...)
	cfg := NewConfig(all...).(*flagConfig)

	sc := &Subcommand{name: name, fset: fs, cfg: cfg}
	fs.Usage = sc.Usage
	return sc
}

// Name returns the subcommand name.
func (s *Subcommand) Name() string { return s.name }

// FlagSet returns the subcommand's underlying flag set.
func (s *Subcommand) FlagSet() *flag.FlagSet { return s.fset }

// Init registers the subcommand's flags from the bound struct's tags. It is
// called automatically by Parse if not called explicitly.
func (s *Subcommand) Init(opts ...config.Option) error {
	if err := s.cfg.Init(opts...); err != nil {
		return err
	}
	s.initialized = true
	return nil
}

// Usage writes the subcommand's usage (header plus flag listing) to the
// FlagSet's output. It initializes the subcommand's flags first if needed, so
// the listing is always populated.
func (s *Subcommand) Usage() {
	if !s.initialized {
		_ = s.Init()
	}
	fmt.Fprintf(s.fset.Output(), "Usage of %s:\n", s.name)
	s.cfg.usageFlags(s.fset.Output())
}

// Parse parses args into the bound struct. It returns ErrHelp when the user
// passes -h or --help.
func (s *Subcommand) Parse(args []string) error {
	for _, a := range args {
		if a == "-h" || a == "--help" {
			return ErrHelp
		}
	}
	if !s.initialized {
		if err := s.Init(); err != nil {
			return err
		}
	}
	return s.cfg.Parse(args)
}

// Command is a top-level CLI command that dispatches to subcommands by name.
type Command struct {
	name        string
	subcommands []*Subcommand
	byName      map[string]*Subcommand
}

// NewCommand creates a top-level command named name.
func NewCommand(name string) *Command {
	return &Command{name: name, byName: map[string]*Subcommand{}}
}

// Add registers a subcommand with the command.
func (c *Command) Add(sc *Subcommand) {
	c.subcommands = append(c.subcommands, sc)
	c.byName[sc.name] = sc
}

// Execute dispatches args to the matching subcommand. args[0] is the
// subcommand name; the rest are passed to the subcommand's Parse.
//
// Execute prints usage and returns nil for -h/--help/help or an empty args.
// It returns an error for an unknown subcommand or a parse error.
func (c *Command) Execute(args []string) error {
	if len(args) == 0 {
		c.Usage()
		return nil
	}
	switch args[0] {
	case "-h", "--help", "help":
		c.Usage()
		return nil
	}
	sc, ok := c.byName[args[0]]
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", args[0])
		c.Usage()
		return fmt.Errorf("unknown command %q", args[0])
	}
	if err := sc.Parse(args[1:]); err != nil {
		if errors.Is(err, ErrHelp) {
			sc.Usage()
			return nil
		}
		return err
	}
	return nil
}

// Usage writes the top-level usage listing all registered subcommands.
func (c *Command) Usage() {
	fmt.Fprintf(os.Stderr, "Usage: %s <command> [flags]\n\nCommands:\n", c.name)
	for _, sc := range c.subcommands {
		fmt.Fprintf(os.Stderr, "  %s\n", sc.name)
	}
}
