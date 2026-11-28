// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package unicodeutil

import (
	"bytes"
	"math/rand"
	"testing"
)

func TestGraphemeCountMatchesScanner(t *testing.T) {
	samples := []string{
		"",
		"a",
		"abc",
		"\n",
		"\r",
		"\r\n",
		"a\r\nb",
		"a\rb",
		"\r\n\r\n",
		"\n\r",
		"é",
		"e\u0301",
		"👍",
		"a👍b",
		"👨\u200d👩\u200d👧",
		"line\r\n👍\r\nend",
		"a\u0301b",
		"xe\u0301y",
	}
	for _, s := range samples {
		buf := []byte(s)
		got, err := GraphemeCount(buf)
		if err != nil {
			t.Fatalf("GraphemeCount(%q) error: %v", s, err)
		}
		if want := referenceGraphemeCount(buf); got != want {
			t.Fatalf("GraphemeCount(%q) = %d, want %d", s, got, want)
		}
	}
}

func TestGraphemeCountDoesNotAllocate(t *testing.T) {
	buf := bytes.Repeat([]byte("locals { a = 1 }\n"), 32)
	var n int
	var err error
	allocs := testing.AllocsPerRun(200, func() {
		n, err = GraphemeCount(buf)
	})
	if err != nil || n == 0 {
		t.Fatalf("GraphemeCount = %d, %v", n, err)
	}
	if allocs != 0 {
		t.Fatalf("GraphemeCount allocs = %v, want 0", allocs)
	}
}

func TestGraphemeCountRandomMatchesScanner(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	buf := make([]byte, 48)
	for n := 0; n < 2000; n++ {
		l := r.Intn(len(buf) + 1)
		if _, err := r.Read(buf[:l]); err != nil {
			t.Fatal(err)
		}
		got, err := GraphemeCount(buf[:l])
		if err != nil {
			t.Fatal(err)
		}
		if want := referenceGraphemeCount(buf[:l]); got != want {
			t.Fatalf("GraphemeCount(%q) = %d, want %d", buf[:l], got, want)
		}
	}
}

func referenceGraphemeCount(buf []byte) int {
	n := 0
	for len(buf) > 0 {
		advance, _, err := ScanGraphemeClusters(buf, true)
		if err != nil || advance <= 0 {
			return n
		}
		n++
		buf = buf[advance:]
	}
	return n
}
