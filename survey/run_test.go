package survey

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/depado/gorich/console"
)

type sliceSource struct {
	keys []Key
	pos  int
}

func (s *sliceSource) Next() (Key, error) {
	if s.pos >= len(s.keys) {
		return KeyUnknown, io.EOF
	}
	k := s.keys[s.pos]
	s.pos++
	return k, nil
}

func testConsole(buf *bytes.Buffer) *console.Console {
	return console.New(
		console.WithWriter(buf),
		console.WithForceTerminal(true),
		console.WithNoColor(true),
		console.WithWidth(40),
	)
}

func TestRunMultiSelect(t *testing.T) {
	var buf bytes.Buffer
	c := testConsole(&buf)
	items := []Item{{Label: "alpha"}, {Label: "beta"}, {Label: "gamma"}}
	m := newModel(multiKind, "Pick one", items, &config{})
	keys := &sliceSource{keys: []Key{KeyDown, KeySpace, KeyDown, KeySpace, KeyEnter}}

	if err := run(context.Background(), c, m, keys); err != nil {
		t.Fatalf("run: %v", err)
	}
	got := m.result()
	if len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Fatalf("result = %v, want [1 2]", got)
	}
	for _, want := range []string{"Pick one", "alpha", "beta", "gamma"} {
		if !strings.Contains(buf.String(), want) {
			t.Fatalf("frame missing %q: %q", want, buf.String())
		}
	}
}

func TestRunAbort(t *testing.T) {
	var buf bytes.Buffer
	m := newModel(selectKind, "Pick one", []Item{{Label: "alpha"}}, &config{})
	keys := &sliceSource{keys: []Key{KeyDown, KeyAbort}}

	err := run(context.Background(), testConsole(&buf), m, keys)
	if !errors.Is(err, ErrAborted) {
		t.Fatalf("run error = %v, want ErrAborted", err)
	}
	if !strings.Contains(buf.String(), "Pick one") {
		t.Fatalf("frame missing title: %q", buf.String())
	}
}

func TestRunEOFAborts(t *testing.T) {
	m := newModel(selectKind, "Pick one", []Item{{Label: "alpha"}}, &config{})
	err := run(context.Background(), testConsole(&bytes.Buffer{}), m, &sliceSource{})
	if !errors.Is(err, ErrAborted) {
		t.Fatalf("run error = %v, want ErrAborted", err)
	}
}

func TestRunContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	m := newModel(selectKind, "Pick one", []Item{{Label: "alpha"}}, &config{})

	err := run(ctx, testConsole(&bytes.Buffer{}), m, &sliceSource{keys: []Key{KeyEnter}})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("run error = %v, want context.Canceled", err)
	}
}

func TestNotTerminal(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()
	defer func() { _ = w.Close() }()

	old := stdin
	stdin = r
	defer func() { stdin = old }()

	ctx := context.Background()
	items := []Item{{Label: "alpha"}}
	if _, err := Select(ctx, "pick", items); !errors.Is(err, ErrNotTerminal) {
		t.Fatalf("Select error = %v, want ErrNotTerminal", err)
	}
	if _, err := MultiSelect(ctx, "pick", items); !errors.Is(err, ErrNotTerminal) {
		t.Fatalf("MultiSelect error = %v, want ErrNotTerminal", err)
	}
	if _, err := Confirm(ctx, "pick"); !errors.Is(err, ErrNotTerminal) {
		t.Fatalf("Confirm error = %v, want ErrNotTerminal", err)
	}
}

func TestValidation(t *testing.T) {
	ctx := context.Background()
	if _, err := Select(ctx, "pick", nil); err == nil {
		t.Fatal("Select with no items should fail")
	}
	disabled := []Item{{Label: "a", Disabled: true}}
	if _, err := MultiSelect(ctx, "pick", disabled); err == nil {
		t.Fatal("MultiSelect with only disabled items should fail")
	}
}
