package survey

import "unicode/utf8"

// Key is a decoded terminal key press.
type Key int

const (
	KeyUnknown Key = iota
	KeyUp
	KeyDown
	KeyHome
	KeyEnd
	KeySpace
	KeyEnter
	KeyToggleAll
	KeyAbort
	KeyYes
	KeyNo
)

// decodeKey decodes the first key in b and returns the number of bytes it
// consumed. Unknown keys are consumed so the caller can move on.
func decodeKey(b []byte) (Key, int) {
	if len(b) == 0 {
		return KeyUnknown, 0
	}
	if b[0] >= utf8.RuneSelf {
		_, size := utf8.DecodeRune(b)
		if size <= 0 {
			size = 1
		}
		return KeyUnknown, size
	}
	switch b[0] {
	case 0x03, 0x04: // Ctrl-C, Ctrl-D
		return KeyAbort, 1
	case '\r', '\n':
		return KeyEnter, 1
	case ' ':
		return KeySpace, 1
	case 'q':
		return KeyAbort, 1
	case 'k':
		return KeyUp, 1
	case 'j':
		return KeyDown, 1
	case 'g':
		return KeyHome, 1
	case 'G':
		return KeyEnd, 1
	case 'a':
		return KeyToggleAll, 1
	case 'y', 'Y':
		return KeyYes, 1
	case 'n', 'N':
		return KeyNo, 1
	case 0x1b:
		return decodeEscape(b)
	}
	return KeyUnknown, 1
}

// decodeEscape decodes an escape sequence. A lone Esc is an abort; partial
// sequences are consumed one byte at a time so the remainder is decoded later.
func decodeEscape(b []byte) (Key, int) {
	if len(b) < 2 {
		return KeyAbort, 1
	}
	switch b[1] {
	case '[':
		if len(b) < 3 {
			return KeyAbort, 1
		}
		switch b[2] {
		case 'A':
			return KeyUp, 3
		case 'B':
			return KeyDown, 3
		case 'H':
			return KeyHome, 3
		case 'F':
			return KeyEnd, 3
		}
		// CSI <digits> ~ covers Home/End and Delete variants.
		i := 2
		for i < len(b) && b[i] >= '0' && b[i] <= '9' {
			i++
		}
		if i < len(b) && b[i] == '~' {
			switch string(b[2:i]) {
			case "1", "7":
				return KeyHome, i + 1
			case "4", "8":
				return KeyEnd, i + 1
			}
			return KeyUnknown, i + 1
		}
		// Unknown CSI: consume through its final byte (0x40-0x7e).
		for ; i < len(b); i++ {
			if b[i] >= 0x40 && b[i] <= 0x7e {
				return KeyUnknown, i + 1
			}
		}
		return KeyAbort, 1
	case 'O': // application cursor mode
		if len(b) < 3 {
			return KeyAbort, 1
		}
		switch b[2] {
		case 'A':
			return KeyUp, 3
		case 'B':
			return KeyDown, 3
		case 'H':
			return KeyHome, 3
		case 'F':
			return KeyEnd, 3
		}
		return KeyUnknown, 3
	}
	return KeyAbort, 1
}
