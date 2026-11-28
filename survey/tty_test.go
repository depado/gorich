package survey

import (
	"os"
	"testing"
)

func TestTTYKeySource(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()
	defer func() { _ = w.Close() }()

	ks := newTTYKeySource(r)
	defer func() { _ = ks.Close() }()

	keys := []struct {
		in   string
		want Key
	}{
		{"\x1b[A", KeyUp},
		{"\x1b[1~", KeyHome},    // 4-byte CSI must be read whole
		{"\x1b[4~", KeyEnd},     // and must not abort
		{"\x1b[3~", KeyUnknown}, // Delete is ignored, not treated as Esc
		{" ", KeySpace},
	}
	for _, k := range keys {
		if _, err := w.Write([]byte(k.in)); err != nil {
			t.Fatal(err)
		}
		got, err := ks.Next()
		if err != nil || got != k.want {
			t.Fatalf("Next() after %q = (%v, %v), want (%v, nil)", k.in, got, err, k.want)
		}
	}

	// A lone Esc must not wait for another key: the deadline turns it into an
	// abort while the write end stays open.
	if _, err := w.Write([]byte{0x1b}); err != nil {
		t.Fatal(err)
	}
	if got, err := ks.Next(); err != nil || got != KeyAbort {
		t.Fatalf("Next() = (%v, %v), want (KeyAbort, nil)", got, err)
	}
}
