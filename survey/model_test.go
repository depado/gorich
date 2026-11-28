package survey

import "testing"

func testModel(k kind, items []Item, mutate func(*config)) *model {
	cfg := &config{}
	if mutate != nil {
		mutate(cfg)
	}
	return newModel(k, "title", items, cfg)
}

func mustUpdate(t *testing.T, m *model, k Key) {
	t.Helper()
	if _, err := m.update(k); err != nil {
		t.Fatalf("update(%v): %v", k, err)
	}
}

func TestModelNavigation(t *testing.T) {
	items := []Item{{Label: "a"}, {Label: "b"}, {Label: "c"}}
	m := testModel(selectKind, items, nil)

	m.move(-1)
	if m.cursor != 2 {
		t.Fatalf("move up from first = %d, want 2 (wrap)", m.cursor)
	}
	m.move(1)
	if m.cursor != 0 {
		t.Fatalf("move down from last = %d, want 0 (wrap)", m.cursor)
	}
}

func TestModelSkipsDisabled(t *testing.T) {
	items := []Item{{Label: "a"}, {Label: "b", Disabled: true}, {Label: "c"}}
	m := testModel(selectKind, items, nil)

	m.move(1)
	if m.cursor != 2 {
		t.Fatalf("cursor = %d, want 2 (disabled skipped)", m.cursor)
	}
	m.move(-1)
	if m.cursor != 0 {
		t.Fatalf("cursor = %d, want 0 (disabled skipped)", m.cursor)
	}

	m.cursor = 1 // simulate a cursor left on a disabled row
	if _, err := m.update(KeyUnknown); err != nil {
		t.Fatal(err)
	}
	if m.cursor != 2 {
		t.Fatalf("cursor = %d, want 2 (advanced off disabled row)", m.cursor)
	}
}

func TestModelHomeEnd(t *testing.T) {
	items := []Item{{Disabled: true, Label: "a"}, {Label: "b"}, {Label: "c"}, {Disabled: true, Label: "d"}}
	m := testModel(selectKind, items, nil)

	if m.cursor != 1 {
		t.Fatalf("initial cursor = %d, want first enabled 1", m.cursor)
	}
	mustUpdate(t, m, KeyEnd)
	if m.cursor != 2 {
		t.Fatalf("end cursor = %d, want last enabled 2", m.cursor)
	}
	mustUpdate(t, m, KeyHome)
	if m.cursor != 1 {
		t.Fatalf("home cursor = %d, want first enabled 1", m.cursor)
	}
}

func TestModelToggle(t *testing.T) {
	items := []Item{{Label: "a"}, {Label: "b", Disabled: true}}
	m := testModel(multiKind, items, func(c *config) { c.defaults = []int{2, -1, 1} })

	if m.anyChecked() {
		t.Fatal("disabled and out-of-range defaults must be ignored")
	}
	mustUpdate(t, m, KeySpace)
	if !m.checked[0] {
		t.Fatal("space should check the cursor row")
	}
	mustUpdate(t, m, KeySpace)
	if m.checked[0] {
		t.Fatal("space should uncheck the cursor row")
	}
}

func TestModelToggleAll(t *testing.T) {
	items := []Item{{Label: "a"}, {Label: "b", Disabled: true}, {Label: "c"}}
	m := testModel(multiKind, items, nil)

	mustUpdate(t, m, KeyToggleAll)
	if !m.checked[0] || m.checked[1] || !m.checked[2] {
		t.Fatalf("checked = %v, want enabled rows only", m.checked)
	}
	mustUpdate(t, m, KeyToggleAll)
	if m.anyChecked() {
		t.Fatalf("checked = %v, want all cleared", m.checked)
	}
	m.checked[0] = true
	mustUpdate(t, m, KeyToggleAll)
	if !m.checked[0] || !m.checked[2] {
		t.Fatalf("checked = %v, want all enabled checked again", m.checked)
	}
}

func TestModelMultiEnter(t *testing.T) {
	items := []Item{{Label: "a"}, {Label: "b"}}
	m := testModel(multiKind, items, nil)

	done, err := m.update(KeyEnter)
	if err != nil || done {
		t.Fatalf("enter with nothing selected = (%v, %v), want (false, nil)", done, err)
	}
	if m.flash != "select at least one item" {
		t.Fatalf("flash = %q, want selection warning", m.flash)
	}

	mustUpdate(t, m, KeySpace)
	if m.flash != "" {
		t.Fatal("next key should clear the flash")
	}
	done, err = m.update(KeyEnter)
	if err != nil || !done {
		t.Fatalf("enter with a selection = (%v, %v), want (true, nil)", done, err)
	}
}

func TestModelAllowEmpty(t *testing.T) {
	items := []Item{{Label: "a"}}
	m := testModel(multiKind, items, func(c *config) { c.allowEmpty = true })

	done, err := m.update(KeyEnter)
	if err != nil || !done {
		t.Fatalf("enter with allowEmpty = (%v, %v), want (true, nil)", done, err)
	}
}

func TestModelConfirm(t *testing.T) {
	tests := []struct {
		name   string
		def    bool
		key    Key
		expect bool
	}{
		{"enter default no", false, KeyEnter, false},
		{"enter default yes", true, KeyEnter, true},
		{"yes", false, KeyYes, true},
		{"no", true, KeyNo, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := testModel(confirmKind, nil, func(c *config) { c.defaultVal = tt.def })
			done, err := m.update(tt.key)
			if err != nil || !done {
				t.Fatalf("update(%v) = (%v, %v), want (true, nil)", tt.key, done, err)
			}
			if got := m.resultBool(); got != tt.expect {
				t.Fatalf("result = %v, want %v", got, tt.expect)
			}
		})
	}
}

func TestModelAbort(t *testing.T) {
	m := testModel(selectKind, []Item{{Label: "a"}}, nil)
	if _, err := m.update(KeyAbort); err != ErrAborted {
		t.Fatalf("abort error = %v, want ErrAborted", err)
	}
}

func TestModelResultOrder(t *testing.T) {
	items := []Item{{Label: "a"}, {Label: "b"}, {Label: "c"}}
	m := testModel(multiKind, items, func(c *config) { c.defaults = []int{2, 0} })

	got := m.result()
	if len(got) != 2 || got[0] != 0 || got[1] != 2 {
		t.Fatalf("result = %v, want [0 2]", got)
	}
}

func TestModelViewport(t *testing.T) {
	items := make([]Item, 10)
	m := testModel(selectKind, items, nil)

	start, end := m.visibleRange(3)
	if start != 0 || end != 3 {
		t.Fatalf("initial range = (%d, %d), want (0, 3)", start, end)
	}

	m.cursor = 9
	start, end = m.visibleRange(3)
	if start != 7 || end != 10 {
		t.Fatalf("bottom range = (%d, %d), want (7, 10)", start, end)
	}

	m.cursor = 2
	start, end = m.visibleRange(3)
	if start != 2 || end != 5 {
		t.Fatalf("follow range = (%d, %d), want (2, 5)", start, end)
	}
}
