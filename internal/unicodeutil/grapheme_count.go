// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package unicodeutil

// GraphemeCount reports how many grapheme clusters buf contains.
func GraphemeCount(buf []byte) (int, error) {
	n := 0
	for i := 0; i < len(buf); i++ {
		if buf[i] >= 0x80 || (i+1 < len(buf) && buf[i+1] >= 0x80) {
			rest, err := countGraphemes(buf[i:])
			return n + rest, err
		}
		if buf[i] == '\r' && i+1 < len(buf) && buf[i+1] == '\n' {
			continue
		}
		n++
	}
	return n, nil
}

func countGraphemes(buf []byte) (int, error) {
	n := 0
	for len(buf) > 0 {
		advance, _, err := ScanGraphemeClusters(buf, true)
		if err != nil {
			return n, err
		}
		if advance <= 0 {
			return n, nil
		}
		n++
		buf = buf[advance:]
	}
	return n, nil
}
