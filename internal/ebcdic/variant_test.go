package ebcdic

import (
	"reflect"
	"testing"
)

// variants lists the variant characters of a text typed under a page, each once, in order.
func variants(cp *CodePage, text string) []string {
	var out []string
	seen := map[rune]bool{}
	for _, b := range cp.EncodeString(text) {
		if b <= 0x40 || !IsVariant(b) {
			continue
		}
		r := cp.Decode(b)
		if !seen[r] {
			seen[r] = true
			out = append(out, string(r))
		}
	}
	return out
}

func TestIsVariant(t *testing.T) {
	cp37 := MustGet(37)
	// Letters, digits and the punctuation every page shares are not variant, although the
	// Katakana page has its small letters elsewhere and some pages leave bytes unassigned.
	for _, r := range "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789 .,;:?()+-*/=%&_<>'" {
		if IsVariant(cp37.Encode(r)) {
			t.Errorf("%q must not be a variant character", r)
		}
	}
	for _, r := range "!@#$[]{}|\\^~" {
		if !IsVariant(cp37.Encode(r)) {
			t.Errorf("%q must be a variant character", r)
		}
	}
	for b := 0; b < 0x40; b++ {
		if IsVariant(byte(b)) {
			t.Errorf("byte %02X is a control and never variant", b)
		}
	}
	for _, c := range []struct {
		text string
		want []string
	}{
		{"pa!s@w!rd", []string{"!", "@"}},
		{"Passw0rd.", nil},
		{`a[b]{c}|d\e^f~g`, []string{"[", "]", "{", "}", "|", `\`, "^", "~"}},
	} {
		if got := variants(cp37, c.text); !reflect.DeepEqual(got, c.want) {
			t.Errorf("variants(%q) = %q, want %q", c.text, got, c.want)
		}
	}
	if got := variants(MustGet(273), "ge!heim"); !reflect.DeepEqual(got, []string{"!"}) {
		t.Errorf("273: %q", got)
	}
}
