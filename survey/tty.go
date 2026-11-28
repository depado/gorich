package survey

import (
	"os"
	"time"
)

// keySource decouples key decoding from raw mode so tests need no TTY.
type keySource interface {
	Next() (Key, error)
}

const (
	escTimeout  = 50 * time.Millisecond
	maxSequence = 8 // enough for CSI with modifiers; longer sequences are ignored
)

// ttyKeySource reads keys from a terminal in raw mode. pending holds bytes of
// a partially decoded sequence.
type ttyKeySource struct {
	f       *os.File
	owned   bool
	pending []byte
}

// newTTYKeySource reads from f. os.Stdin itself is not pollable, so a deadline
// on it never works; reading through a fresh open of /dev/stdin gives the
// runtime poller a file that supports SetReadDeadline. Where that fails
// (Windows), reads stay blocking and a lone Esc waits for the next key.
func newTTYKeySource(f *os.File) *ttyKeySource {
	s := &ttyKeySource{f: f}
	if f == os.Stdin {
		if dup, err := os.OpenFile("/dev/stdin", os.O_RDONLY, 0); err == nil {
			s.f = dup
			s.owned = true
		}
	}
	return s
}

// Close releases the duplicate stdin handle, if any.
func (s *ttyKeySource) Close() error {
	if s.owned {
		return s.f.Close()
	}
	return nil
}

func (s *ttyKeySource) Next() (Key, error) {
	for {
		if len(s.pending) > 0 {
			k, n := decodeKey(s.pending)
			s.pending = s.pending[n:]
			return k, nil
		}
		seq, err := s.read()
		if err != nil {
			return KeyUnknown, err
		}
		s.pending = seq
	}
}

// read reads one key sequence. A leading ESC is completed with a short
// per-byte deadline so a lone Esc still aborts, while multi-byte CSI sequences
// such as Home (ESC [ 1 ~) are read whole.
func (s *ttyKeySource) read() ([]byte, error) {
	var buf [1]byte
	if _, err := s.f.Read(buf[:]); err != nil {
		return nil, err
	}
	if buf[0] != 0x1b {
		return []byte{buf[0]}, nil
	}

	seq := []byte{buf[0]}
	for len(seq) < maxSequence && !escapeComplete(seq) {
		b, err := s.readWithTimeout()
		if err != nil {
			break
		}
		seq = append(seq, b)
	}
	return seq, nil
}

// readWithTimeout reads one byte, failing after escTimeout when the file
// supports deadlines. Callers fall back to a blocking read on platforms where
// SetReadDeadline is not available.
func (s *ttyKeySource) readWithTimeout() (byte, error) {
	if err := s.f.SetReadDeadline(time.Now().Add(escTimeout)); err != nil {
		var buf [1]byte
		n, err := s.f.Read(buf[:])
		if n == 0 {
			return 0, err
		}
		return buf[0], nil
	}
	defer func() { _ = s.f.SetReadDeadline(time.Time{}) }()

	var buf [1]byte
	n, err := s.f.Read(buf[:])
	if n == 0 {
		return 0, err
	}
	return buf[0], nil
}

// escapeComplete reports whether seq can be decoded without reading more.
func escapeComplete(seq []byte) bool {
	if len(seq) < 2 {
		return false
	}
	switch seq[1] {
	case '[':
		// CSI ends at a final byte 0x40-0x7e; the '[' itself is one, so require
		// at least one body byte first.
		last := seq[len(seq)-1]
		return len(seq) >= 3 && last >= 0x40 && last <= 0x7e
	case 'O':
		return len(seq) >= 3
	default:
		return true // Alt+key, or a lone Esc resolved by the read timeout
	}
}
