package ebcdic

import "testing"

// ucmPage is what the .ucm file of a page says, written down from the file itself (not
// from the generated table): how many bytes have a character, and a few characters that
// stand somewhere else than in code page 37, or are not in it at all.
type ucmPage struct {
	ccsid    int
	assigned int
	spots    map[byte]rune
}

var ucmPages = []ucmPage{
	// Japanese Katakana: the small Latin letters stand where 37 has accented ones.
	{290, 228, map[byte]rune{0x46: 0xff66, 0x91: 0xff80, 0xbd: 0xff9d, 0x62: 'a', 0x70: '['}},
	// Korean: half-width Hangul.
	{833, 217, map[byte]rune{0x43: 0xffa1, 0x78: 0xffbe, 0xe0: 0x20a9, 0x70: '[', 0xb2: '\\'}},
	// Simplified Chinese, the single-byte half.
	{836, 165, map[byte]rune{0x4a: 0x00a3, 0x5b: 0x00a5, 0xa1: 0x203e, 0xe0: '$', 0xb2: '\\', 0xa0: '~'}},
	// Thai.
	{838, 256, map[byte]rune{0x42: 0x0e01, 0xab: 0x0e2a, 0xfc: 0x0e4d, 0x49: '[', 0x59: ']'}},
	// Japanese Latin: the small Latin letters stand where 37 has them.
	{1027, 228, map[byte]rune{0x42: 0xff61, 0x77: 0xff81, 0xbc: 0xff9d, 0xad: '[', 0xbd: ']', 0x81: 'a'}},
	// Baltic (Latvia, Lithuania).
	{1112, 256, map[byte]rune{0x42: 0x0161, 0x44: 0x0105, 0x8c: 0x0101, 0xfd: 0x0141}},
	// Estonia.
	{1122, 256, map[byte]rune{0x5b: 0x00c5, 0x7b: 0x00c4, 0xac: 0x0160, 0xc0: 0x00e4, 0x5a: 0x00a4}},
	// Ukraine.
	{1123, 256, map[byte]rune{0x43: 0x0491, 0x45: 0x0454, 0x47: 0x0456, 0xfe: 0x0427}},
	// Vietnam: letters with a horn, and tone marks that combine with the letter before.
	{1130, 256, map[byte]rune{0x46: 0x0103, 0x78: 0x20ab, 0x8c: 0x0111, 0xcd: 0x01b0, 0x58: 0x0303}},
	// Lao.
	{1132, 230, map[byte]rune{0x42: 0x0e81, 0x9b: 0x0eb5, 0xdd: 0x0edc, 0x49: '['}},
	// Cyrillic with the euro sign.
	{1154, 256, map[byte]rune{0x43: 0x0453, 0xe1: 0x20ac, 0xfe: 0x0427}},
	// Turkey with the euro sign.
	{1155, 256, map[byte]rune{0x4a: 0x00c7, 0x5a: 0x011e, 0x79: 0x0131, 0x9f: 0x20ac}},
	// Baltic with the euro sign.
	{1156, 256, map[byte]rune{0x42: 0x0161, 0x9f: 0x20ac, 0xfd: 0x0141}},
	// Estonia with the euro sign.
	{1157, 256, map[byte]rune{0x5a: 0x20ac, 0x5b: 0x00c5, 0xac: 0x0160}},
	// Ukraine with the euro sign.
	{1158, 256, map[byte]rune{0x43: 0x0491, 0xe1: 0x20ac}},
	// Thai with the euro sign.
	{1160, 256, map[byte]rune{0x42: 0x0e01, 0xfe: 0x20ac, 0xfc: 0x0e4d}},
	// Vietnam with the euro sign.
	{1164, 256, map[byte]rune{0x46: 0x0103, 0x9f: 0x20ac, 0x78: 0x20ab}},
	// Traditional Chinese, the single-byte half: a part of code page 37.
	{28709, 163, map[byte]rune{0x5b: '$', 0xe0: '\\', 0x4f: '|'}},
}

func TestUCMPages(t *testing.T) {
	for _, page := range ucmPages {
		cp, err := Get(page.ccsid)
		if err != nil {
			t.Errorf("%d: %v", page.ccsid, err)
			continue
		}
		table := tables[page.ccsid]

		// As many bytes have a character as the .ucm file has mappings. X'3F' is the one
		// byte that really is SUB; every other X'1A' in the table stands for "not assigned".
		assigned := 1
		for b, r := range table {
			if r != 0x1a {
				assigned++
			} else if b != 0x3f && cp.Decode(byte(b)) != Unprintable {
				t.Errorf("%d: byte %02X has no character and must show as the hollow box", page.ccsid, b)
			}
		}
		if table[0x3f] != 0x1a {
			t.Errorf("%d: X'3F' = %04X, want SUB", page.ccsid, table[0x3f])
		}
		if assigned != page.assigned {
			t.Errorf("%d: %d bytes have a character, the .ucm file has %d", page.ccsid, assigned, page.assigned)
		}

		// What is the same in every page a 5250 uses: the space, the digits, the capital
		// letters, and '?' where the substitute byte is.
		if cp.Encode(' ') != 0x40 || cp.Encode('?') != Substitute {
			t.Errorf("%d: the space or the question mark is not where every page has it", page.ccsid)
		}
		for i := 0; i < 10; i++ {
			if cp.Decode(byte(0xf0+i)) != rune('0'+i) {
				t.Errorf("%d: digit %d is not at X'%02X'", page.ccsid, i, 0xf0+i)
			}
		}
		for i, r := range "ABCDEFGHIJKLMNOPQRSTUVWXYZ" {
			// A-I at X'C1', J-R at X'D1', S-Z at X'E2'.
			want := byte(0xc1 + i)
			if i >= 18 {
				want = byte(0xe2 + i - 18)
			} else if i >= 9 {
				want = byte(0xd1 + i - 9)
			}
			if cp.Encode(r) != want {
				t.Errorf("%d: %c encodes to %02X, want %02X", page.ccsid, r, cp.Encode(r), want)
			}
		}

		// Every character of the page goes to its byte and comes back.
		second := map[byte]bool{}
		for _, b := range ucmDecodeOnly[page.ccsid] {
			second[b] = true
		}
		seen := map[rune]byte{}
		for b := 0x40; b <= 0xfe; b++ {
			r := cp.Decode(byte(b))
			if r == Unprintable {
				continue
			}
			if second[byte(b)] {
				// A second place of a character: it reads, and the character writes to its own byte.
				own := cp.Encode(r)
				if own == byte(b) || second[own] || cp.Decode(own) != r {
					t.Errorf("%d: byte %02X is a second place of %04X, which encodes to %02X", page.ccsid, b, r, own)
				}
				continue
			}
			if other, twice := seen[r]; twice {
				t.Errorf("%d: %04X is at %02X and at %02X", page.ccsid, r, other, b)
			}
			seen[r] = byte(b)
			if got := cp.Encode(r); got != byte(b) {
				t.Errorf("%d: byte %02X decodes to %04X, which encodes to %02X", page.ccsid, b, r, got)
			}
		}

		for b, want := range page.spots {
			if got := cp.Decode(b); got != want {
				t.Errorf("%d: byte %02X = %04X, the .ucm file says %04X", page.ccsid, b, got, want)
			}
			if got := cp.Encode(want); got != b {
				t.Errorf("%d: %04X encodes to %02X, the .ucm file says %02X", page.ccsid, want, got, b)
			}
		}
	}
	if got := len(Supported()); got != 25+len(ucmPages) {
		t.Errorf("%d pages, want %d", got, 25+len(ucmPages))
	}
}

// The Thai pages have a few tone marks at two bytes. Both read; the mark is written to the
// byte the .ucm file gives it both ways (|0), not to its second place (|3).
func TestUCMSecondPlaces(t *testing.T) {
	for _, c := range []struct {
		ccsid       int
		second, own byte
		r           rune
	}{
		{838, 0x51, 0xed, 0x0e48}, {838, 0xca, 0xee, 0x0e49}, {838, 0xe1, 0xef, 0x0e4a},
		{838, 0xfd, 0xfa, 0x0e4b}, {838, 0xfe, 0xfb, 0x0e4c},
		{1160, 0x51, 0xed, 0x0e48}, {1160, 0xca, 0xee, 0x0e49}, {1160, 0xe1, 0xef, 0x0e4a},
		{1160, 0xfd, 0xfa, 0x0e4b},
	} {
		cp := MustGet(c.ccsid)
		if cp.Decode(c.second) != c.r || cp.Decode(c.own) != c.r {
			t.Errorf("%d: %02X and %02X must both read as %04X", c.ccsid, c.second, c.own, c.r)
		}
		if got := cp.Encode(c.r); got != c.own {
			t.Errorf("%d: %04X encodes to %02X, want %02X", c.ccsid, c.r, got, c.own)
		}
	}
}

// The pages that came with the engine are untouched by the second-place rule.
func TestOldPagesKeepTheirEncoding(t *testing.T) {
	for _, ccsid := range []int{37, 273, 870, 1025, 1153} {
		cp := MustGet(ccsid)
		for b := 0x40; b <= 0xfe; b++ {
			if r := cp.Decode(byte(b)); r != Unprintable && cp.Encode(r) != byte(b) {
				t.Errorf("%d: byte %02X does not come back", ccsid, b)
			}
		}
	}
}
