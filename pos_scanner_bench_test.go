package hcl

import (
	"bufio"
	"bytes"
	"testing"
)

func rangeScannerSrc(n int) []byte {
	return bytes.Repeat([]byte("attr = \"value\"\n"), n)
}

func BenchmarkRangeScannerLines(b *testing.B) {
	for _, n := range []int{32, 4096} {
		src := rangeScannerSrc(n)
		name := "small"
		if n > 1000 {
			name = "large"
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(src)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				sc := NewRangeScanner(src, "f.hcl", bufio.ScanLines)
				lines := 0
				for sc.Scan() {
					lines++
				}
				if lines != n {
					b.Fatalf("lines = %d, want %d", lines, n)
				}
			}
		})
	}
}

func BenchmarkDiagnosticText(b *testing.B) {
	for _, n := range []int{32, 4096} {
		src := rangeScannerSrc(n)
		name := "small"
		if n > 1000 {
			name = "large"
		}
		file := &File{Bytes: src}
		diag := &Diagnostic{
			Severity: DiagError,
			Summary:  "Unsupported argument",
			Detail:   "An argument named \"attr\" is not expected here.",
			Subject: &Range{
				Filename: "f.hcl",
				Start:    Pos{Byte: 0, Line: 1, Column: 1},
				End:      Pos{Byte: 4, Line: 1, Column: 5},
			},
		}
		files := map[string]*File{"f.hcl": file}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(src)))
			var buf bytes.Buffer
			w := NewDiagnosticTextWriter(&buf, files, 80, false)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				buf.Reset()
				if err := w.WriteDiagnostic(diag); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
