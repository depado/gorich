package survey

import (
	"strings"
	"testing"

	"github.com/depado/gorich/console"
	"github.com/depado/gorich/segment"
	"github.com/depado/gorich/style"
)

func renderTest(m *model, width, height int, ascii bool, color style.ColorSystem) (string, [][]segment.Segment) {
	c := console.New(console.WithForceTerminal(true), console.WithWidth(width))
	opts := console.Options{
		Size:        console.Dimensions{Width: width, Height: height},
		ASCIIOnly:   ascii,
		ColorSystem: color,
	}
	segs := m.Render(c, opts)
	var out strings.Builder
	for _, seg := range segs {
		out.WriteString(seg.Render(color))
	}
	return out.String(), segment.SplitLines(segs)
}

func plain(line []segment.Segment) string {
	var out strings.Builder
	for _, seg := range line {
		if !seg.IsControl() {
			out.WriteString(seg.Text)
		}
	}
	return out.String()
}

func plainAll(lines [][]segment.Segment) string {
	var out strings.Builder
	for _, line := range lines {
		out.WriteString(plain(line))
	}
	return out.String()
}

func TestRenderTruncatesLabelNotMarker(t *testing.T) {
	m := testModel(selectKind, []Item{{Label: "a very long label that overflows"}}, nil)
	_, lines := renderTest(m, 20, 10, false, style.ColorSystemNone)

	row := lines[1]
	if got := plain(row); !strings.HasPrefix(got, "❯ ") {
		t.Fatalf("row = %q, want cursor marker prefix", got)
	}
	if got := segment.TotalCellLength(row); got != 20 {
		t.Fatalf("row width = %d, want 20", got)
	}
}

func TestRenderCJKWidth(t *testing.T) {
	m := testModel(selectKind, []Item{{Label: "日本語テスト"}}, nil)
	_, lines := renderTest(m, 6, 10, false, style.ColorSystemNone)

	row := lines[1]
	if got := segment.TotalCellLength(row); got != 6 {
		t.Fatalf("row width = %d, want 6", got)
	}
	if got := plain(row); got != "❯ 日本" {
		t.Fatalf("row = %q, want %q", got, "❯ 日本")
	}
}

func TestRenderDescriptionIsDim(t *testing.T) {
	m := testModel(selectKind, []Item{{Label: "Ubuntu", Description: "6.0 GiB"}}, nil)
	out, segs := renderTest(m, 40, 10, false, style.ColorSystemStandard)

	if !strings.Contains(plainAll(segs), "Ubuntu 6.0 GiB") {
		t.Fatalf("output = %q, want label and description", out)
	}
	found := false
	for _, line := range segs {
		for _, seg := range line {
			if seg.Text == " 6.0 GiB" && seg.Style != nil && seg.Style.IsDim() {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("description segment is not dim")
	}
}

func TestRenderScrollIndicators(t *testing.T) {
	items := make([]Item, 10)
	for i := range items {
		items[i].Label = "item"
	}
	m := testModel(selectKind, items, func(c *config) { c.maxVisible = 2 })

	out, _ := renderTest(m, 40, 10, false, style.ColorSystemNone)
	if !strings.Contains(out, "↓ 8 more") {
		t.Fatalf("output = %q, want down indicator", out)
	}

	m.cursor = len(items) - 1
	out, _ = renderTest(m, 40, 10, false, style.ColorSystemNone)
	if !strings.Contains(out, "↑ 8 more") {
		t.Fatalf("output = %q, want up indicator", out)
	}
	if strings.Contains(out, "↓ 8 more") {
		t.Fatalf("output = %q, want no down indicator at the end", out)
	}
}

func TestRenderViewportHeight(t *testing.T) {
	items := make([]Item, 10)
	for i := range items {
		items[i].Label = "item"
	}
	m := testModel(selectKind, items, nil)

	out, _ := renderTest(m, 40, 10, false, style.ColorSystemNone)
	if !strings.Contains(out, "↓ 4 more") {
		t.Fatalf("height 10 output = %q, want viewport of 6", out)
	}
	out, _ = renderTest(m, 40, 0, false, style.ColorSystemNone)
	if !strings.Contains(out, "↓ 7 more") {
		t.Fatalf("height 0 output = %q, want viewport of 3", out)
	}
}

func TestRenderASCIIOnly(t *testing.T) {
	m := testModel(multiKind, []Item{{Label: "alpha"}, {Label: "beta"}}, nil)
	out, _ := renderTest(m, 40, 10, true, style.ColorSystemNone)

	for _, banned := range []string{"❯", "↑", "↓", "·"} {
		if strings.Contains(out, banned) {
			t.Fatalf("ASCII output = %q, contains %q", out, banned)
		}
	}
	for _, want := range []string{"> ", "[ ]", "^/v move"} {
		if !strings.Contains(out, want) {
			t.Fatalf("ASCII output = %q, missing %q", out, want)
		}
	}
}

func TestRenderNoColorHasNoANSI(t *testing.T) {
	m := testModel(multiKind, []Item{{Label: "[bold]alpha[/]", Description: "desc"}}, nil)
	out, _ := renderTest(m, 40, 10, false, style.ColorSystemNone)
	if strings.Contains(out, "\x1b[") {
		t.Fatalf("no-color output contains ANSI: %q", out)
	}
}

func TestRenderMultiCount(t *testing.T) {
	m := testModel(multiKind, []Item{{Label: "a"}, {Label: "b"}, {Label: "c"}},
		func(c *config) { c.defaults = []int{0, 2} })
	_, lines := renderTest(m, 40, 10, false, style.ColorSystemNone)
	if got := plain(lines[0]); !strings.Contains(got, "2 selected") {
		t.Fatalf("title = %q, want selected count", got)
	}
}

func TestRenderNoHelpForSingleAndConfirm(t *testing.T) {
	for _, k := range []kind{selectKind, confirmKind} {
		m := testModel(k, []Item{{Label: "a"}}, nil)
		out, _ := renderTest(m, 40, 10, false, style.ColorSystemNone)
		if strings.Contains(out, "move") || strings.Contains(out, "quit") {
			t.Fatalf("%v output = %q, want no help line", k, out)
		}
	}
}

func TestRenderConfirmDefault(t *testing.T) {
	m := testModel(confirmKind, nil, nil)
	out, _ := renderTest(m, 40, 10, false, style.ColorSystemNone)
	if !strings.Contains(out, "[y/N]") {
		t.Fatalf("output = %q, want [y/N] hint", out)
	}

	m = testModel(confirmKind, nil, func(c *config) { c.defaultVal = true })
	out, _ = renderTest(m, 40, 10, false, style.ColorSystemNone)
	if !strings.Contains(out, "[Y/n]") {
		t.Fatalf("output = %q, want [Y/n] hint", out)
	}
}
