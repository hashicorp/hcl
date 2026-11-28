package hclwrite

import "testing"

func formatBenchSrc(n int) []byte {
	line := []byte("  attr_name = \"quoted-value\"\n")
	b := make([]byte, 0, len(line)*n+16)
	b = append(b, "locals {\n"...)
	for i := 0; i < n; i++ {
		b = append(b, line...)
	}
	b = append(b, "}\n"...)
	return b
}

func BenchmarkFormat(b *testing.B) {
	for _, n := range []int{32, 4096} {
		src := formatBenchSrc(n)
		name := "small"
		if n > 1000 {
			name = "large"
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(src)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				out := Format(src)
				if len(out) == 0 {
					b.Fatal("empty")
				}
			}
		})
	}
}
