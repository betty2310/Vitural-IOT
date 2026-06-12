// Package logcolor colors whole log lines so that one logger's output stands
// out in a terminal shared by several components (Lab 2: RPC lines between
// telemetry sends).
package logcolor

import (
	"bytes"
	"io"
	"os"

	"golang.org/x/term"
)

// ANSI SGR sequences usable as Writer colors.
const (
	Cyan     = "\x1b[36m"
	BoldCyan = "\x1b[1;36m"
	Magenta  = "\x1b[35m"
	Yellow   = "\x1b[33m"
)

const reset = "\x1b[0m"

// Writer wraps every Write — one log line for slog text handlers — in the
// configured ANSI color before forwarding it to Out.
type Writer struct {
	Out   io.Writer
	Color string
}

func (w Writer) Write(p []byte) (int, error) {
	line := bytes.TrimSuffix(p, []byte("\n"))
	buf := make([]byte, 0, len(p)+len(w.Color)+len(reset))
	buf = append(buf, w.Color...)
	buf = append(buf, line...)
	buf = append(buf, reset...)
	if len(line) != len(p) {
		buf = append(buf, '\n')
	}
	if _, err := w.Out.Write(buf); err != nil {
		return 0, err
	}
	return len(p), nil
}

// IsTerminal reports whether f is an interactive terminal where ANSI colors
// are safe to emit.
func IsTerminal(f *os.File) bool {
	return term.IsTerminal(int(f.Fd()))
}
