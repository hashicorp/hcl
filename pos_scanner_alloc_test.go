package hcl

import (
	"bufio"
	"bytes"
	"testing"
)

func TestRangeScannerScanDoesNotAllocatePerLine(t *testing.T) {
	src := bytes.Repeat([]byte("hello\n"), 64)
	var lines int
	allocs := testing.AllocsPerRun(100, func() {
		sc := NewRangeScanner(src, "f.hcl", bufio.ScanLines)
		lines = 0
		for sc.Scan() {
			lines++
		}
	})
	if lines != 64 {
		t.Fatalf("lines = %d, want 64", lines)
	}
	if allocs > 1 {
		t.Fatalf("allocs = %v, want at most 1", allocs)
	}
}
