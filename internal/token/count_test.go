package token

import (
	"strings"
	"testing"
)

func TestCountBytesEmpty(t *testing.T) {
	got := CountBytes(nil)
	if got.Tokens != 0 || got.WordBytes != 0 || got.Lines != 0 {
		t.Fatalf("empty = %+v", got)
	}
}

func TestCountBytesMixed(t *testing.T) {
	got := CountBytes([]byte("hello, world!\n"))
	if got.Tokens != 4 {
		t.Fatalf("tokens = %d, want 4", got.Tokens)
	}
	if got.WordBytes != 10 {
		t.Fatalf("word bytes = %d, want 10", got.WordBytes)
	}
	if got.Lines != 1 {
		t.Fatalf("lines = %d, want 1", got.Lines)
	}
}

func TestCountBytesNoTrailingNewline(t *testing.T) {
	got := CountBytes([]byte("a b"))
	if got.Tokens != 2 || got.Lines != 1 {
		t.Fatalf("got = %+v", got)
	}
}

func TestCountBytesPunctuationRun(t *testing.T) {
	got := CountBytes([]byte("..."))
	if got.Tokens != 3 {
		t.Fatalf("tokens = %d, want 3", got.Tokens)
	}
}

func TestCountReaderLines(t *testing.T) {
	got, err := Count(strings.NewReader("alpha beta\n\ngamma\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got.Tokens != 3 || got.Lines != 3 {
		t.Fatalf("got = %+v", got)
	}
}

func TestCountReaderLongLine(t *testing.T) {
	line := strings.Repeat("x", 70*1024)
	got, err := Count(strings.NewReader(line))
	if err != nil {
		t.Fatal(err)
	}
	if got.Tokens != 1 || got.Lines != 1 {
		t.Fatalf("got = %+v", got)
	}
}
