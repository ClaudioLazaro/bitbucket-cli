package iostreams

import (
	"bytes"
	"testing"
)

func TestReadLineKeepsBufferedInputAcrossCalls(t *testing.T) {
	io := &IOStreams{In: bytes.NewBufferString("first\nsecond\n"), Out: &bytes.Buffer{}, ErrOut: &bytes.Buffer{}}
	first, err := io.ReadLine("")
	if err != nil || first != "first" {
		t.Fatalf("first = %q, err = %v", first, err)
	}
	second, err := io.ReadLine("")
	if err != nil || second != "second" {
		t.Fatalf("second = %q, err = %v", second, err)
	}
}

func TestReadPasswordNonTTY(t *testing.T) {
	io := &IOStreams{In: bytes.NewBufferString("secret\nnext\n"), Out: &bytes.Buffer{}, ErrOut: &bytes.Buffer{}}
	first, err := io.ReadPassword("")
	if err != nil || first != "secret" {
		t.Fatalf("first = %q, err = %v", first, err)
	}
	next, err := io.ReadLine("")
	if err != nil || next != "next" {
		t.Fatalf("next = %q, err = %v", next, err)
	}
}
