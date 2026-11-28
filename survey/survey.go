// Package survey provides interactive prompts for terminals: single select,
// multi select and confirmation.
package survey

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/depado/gorich/console"
	"golang.org/x/term"
)

// Item is one row in a Select or MultiSelect.
type Item struct {
	Label       string // markup supported, e.g. "[bold]Ubuntu Desktop[/]"
	Description string // optional dim suffix, e.g. "26.04.1 · 6.0 GiB"
	Disabled    bool   // shown but not selectable
}

var (
	// ErrNotTerminal is returned when stdin is not a terminal.
	ErrNotTerminal = errors.New("survey: input is not a terminal")
	// ErrAborted is returned when the user aborts the prompt.
	ErrAborted = errors.New("survey: aborted")
)

// Option configures a prompt.
type Option func(*config)

type config struct {
	console    *console.Console
	defaults   []int
	defaultVal bool
	maxVisible int
	allowEmpty bool
}

// WithConsole sets the output console. Defaults to console.Default().
func WithConsole(c *console.Console) Option {
	return func(cfg *config) { cfg.console = c }
}

// WithDefaults preselects indices in a MultiSelect. Out-of-range indices and
// disabled items are ignored.
func WithDefaults(indices ...int) Option {
	return func(cfg *config) { cfg.defaults = append([]int(nil), indices...) }
}

// WithDefault sets the initial value of a Confirm prompt. Defaults to false (N).
func WithDefault(value bool) Option {
	return func(cfg *config) { cfg.defaultVal = value }
}

// WithMaxVisible sets the number of visible item rows. Zero derives the height
// from the terminal size.
func WithMaxVisible(n int) Option {
	return func(cfg *config) { cfg.maxVisible = n }
}

// WithAllowEmpty lets a MultiSelect confirm with nothing selected.
func WithAllowEmpty(allow bool) Option {
	return func(cfg *config) { cfg.allowEmpty = allow }
}

// stdin is a variable so tests can substitute a non-terminal pipe.
var stdin = os.Stdin

// Select shows a single-choice prompt and returns the index of the confirmed
// item. A context cancellation during a blocking read takes effect on the next
// key press.
func Select(ctx context.Context, title string, items []Item, opts ...Option) (int, error) {
	cfg := newConfig(opts)
	if err := validateItems(items); err != nil {
		return 0, err
	}
	m := newModel(selectKind, title, items, cfg)
	if err := prompt(ctx, cfg, m); err != nil {
		return 0, err
	}
	return m.resultIndex(), nil
}

// MultiSelect shows a multi-choice prompt and returns the selected indices in
// ascending display order. A context cancellation during a blocking read takes
// effect on the next key press.
func MultiSelect(ctx context.Context, title string, items []Item, opts ...Option) ([]int, error) {
	cfg := newConfig(opts)
	if err := validateItems(items); err != nil {
		return nil, err
	}
	m := newModel(multiKind, title, items, cfg)
	if err := prompt(ctx, cfg, m); err != nil {
		return nil, err
	}
	return m.result(), nil
}

// Confirm shows a yes/no prompt and returns the chosen value. Enter accepts the
// default. A context cancellation during a blocking read takes effect on the
// next key press.
func Confirm(ctx context.Context, title string, opts ...Option) (bool, error) {
	cfg := newConfig(opts)
	m := newModel(confirmKind, title, nil, cfg)
	if err := prompt(ctx, cfg, m); err != nil {
		return false, err
	}
	return m.resultBool(), nil
}

func newConfig(opts []Option) *config {
	cfg := &config{console: console.Default()}
	for _, opt := range opts {
		opt(cfg)
	}
	return cfg
}

func validateItems(items []Item) error {
	if len(items) == 0 {
		return errors.New("survey: no items")
	}
	for _, item := range items {
		if !item.Disabled {
			return nil
		}
	}
	return errors.New("survey: all items are disabled")
}

// prompt enters raw mode, runs the prompt and always restores the terminal.
func prompt(ctx context.Context, cfg *config, m *model) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !term.IsTerminal(int(stdin.Fd())) {
		return ErrNotTerminal
	}
	fd := int(stdin.Fd())
	state, err := term.MakeRaw(fd)
	if err != nil {
		return fmt.Errorf("survey: cannot enter raw mode: %w", err)
	}
	defer term.Restore(fd, state) //nolint:errcheck // best-effort restore
	ks := newTTYKeySource(stdin)
	defer func() { _ = ks.Close() }()
	return run(ctx, cfg.console, m, ks)
}
