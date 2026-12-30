package hcl

import "testing"

func decodeExpectError(t *testing.T, input string, out interface{}) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Decode(%q) panicked: %v", input, r)
		}
	}()
	if err := Decode(out, input); err == nil {
		t.Errorf("Decode(%q) succeeded, want an error", input)
	}
}

func unmarshalExpectError(t *testing.T, input string, out interface{}) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Unmarshal(%q) panicked: %v", input, r)
		}
	}()
	if err := Unmarshal([]byte(input), out); err == nil {
		t.Errorf("Unmarshal(%q) succeeded, want an error", input)
	}
}

func TestDecodeMalformedStringEscapes(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"json octal escape", `{"a":"\400"}`},
		{"json octal escape key", `{"\70000":1}`},
		{"json unicode escape out of range", `{"a":"\UFFFFFFFF"}`},
		{"json surrogate escape", `{"a":"\uD800"}`},
		{"native octal escape", `a = "\400"`},
		{"native octal escape key", `"\400" = 1`},
		{"native key with octal escape", `t"\400n"{}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var iface interface{}
			decodeExpectError(t, tc.input, &iface)

			var values map[string]interface{}
			decodeExpectError(t, tc.input, &values)

			var config struct {
				A string `hcl:"a"`
			}
			decodeExpectError(t, tc.input, &config)

			var unmarshaled interface{}
			unmarshalExpectError(t, tc.input, &unmarshaled)
		})
	}
}

func TestDecodeMalformedJSONEscapeAtEOF(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"hex escape", `{"\x`},
		{"octal escape", `{"\0`},
		{"value octal escape", `{"a":"\0`},
		{"unicode escape", `{"\u`},
		{"short unicode escape", `{"\U0001234`},
		{"short hex escape", `{"a":"\x4`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Parse(tc.input); err == nil {
				t.Errorf("Parse(%q) succeeded, want an error", tc.input)
			}

			var iface interface{}
			decodeExpectError(t, tc.input, &iface)

			var unmarshaled interface{}
			unmarshalExpectError(t, tc.input, &unmarshaled)
		})
	}
}

func TestDecodeValidStringEscapes(t *testing.T) {
	var jsonValues map[string]string
	if err := Decode(&jsonValues, `{"octal":"\101","hex":"\x41","unicode":"\u00e9"}`); err != nil {
		t.Fatalf("Decode JSON string escapes: %v", err)
	}
	wantJSON := map[string]string{"octal": "A", "hex": "A", "unicode": "é"}
	for k, want := range wantJSON {
		if got := jsonValues[k]; got != want {
			t.Errorf("JSON %s = %q, want %q", k, got, want)
		}
	}

	var nativeValues map[string]string
	if err := Decode(&nativeValues, "octal = \"\\101\"\nhex = \"\\x41\"\nunicode = \"\\U0001F600\"\n"); err != nil {
		t.Fatalf("Decode native string escapes: %v", err)
	}
	wantNative := map[string]string{"octal": "A", "hex": "A", "unicode": "😀"}
	for k, want := range wantNative {
		if got := nativeValues[k]; got != want {
			t.Errorf("native %s = %q, want %q", k, got, want)
		}
	}
}
