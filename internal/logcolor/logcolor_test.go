package logcolor

import (
	"bytes"
	"testing"
)

func TestWriterWrapsLineKeepingNewlineOutside(t *testing.T) {
	var out bytes.Buffer
	w := Writer{Out: &out, Color: BoldCyan}

	n, err := w.Write([]byte("msg=hello\n"))
	if err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	if n != len("msg=hello\n") {
		t.Fatalf("Write() n = %d, want %d", n, len("msg=hello\n"))
	}
	if got, want := out.String(), BoldCyan+"msg=hello"+reset+"\n"; got != want {
		t.Fatalf("Write() wrote %q, want %q", got, want)
	}
}

func TestWriterWithoutTrailingNewline(t *testing.T) {
	var out bytes.Buffer
	w := Writer{Out: &out, Color: Yellow}

	if _, err := w.Write([]byte("partial")); err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	if got, want := out.String(), Yellow+"partial"+reset; got != want {
		t.Fatalf("Write() wrote %q, want %q", got, want)
	}
}
