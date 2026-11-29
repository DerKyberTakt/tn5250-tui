package ebcdic

import "sync"

// katakana is the one page whose small Latin letters do not stand where every other page
// has them (X'81'-X'A9' hold Katakana there). Counted in, every small letter would be a
// variant character.
const katakana = 290

var (
	variantOnce sync.Once
	variant     [256]bool
)

// IsVariant reports whether byte b means a different character in at least two of the code
// pages: the "variant" characters ! @ # $ [ ] { } | \ ^ ~ and the national letters. A page
// that does not assign the byte has no say, and the Katakana page 290 is left aside (see
// katakana). Bytes below X'40' are nulls and controls and never variant.
func IsVariant(b byte) bool {
	variantOnce.Do(func() {
		var pages []*CodePage
		for _, id := range Supported() {
			if id == katakana {
				continue
			}
			if cp, err := Get(id); err == nil {
				pages = append(pages, cp)
			}
		}
		for b := 0x40; b < 256; b++ {
			first := Unprintable
			for _, cp := range pages {
				r := cp.Decode(byte(b))
				if r == Unprintable {
					continue
				}
				if first == Unprintable {
					first = r
				} else if r != first {
					variant[b] = true
					break
				}
			}
		}
	})
	return variant[b]
}
