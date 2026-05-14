package token

import (
	"bufio"
	"io"
)

const maxLineBytes = 4 * 1024 * 1024

type Stats struct {
	Tokens    int
	WordBytes int
	Lines     int
}

// Count scans r line by line and adds byte-class token estimates.
func Count(r io.Reader) (Stats, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), maxLineBytes)
	var total Stats
	for scanner.Scan() {
		total.Lines++
		part := CountBytes(scanner.Bytes())
		total.Tokens += part.Tokens
		total.WordBytes += part.WordBytes
	}
	if err := scanner.Err(); err != nil {
		return Stats{}, err
	}
	return total, nil
}

// CountBytes estimates tokens in data. Word runs count once; each ASCII
// punctuation byte counts once; whitespace only separates words.
func CountBytes(data []byte) Stats {
	var s Stats
	inWord := false
	for _, b := range data {
		if b == '\n' {
			s.Lines++
		}
		switch {
		case isWordByte(b):
			if !inWord {
				s.Tokens++
				inWord = true
			}
			s.WordBytes++
		case isSpaceByte(b):
			inWord = false
		default:
			s.Tokens++
			inWord = false
		}
	}
	if len(data) > 0 && data[len(data)-1] != '\n' {
		s.Lines++
	}
	return s
}

func isWordByte(b byte) bool {
	return b >= 'a' && b <= 'z' ||
		b >= 'A' && b <= 'Z' ||
		b >= '0' && b <= '9' ||
		b == '_'
}

func isSpaceByte(b byte) bool {
	switch b {
	case ' ', '\t', '\n', '\r', '\v', '\f':
		return true
	default:
		return false
	}
}
