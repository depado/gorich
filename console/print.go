package console

import (
	"fmt"
	"strings"
	"time"

	"github.com/depado/gorich/internal/cells"
	"github.com/depado/gorich/markup"
	"github.com/depado/gorich/segment"
	"github.com/depado/gorich/style"
)

// Print prints Rich-style markup to the console without a trailing newline.
//
// Example:
//
//	console.Print("[bold]Hello[/] [red]World[/]")
func (c *Console) Print(args ...any) {
	c.print(markup.Render(joinArgs(args)))
}

// Println prints Rich-style markup to the console with a trailing newline.
//
// Example:
//
//	console.Println("[bold]Hello[/] [red]World[/]")
//	console.Println("[italic green]Success![/]")
func (c *Console) Println(args ...any) {
	c.print(append(markup.Render(joinArgs(args)), segment.Segment{Text: "\n"}))
}

// Printf prints formatted Rich-style markup to the console without a trailing newline.
//
// Example:
//
//	console.Printf("[bold]Count:[/] %d\n", count)
func (c *Console) Printf(format string, args ...any) {
	c.print(markup.Render(fmt.Sprintf(format, args...)))
}

// print renders segments through the hook pipeline, so output is committed
// above an active live display instead of overwriting it.
func (c *Console) print(segments []segment.Segment) {
	c.render([]Renderable{Segments(segments)}) //nolint:errcheck // terminal output is fire-and-forget
}

func joinArgs(args []any) string {
	parts := make([]string, len(args))
	for i, arg := range args {
		parts[i] = fmt.Sprint(arg)
	}
	return strings.Join(parts, " ")
}

// Sprint renders Rich-style markup args and returns the resulting ANSI string.
// Args are joined with spaces, like fmt.Sprint's space rules for non-strings.
//
// Example:
//
//	s := console.Sprint("[bold]Hello[/] [red]World[/]")
func (c *Console) Sprint(args ...any) string {
	return c.Sprintf("%s", joinArgs(args))
}

// Sprintf renders formatted Rich-style markup and returns the resulting ANSI string.
//
// Example:
//
//	s := console.Sprintf("[bold]Count:[/] %d", count)
func (c *Console) Sprintf(format string, args ...any) string {
	text := fmt.Sprintf(format, args...)

	// Parse markup and render
	segments := markup.Render(text)

	// Convert to ANSI string
	colorSys := c.colorSystem
	if c.noColor {
		colorSys = style.ColorSystemNone
	}

	var output strings.Builder
	for _, seg := range segments {
		output.WriteString(seg.Render(colorSys))
	}

	return output.String()
}

// PrintMarkup prints pre-parsed markup segments.
func (c *Console) PrintMarkup(text markup.Text) {
	c.print(append(text.Render(), segment.Segment{Text: "\n"}))
}

// Log prints with a timestamp prefix (like Rich's console.log).
func (c *Console) Log(args ...any) {
	segments := []segment.Segment{{Text: "[" + currentTime() + "] "}}
	segments = append(segments, markup.Render(joinArgs(args))...)
	c.print(append(segments, segment.Segment{Text: "\n"}))
}

func currentTime() string {
	// Format like Python Rich: HH:MM:SS
	return time.Now().Format("15:04:05")
}

// RuleOption configures Rule rendering.
type RuleOption func(*ruleConfig)

type ruleConfig struct {
	style      style.Style
	titleStyle style.Style
	hasStyle   bool
	hasTitle   bool
}

// WithRuleStyle sets the style for the rule line characters.
func WithRuleStyle(s string) RuleOption {
	return func(cfg *ruleConfig) {
		cfg.style = style.Parse(s)
		cfg.hasStyle = true
	}
}

// WithTitleStyle sets the style for the title text.
func WithTitleStyle(s string) RuleOption {
	return func(cfg *ruleConfig) {
		cfg.titleStyle = style.Parse(s)
		cfg.hasTitle = true
	}
}

// Rule prints a horizontal rule with optional title.
func (c *Console) Rule(title string, opts ...RuleOption) {
	cfg := &ruleConfig{}
	for _, opt := range opts {
		opt(cfg)
	}

	width := c.Width()

	// Helper to get style pointer for segments
	var ruleStyle *style.Style
	if cfg.hasStyle {
		ruleStyle = &cfg.style
	}
	withTitleStyle := func(seg segment.Segment) segment.Segment {
		if cfg.hasTitle {
			combined := cfg.titleStyle
			if seg.Style != nil {
				combined = cfg.titleStyle.Add(*seg.Style)
			}
			seg.Style = &combined
		}
		return seg
	}

	var segments []segment.Segment
	if title == "" {
		segments = append(segments, segment.Segment{Text: strings.Repeat("─", width), Style: ruleStyle})
	} else {
		// Parse markup in title and get visible length
		titleSegments := markup.Render(title)
		titleLen := 2 // space on each side
		for _, seg := range titleSegments {
			titleLen += cells.Len(seg.Text)
		}

		if titleLen >= width-4 {
			// Title too long, just render it
			for _, seg := range titleSegments {
				segments = append(segments, withTitleStyle(seg))
			}
		} else {
			leftLen := (width - titleLen) / 2
			rightLen := width - titleLen - leftLen

			segments = append(segments, segment.Segment{Text: strings.Repeat("─", leftLen), Style: ruleStyle})
			segments = append(segments, segment.Segment{Text: " "})
			for _, seg := range titleSegments {
				segments = append(segments, withTitleStyle(seg))
			}
			segments = append(segments, segment.Segment{Text: " "})
			segments = append(segments, segment.Segment{Text: strings.Repeat("─", rightLen), Style: ruleStyle})
		}
	}
	c.print(append(segments, segment.Segment{Text: "\n"}))
}
