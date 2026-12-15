package bijoyunicode

import (
	"strings"
	"unicode/utf8"
)

// normalizeBengali normalizes Bengali Unicode sequences toward canonical NFC form
// without altering non-Bengali characters:
//   - U+09DC (ড়) -> U+09A1 U+09BC (ড + ়)
//   - U+09DD (ঢ়) -> U+09A2 U+09BC (ঢ + ়)
//   - U+09DF (য়) -> U+09AF U+09BC (য + ়)
//   - ব + ় -> র
//   - ে + া -> ো, ে + ৗ -> ৌ
//   - ত + ্ + ZWJ -> ৎ
func normalizeBengali(input string) string {
	if input == "" {
		return ""
	}

	var b strings.Builder
	b.Grow(len(input))

	for i := 0; i < len(input); {
		r, size := utf8.DecodeRuneInString(input[i:])
		if r == utf8.RuneError && size == 1 {
			b.WriteByte(input[i])
			i++
			continue
		}

		switch r {
		case runeRra:
			b.WriteRune(runeDda)
			b.WriteRune(runeNukta)
			i += size
			continue
		case runeRrha:
			b.WriteRune(runeDdha)
			b.WriteRune(runeNukta)
			i += size
			continue
		case runeYya:
			b.WriteRune(runeYa)
			b.WriteRune(runeNukta)
			i += size
			continue
		case 'ব':
			if i+size < len(input) {
				nx, nxSize := utf8.DecodeRuneInString(input[i+size:])
				if nx == runeNukta {
					b.WriteRune(runeRa)
					i += size + nxSize
					continue
				}
			}
		case runeEKar:
			if i+size < len(input) {
				nx, nxSize := utf8.DecodeRuneInString(input[i+size:])
				if nx == runeAaKar {
					b.WriteRune(runeOKar)
					i += size + nxSize
					continue
				}
				if nx == runeAuLength {
					b.WriteRune(runeOuKar)
					i += size + nxSize
					continue
				}
			}
		case 'ত':
			if i+size < len(input) {
				nx, nxSize := utf8.DecodeRuneInString(input[i+size:])
				if nx == runeHasanta && i+size+nxSize < len(input) {
					nx2, nx2Size := utf8.DecodeRuneInString(input[i+size+nxSize:])
					if nx2 == runeZWJ {
						b.WriteRune(runeKhandaTa)
						i += size + nxSize + nx2Size
						continue
					}
				}
			}
		}

		b.WriteRune(r)
		i += size
	}

	return b.String()
}
