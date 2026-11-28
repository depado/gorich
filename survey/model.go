package survey

import (
	"fmt"

	"github.com/depado/gorich/console"
	"github.com/depado/gorich/markup"
	"github.com/depado/gorich/segment"
	"github.com/depado/gorich/style"
)

type kind int

const (
	selectKind kind = iota
	multiKind
	confirmKind
)

var (
	promptStyle  = style.Parse("bold green")
	cursorStyle  = style.Parse("bold cyan")
	labelStyle   = style.Parse("bold")
	dimStyle     = style.Parse("dim")
	checkedStyle = style.Parse("green")
	flashStyle   = style.Parse("red")
)

// model is the prompt state. With auto-refresh disabled only the input loop
// touches it, so it needs no mutex.
type model struct {
	kind         kind
	title        string
	items        []Item
	cursor       int
	checked      []bool
	offset       int
	maxVisible   int
	flash        string
	defaultValue bool
	allowEmpty   bool
}

var _ console.Renderable = (*model)(nil)

func newModel(k kind, title string, items []Item, cfg *config) *model {
	m := &model{
		kind:         k,
		title:        title,
		items:        items,
		maxVisible:   cfg.maxVisible,
		defaultValue: cfg.defaultVal,
		allowEmpty:   cfg.allowEmpty,
	}
	if k == multiKind {
		m.checked = make([]bool, len(items))
		for _, i := range cfg.defaults {
			if i >= 0 && i < len(items) && !items[i].Disabled {
				m.checked[i] = true
			}
		}
	}
	if i := m.firstEnabled(); i >= 0 {
		m.cursor = i
	}
	return m
}

func (m *model) firstEnabled() int {
	for i := range m.items {
		if !m.items[i].Disabled {
			return i
		}
	}
	return -1
}

func (m *model) lastEnabled() int {
	for i := len(m.items) - 1; i >= 0; i-- {
		if !m.items[i].Disabled {
			return i
		}
	}
	return -1
}

// move steps delta rows with wrap-around, skipping disabled items.
func (m *model) move(delta int) {
	n := len(m.items)
	if n == 0 || m.kind == confirmKind {
		return
	}
	i := m.cursor
	for range n {
		i = (i + delta + n) % n
		if !m.items[i].Disabled {
			m.cursor = i
			return
		}
	}
}

func (m *model) toggle() {
	if m.kind != multiKind || m.items[m.cursor].Disabled {
		return
	}
	m.checked[m.cursor] = !m.checked[m.cursor]
}

// toggleAll checks every enabled item, or clears them when all are checked.
func (m *model) toggleAll() {
	if m.kind != multiKind {
		return
	}
	all, any := true, false
	for i, item := range m.items {
		if item.Disabled {
			continue
		}
		any = true
		if !m.checked[i] {
			all = false
		}
	}
	if !any {
		return
	}
	for i, item := range m.items {
		if !item.Disabled {
			m.checked[i] = !all
		}
	}
}

func (m *model) anyChecked() bool {
	for _, checked := range m.checked {
		if checked {
			return true
		}
	}
	return false
}

// update applies one key press and reports whether the prompt is done.
func (m *model) update(k Key) (bool, error) {
	if k == KeyAbort {
		return false, ErrAborted
	}
	m.flash = ""
	switch k {
	case KeyUp:
		m.move(-1)
	case KeyDown:
		m.move(1)
	case KeyHome:
		if i := m.firstEnabled(); i >= 0 {
			m.cursor = i
		}
	case KeyEnd:
		if i := m.lastEnabled(); i >= 0 {
			m.cursor = i
		}
	case KeySpace:
		m.toggle()
	case KeyToggleAll:
		m.toggleAll()
	case KeyYes:
		if m.kind == confirmKind {
			m.defaultValue = true
			return true, nil
		}
	case KeyNo:
		if m.kind == confirmKind {
			m.defaultValue = false
			return true, nil
		}
	case KeyEnter:
		if m.kind == multiKind && !m.allowEmpty && !m.anyChecked() {
			m.flash = "select at least one item"
			return false, nil
		}
		return true, nil
	}
	if len(m.items) > 0 && m.items[m.cursor].Disabled {
		m.move(1)
	}
	return false, nil
}

func (m *model) resultIndex() int {
	return m.cursor
}

func (m *model) resultBool() bool {
	return m.defaultValue
}

// result returns checked indices in ascending display order.
func (m *model) result() []int {
	var indices []int
	for i, checked := range m.checked {
		if checked {
			indices = append(indices, i)
		}
	}
	return indices
}

func (m *model) viewportHeight(sizeHeight int) int {
	if m.maxVisible > 0 {
		return m.maxVisible
	}
	h := sizeHeight - 4
	if h < 3 {
		h = 3
	}
	if h > 15 {
		h = 15
	}
	return h
}

// visibleRange returns the item rows to draw, keeping the cursor in view.
func (m *model) visibleRange(height int) (int, int) {
	n := len(m.items)
	if n == 0 {
		return 0, 0
	}
	if height > n {
		height = n
	}
	if height < 1 {
		height = 1
	}
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+height {
		m.offset = m.cursor - height + 1
	}
	if m.offset < 0 {
		m.offset = 0
	}
	if m.offset+height > n {
		m.offset = n - height
	}
	return m.offset, m.offset + height
}

// Render implements console.Renderable.
func (m *model) Render(c *console.Console, opts console.Options) []segment.Segment {
	width := opts.Size.Width
	if width <= 0 {
		width = c.Width()
	}
	if width <= 0 {
		width = 80
	}
	ascii := opts.ASCIIOnly

	lines := [][]segment.Segment{
		m.titleLine(width),
		m.helpLine(width, ascii),
	}
	if m.kind != confirmKind {
		height := m.viewportHeight(opts.Size.Height)
		start, end := m.visibleRange(height)
		if start > 0 {
			lines = append(lines, m.moreLine(width, "↑", "^", ascii, start))
		}
		for i := start; i < end; i++ {
			lines = append(lines, m.row(i, width, ascii))
		}
		if end < len(m.items) {
			lines = append(lines, m.moreLine(width, "↓", "v", ascii, len(m.items)-end))
		}
	}
	if m.kind == multiKind {
		n := 0
		for _, checked := range m.checked {
			if checked {
				n++
			}
		}
		lines = append(lines, segmentLine(fmt.Sprintf("%d selected", n), &dimStyle, width))
	}
	if m.flash != "" {
		lines = append(lines, segmentLine(m.flash, &flashStyle, width))
	}

	var out []segment.Segment
	for i, line := range lines {
		if i > 0 {
			out = append(out, segment.Segment{Text: "\n"})
		}
		out = append(out, line...)
	}
	return out
}

func (m *model) titleLine(width int) []segment.Segment {
	line := []segment.Segment{segment.NewText("? ", &promptStyle)}
	line = append(line, markup.Render(m.title)...)
	if m.kind == confirmKind {
		hint := " [y/N]"
		if m.defaultValue {
			hint = " [Y/n]"
		}
		line = append(line, segment.NewText(hint, &dimStyle))
	}
	return segment.AdjustLineLength(line, width, false)
}

func (m *model) helpLine(width int, ascii bool) []segment.Segment {
	sep, up, down := " · ", "↑", "↓"
	if ascii {
		sep, up, down = " | ", "^", "v"
	}
	var text string
	switch m.kind {
	case multiKind:
		text = fmt.Sprintf("%s/%s move%sSpace toggle%sa all%sEnter confirm%sq quit", up, down, sep, sep, sep, sep)
	case confirmKind:
		text = fmt.Sprintf("y/n choose%sEnter confirm%sq quit", sep, sep)
	default:
		text = fmt.Sprintf("%s/%s move%sEnter select%sq quit", up, down, sep, sep)
	}
	return segmentLine(text, &dimStyle, width)
}

func (m *model) moreLine(width int, arrow, asciiArrow string, ascii bool, n int) []segment.Segment {
	if ascii {
		arrow = asciiArrow
	}
	return segmentLine(fmt.Sprintf("  %s %d more", arrow, n), &dimStyle, width)
}

func (m *model) row(i, width int, ascii bool) []segment.Segment {
	cursor := i == m.cursor
	marker := " "
	if cursor {
		marker = "❯"
		if ascii {
			marker = ">"
		}
	}
	line := []segment.Segment{segment.NewText(marker+" ", &cursorStyle)}
	if m.kind == multiKind {
		box, boxStyle := "[ ]", &dimStyle
		if m.checked[i] {
			box, boxStyle = "[x]", &checkedStyle
		}
		line = append(line, segment.NewText(box+" ", boxStyle))
	}

	prefixWidth := segment.TotalCellLength(line)
	label := markup.Render(m.items[i].Label)
	if cursor {
		label = segment.ApplyStyle(label, labelStyle)
	} else if m.items[i].Disabled {
		label = segment.ApplyStyle(label, dimStyle)
	}
	if labelWidth := width - prefixWidth; labelWidth > 0 {
		label = segment.AdjustLineLength(label, labelWidth, false)
	}
	line = append(line, label...)
	if desc := m.items[i].Description; desc != "" {
		line = append(line, segment.NewText(" "+desc, &dimStyle))
	}
	return segment.AdjustLineLength(line, width, false)
}

func segmentLine(text string, s *style.Style, width int) []segment.Segment {
	return segment.AdjustLineLength([]segment.Segment{segment.NewText(text, s)}, width, false)
}
