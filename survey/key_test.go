package survey

import "testing"

func TestDecodeKey(t *testing.T) {
	tests := []struct {
		name     string
		in       []byte
		want     Key
		consumed int
	}{
		{"up csi", []byte("\x1b[A"), KeyUp, 3},
		{"down csi", []byte("\x1b[B"), KeyDown, 3},
		{"up ss3", []byte("\x1bOA"), KeyUp, 3},
		{"down ss3", []byte("\x1bOB"), KeyDown, 3},
		{"home csi", []byte("\x1b[H"), KeyHome, 3},
		{"end csi", []byte("\x1b[F"), KeyEnd, 3},
		{"home ss3", []byte("\x1bOH"), KeyHome, 3},
		{"end ss3", []byte("\x1bOF"), KeyEnd, 3},
		{"home tilde 1", []byte("\x1b[1~"), KeyHome, 4},
		{"home tilde 7", []byte("\x1b[7~"), KeyHome, 4},
		{"end tilde 4", []byte("\x1b[4~"), KeyEnd, 4},
		{"end tilde 8", []byte("\x1b[8~"), KeyEnd, 4},
		{"delete ignored", []byte("\x1b[3~"), KeyUnknown, 4},
		{"unknown csi", []byte("\x1b[Z"), KeyUnknown, 3},
		{"space", []byte(" "), KeySpace, 1},
		{"enter cr", []byte("\r"), KeyEnter, 1},
		{"enter lf", []byte("\n"), KeyEnter, 1},
		{"toggle all", []byte("a"), KeyToggleAll, 1},
		{"quit", []byte("q"), KeyAbort, 1},
		{"ctrl-c", []byte{0x03}, KeyAbort, 1},
		{"ctrl-d", []byte{0x04}, KeyAbort, 1},
		{"lone esc", []byte{0x1b}, KeyAbort, 1},
		{"yes", []byte("y"), KeyYes, 1},
		{"no", []byte("N"), KeyNo, 1},
		{"plain ignored", []byte("z"), KeyUnknown, 1},
		{"utf8 ignored", []byte("é"), KeyUnknown, 2},
		{"alt key", []byte("\x1bx"), KeyAbort, 1},
		{"partial csi", []byte("\x1b["), KeyAbort, 1},
		{"first key of many", []byte("\x1b[Aj"), KeyUp, 3},
		{"empty", nil, KeyUnknown, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, consumed := decodeKey(tt.in)
			if got != tt.want || consumed != tt.consumed {
				t.Fatalf("decodeKey(%q) = (%v, %d), want (%v, %d)",
					tt.in, got, consumed, tt.want, tt.consumed)
			}
			if rest := tt.in[consumed:]; len(rest) > 0 {
				if _, n := decodeKey(rest); n == 0 {
					t.Fatalf("remainder %q was not consumed", rest)
				}
			}
		})
	}
}
