// Package binary contains static parsers for ELF, PE and DEX files.
// Parsers only read bytes; uploaded binaries are never executed.
package binary

import (
	"fmt"
	"math"
	"strings"
)

const (
	maxStrings     = 10000
	maxStringLen   = 512
	maxSymbols     = 200000
	minStringRunes = 4
)

// Hex formats an address the way dump tools display it.
func Hex(v uint64) string { return fmt.Sprintf("0x%X", v) }

// ExtractStrings returns printable ASCII runs of at least 4 characters.
func ExtractStrings(data []byte, limit int) []string {
	if limit <= 0 || limit > maxStrings {
		limit = maxStrings
	}
	var out []string
	start := -1
	flush := func(end int) {
		if start >= 0 && end-start >= minStringRunes {
			s := string(data[start:end])
			if len(s) > maxStringLen {
				s = s[:maxStringLen]
			}
			out = append(out, s)
		}
		start = -1
	}
	for i, b := range data {
		if b >= 0x20 && b <= 0x7e {
			if start < 0 {
				start = i
			}
		} else {
			flush(i)
			if len(out) >= limit {
				return out
			}
		}
	}
	flush(len(data))
	return out
}

// Entropy returns the Shannon entropy (bits/byte, 0..8) of data.
func Entropy(data []byte) float64 {
	if len(data) == 0 {
		return 0
	}
	var counts [256]int
	for _, b := range data {
		counts[b]++
	}
	n := float64(len(data))
	e := 0.0
	for _, c := range counts {
		if c == 0 {
			continue
		}
		p := float64(c) / n
		e -= p * math.Log2(p)
	}
	return e
}

// ContainsFold reports whether any string contains needle (case-insensitive).
func ContainsFold(strs []string, needle string) bool {
	needle = strings.ToLower(needle)
	for _, s := range strs {
		if strings.Contains(strings.ToLower(s), needle) {
			return true
		}
	}
	return false
}

// cstr reads a NUL-terminated string at off within data.
func cstr(data []byte, off int) string {
	if off < 0 || off >= len(data) {
		return ""
	}
	end := off
	for end < len(data) && data[end] != 0 {
		end++
	}
	return string(data[off:end])
}

// slice safely returns data[off:off+size] clamped to the buffer.
func slice(data []byte, off, size uint64) []byte {
	if off >= uint64(len(data)) {
		return nil
	}
	end := off + size
	if end > uint64(len(data)) || end < off {
		end = uint64(len(data))
	}
	return data[off:end]
}
