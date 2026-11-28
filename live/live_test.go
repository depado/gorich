package live

import (
	"bytes"
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/depado/gorich/console"
)

func TestLiveStartStop(t *testing.T) {
	c := console.New(
		console.WithNoColor(true),
		console.WithForceTerminal(true),
		console.WithWidth(80),
	)
	l := New(c, &dummyRenderable{}, WithAutoRefresh(false))
	ctx := context.Background()
	l.Start(ctx)

	if !l.isStarted() {
		t.Error("expected started after Start()")
	}

	l.Stop()
	if l.isStarted() {
		t.Error("expected not started after Stop()")
	}
}

func TestLiveDoubleStartNoOp(t *testing.T) {
	c := console.New(
		console.WithNoColor(true),
		console.WithForceTerminal(true),
		console.WithWidth(80),
	)
	l := New(c, &dummyRenderable{}, WithAutoRefresh(false))
	ctx := context.Background()
	l.Start(ctx)
	l.Start(ctx) // should not panic

	l.Stop()
}

func TestLiveAutoRefresh(t *testing.T) {
	c := console.New(
		console.WithNoColor(true),
		console.WithForceTerminal(true),
		console.WithWidth(80),
	)
	l := New(c, &dummyRenderable{}, WithAutoRefresh(true), WithRefreshRate(50))
	ctx := context.Background()
	l.Start(ctx)

	time.Sleep(100 * time.Millisecond)

	l.Stop()
}

func TestLiveGetRenderable(t *testing.T) {
	c := console.New(
		console.WithNoColor(true),
		console.WithForceTerminal(true),
		console.WithWidth(80),
	)
	called := false
	l := New(c, nil, WithAutoRefresh(false), WithGetRenderable(func() console.Renderable {
		called = true
		return &dummyRenderable{}
	}))
	ctx := context.Background()
	l.Start(ctx)
	l.Stop()

	if !called {
		t.Error("getRenderable callback should have been called")
	}
}

func TestLiveTransient(t *testing.T) {
	c := console.New(
		console.WithNoColor(true),
		console.WithForceTerminal(true),
		console.WithWidth(80),
	)
	l := New(c, &dummyRenderable{}, WithAutoRefresh(false), WithTransient(true))
	ctx := context.Background()
	l.Start(ctx)
	l.Stop()
}

func TestLivePrintCommitsAboveDisplay(t *testing.T) {
	var buf bytes.Buffer
	c := console.New(
		console.WithWriter(&buf),
		console.WithNoColor(true),
		console.WithForceTerminal(true),
		console.WithWidth(80),
	)
	l := New(c, console.Segments{{Text: "bar"}}, WithAutoRefresh(false))
	l.Start(context.Background())

	c.Println("hello")
	if _, err := c.Write([]byte("log line\n")); err != nil {
		t.Fatalf("Write: %v", err)
	}
	l.Stop()

	out := buf.String()
	for _, want := range []string{"hello\r\nbar", "log line\r\nbar"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output = %q, want %q", out, want)
		}
	}
	if strings.Contains(out, "barhello") || strings.Contains(out, "barlog line") {
		t.Fatalf("message was not committed above the display: %q", out)
	}
}

func TestLiveConcurrentPrint(t *testing.T) {
	var buf bytes.Buffer
	c := console.New(
		console.WithWriter(&buf),
		console.WithNoColor(true),
		console.WithForceTerminal(true),
		console.WithWidth(80),
	)
	l := New(c, console.Segments{{Text: "bar"}}, WithAutoRefresh(true), WithRefreshRate(100))
	l.Start(context.Background())

	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Println("msg")
		}()
	}
	wg.Wait()
	l.Stop()
}
