package bijoyunicode

import (
	"strings"
	"unicode/utf8"
)

// UnicodeToBijoy converts standard Unicode Bengali text to legacy Bijoy encoding (Bijoy 52 default).
// Non-Bengali text such as English words, URLs, emails, whitespace, and other scripts are preserved.
func UnicodeToBijoy(input string) string {
	if input == "" {
		return ""
	}
	out, _ := unicodeToBijoyInternal(input, defaultConfig())
	return out
}

type glyphKind uint8

const (
	glyphFull glyphKind = iota
	glyphHalf
	glyphSecond
	glyphLigature
	glyphHasanta
)

type bijoyGlyph struct {
	code string
	kind glyphKind
	cons rune // final consonant represented by this glyph
}

func unicodeToBijoyInternal(input string, cfg config) (string, error) {
	if cfg.normalize {
		input = normalizeBengali(input)
	}
	u := foldUnicodeRunes(input)
	m := len(u)
	if m == 0 {
		return "", nil
	}

	var out strings.Builder
	out.Grow(len(input))

	at := func(idx int) rune {
		if idx < 0 || idx >= m {
			return 0
		}
		return u[idx]
	}

	var lastOutRune rune
	hasLastOut := false
	writeStr := func(s string) {
		if s == "" {
			return
		}
		out.WriteString(s)
		lastOutRune, _ = utf8.DecodeLastRuneInString(s)
		hasLastOut = true
	}
	writeRune := func(r rune) {
		out.WriteRune(r)
		lastOutRune = r
		hasLastOut = true
	}
	atWordStart := func() bool {
		if !hasLastOut {
			return true
		}
		switch lastOutRune {
		case ' ', '\t', '\n', '\r', '\v', '\f', '(', '[', '{', '"', '\'', '-', '/', 'Ò', 'Ô':
			return true
		default:
			return false
		}
	}

	cons := make([]rune, 0, 6)
	glyphsBuf := make([]bijoyGlyph, 0, 8)
	modsBuf := make([]byte, 0, 8)
	for i := 0; i < m; {
		c := u[i]

		if isBanglaConsonant(c) {
			hasRef := false
			if c == runeRa && at(i+1) == runeHasanta {
				if isBanglaConsonant(at(i + 2)) {
					hasRef = true
					i += 2
				} else if at(i+2) == runeZWJ && isBanglaConsonant(at(i+3)) {
					hasRef = true
					i += 3
				}
			}

			cons = cons[:0]
			cons = append(cons, u[i])
			i++

			finalHas := false
			for {
				a := at(i)
				if a == runeHasanta {
					b := at(i + 1)
					if isBanglaConsonant(b) {
						cons = append(cons, b)
						i += 2
						continue
					}
					finalHas = true
					if b == runeZWNJ || b == runeZWJ {
						i += 2
					} else {
						i++
					}
					break
				}
				if a == runeZWJ && at(i+1) == runeHasanta && isBanglaConsonant(at(i+2)) {
					cons = append(cons, at(i+2))
					i += 3
					continue
				}
				break
			}

			kar := rune(0)
			chandraFirst := false
			if !finalHas {
				if at(i) == runeChandra && isBanglaKar(at(i+1)) {
					kar = at(i + 1)
					chandraFirst = true
					i += 2
				} else if isBanglaKar(at(i)) {
					kar = at(i)
					i++
				}
			}

			modsBuf = modsBuf[:0]
			if chandraFirst {
				modsBuf = append(modsBuf, 'u')
			}
			for at(i) == runeAnusvara || at(i) == runeVisarga || at(i) == runeChandra {
				modsBuf = append(modsBuf, encodeModifier(at(i)))
				i++
			}

			wordStart := atWordStart()
			if len(cons) == 1 {
				lastOut, err := writeSingleConsonantSyllable(&out, cons[0], hasRef, kar, modsBuf, finalHas, cfg, wordStart)
				if err != nil {
					return "", err
				}
				lastOutRune = lastOut
				hasLastOut = true
			} else {
				glyphsBuf = buildClusterGlyphs(glyphsBuf[:0], cons, cfg.variant)
				lastOut, err := writeMultiConsonantSyllable(&out, cons, glyphsBuf, hasRef, kar, modsBuf, finalHas, cfg, wordStart)
				if err != nil {
					return "", err
				}
				if lastOut != 0 {
					lastOutRune = lastOut
					hasLastOut = true
				}
			}
			continue
		}

		if vowelStr, ok := unicodeVowels[c]; ok {
			writeStr(vowelStr)
			i++
			if at(i) == runeHasanta && at(i+1) == runeYa {
				writeRune('¨')
				i += 2
			} else if at(i) == runeZWJ && at(i+1) == runeHasanta && at(i+2) == runeYa {
				writeRune('¨')
				i += 3
			}
			continue
		}

		if signStr, ok := unicodeSigns[c]; ok {
			writeStr(signStr)
			i++
			continue
		}

		if isBanglaKar(c) {
			if c == '\u09C4' && cfg.strictMode {
				return "", &ConversionError{Op: "UnicodeToBijoy", Position: i, Sequence: string(c), Err: ErrUnrecognizedSequence}
			}
			writeStr(encodeStandaloneKar(c, atWordStart()))
			i++
			continue
		}

		if c == runeHasanta {
			writeRune('&')
			i++
			continue
		}

		if c == runeZWJ || c == runeZWNJ {
			i++
			continue
		}

		if cfg.strictMode && isBanglaBlockRune(c) {
			return "", &ConversionError{Op: "UnicodeToBijoy", Position: i, Sequence: string(c), Err: ErrUnrecognizedSequence}
		}

		writeRune(c)
		i++
	}

	return out.String(), nil
}

func foldUnicodeRunes(input string) []rune {
	u := make([]rune, 0, len(input))
	for i := 0; i < len(input); {
		r, size := utf8.DecodeRuneInString(input[i:])
		if r == utf8.RuneError && size == 1 {
			u = append(u, rune(input[i]))
			i++
			continue
		}
		if r == 'ব' && i+size < len(input) {
			nx, nxSize := utf8.DecodeRuneInString(input[i+size:])
			if nx == runeNukta {
				u = append(u, runeRa)
				i += size + nxSize
				continue
			}
		}
		if (r == runeDda || r == runeDdha || r == runeYa) && i+size < len(input) {
			nx, nxSize := utf8.DecodeRuneInString(input[i+size:])
			if nx == runeNukta {
				switch r {
				case runeDda:
					u = append(u, runeRra)
				case runeDdha:
					u = append(u, runeRrha)
				case runeYa:
					u = append(u, runeYya)
				}
				i += size + nxSize
				continue
			}
		}
		if r == runeEKar && i+size < len(input) {
			nx, nxSize := utf8.DecodeRuneInString(input[i+size:])
			if nx == runeAaKar {
				u = append(u, runeOKar)
				i += size + nxSize
				continue
			}
			if nx == runeAuLength {
				u = append(u, runeOuKar)
				i += size + nxSize
				continue
			}
		}
		if r == 'ত' && i+size < len(input) {
			nx, nxSize := utf8.DecodeRuneInString(input[i+size:])
			if nx == runeHasanta && i+size+nxSize < len(input) {
				nx2, nx2Size := utf8.DecodeRuneInString(input[i+size+nxSize:])
				if nx2 == runeZWJ {
					u = append(u, runeKhandaTa)
					i += size + nxSize + nx2Size
					continue
				}
			}
		}
		u = append(u, r)
		i += size
	}
	return u
}

func isBanglaKar(r rune) bool {
	return isBanglaPreKar(r) || isBanglaPostKar(r)
}

func encodeModifier(r rune) byte {
	switch r {
	case runeAnusvara:
		return 's'
	case runeVisarga:
		return 't'
	default:
		return 'u'
	}
}

func encodeStandaloneKar(r rune, wordStart bool) string {
	switch r {
	case runeAaKar:
		return "v"
	case runeIKar:
		return "w"
	case runeIiKar:
		return "x"
	case runeUKar:
		return "y"
	case runeUuKar:
		return "~"
	case runeRiKar:
		return "…"
	case runeEKar:
		if wordStart {
			return "†"
		}
		return "‡"
	case runeOiKar:
		if wordStart {
			return "ˆ"
		}
		return "‰"
	case runeOKar:
		return "‡v"
	case runeOuKar:
		return "‡Š"
	case runeAuLength:
		return "Š"
	default:
		return string(r)
	}
}

func writeSingleConsonantSyllable(out *strings.Builder, c0 rune, hasRef bool, kar rune, mods []byte, finalHas bool, cfg config, wordStart bool) (rune, error) {
	classic := cfg.variant == SutonnyMJ
	g := unicodeConsonants[c0]
	var pre, post rune
	var extraPost rune

	if kar != 0 {
		switch kar {
		case runeIKar:
			pre = 'w'
		case runeEKar, runeOKar, runeOuKar:
			if wordStart {
				pre = '†'
			} else {
				pre = '‡'
			}
			if kar == runeOKar {
				post = 'v'
			} else if kar == runeOuKar {
				post = 'Š'
			}
		case runeOiKar:
			if wordStart {
				pre = 'ˆ'
			} else {
				pre = '‰'
			}
		case runeAaKar:
			post = 'v'
		case runeIiKar:
			post = 'x'
		case runeAuLength:
			post = 'Š'
		case runeUKar:
			switch c0 {
			case 'গ':
				g = '¸'
			case 'শ':
				g = 'ï'
			case 'হ':
				g = 'û'
			case runeRa:
				if classic {
					post = '“'
				} else {
					post = 'æ'
				}
			case runeRra, runeRrha:
				if classic {
					post = '–'
				} else {
					post = 'z'
				}
			default:
				if wideKarConsonants[c0] {
					post = 'y'
				} else {
					post = 'z'
				}
			}
		case runeUuKar:
			if c0 == runeRa {
				post = 'ƒ'
			} else if classic && !wideKarConsonants[c0] {
				post = '‚'
			} else {
				post = '~'
			}
		case runeRiKar:
			if c0 == 'হ' {
				g = 'ü'
			} else if wideKarConsonants[c0] {
				post = '„'
			} else {
				post = '…'
			}
		default:
			if cfg.strictMode {
				return 0, &ConversionError{Op: "UnicodeToBijoy", Position: -1, Sequence: string(kar), Err: ErrUnrecognizedSequence}
			}
			extraPost = kar
		}
	}

	var lastOut rune
	if pre != 0 {
		out.WriteRune(pre)
		lastOut = pre
	}
	out.WriteRune(g)
	lastOut = g
	if post != 0 {
		out.WriteRune(post)
		lastOut = post
	}
	if extraPost != 0 {
		out.WriteRune(extraPost)
		lastOut = extraPost
	}
	if hasRef {
		out.WriteRune('©')
		lastOut = '©'
	}
	if len(mods) > 0 {
		out.Write(mods)
		lastOut = rune(mods[len(mods)-1])
	}
	if finalHas {
		out.WriteByte('&')
		lastOut = '&'
	}
	return lastOut, nil
}

func writeMultiConsonantSyllable(out *strings.Builder, cons []rune, glyphs []bijoyGlyph, hasRef bool, kar rune, mods []byte, finalHas bool, cfg config, wordStart bool) (rune, error) {
	classic := cfg.variant == SutonnyMJ
	lastIdx := len(glyphs) - 1
	endsYa := len(glyphs) > 1 && glyphs[lastIdx].code == "¨"

	karGlyphIdx := lastIdx
	karCons := cons[len(cons)-1]
	if endsYa {
		karGlyphIdx = lastIdx - 1
		karCons = cons[len(cons)-2]
	}
	karGlyph := &glyphs[karGlyphIdx]

	var pre, post rune
	var extraPost rune
	if kar != 0 {
		switch kar {
		case runeIKar:
			pre = 'w'
		case runeEKar, runeOKar, runeOuKar:
			if wordStart {
				pre = '†'
			} else {
				pre = '‡'
			}
			if kar == runeOKar {
				post = 'v'
			} else if kar == runeOuKar {
				post = 'Š'
			}
		case runeOiKar:
			if wordStart {
				pre = 'ˆ'
			} else {
				pre = '‰'
			}
		case runeAaKar:
			post = 'v'
		case runeIiKar:
			post = 'x'
		case runeAuLength:
			post = 'Š'
		case runeUKar:
			if karGlyph.kind == glyphFull && karGlyph.code == "M" {
				karGlyph.code = "¸"
			} else if karGlyph.kind == glyphFull && karGlyph.code == "k" {
				karGlyph.code = "ï"
			} else if karGlyph.kind == glyphFull && karGlyph.code == "n" {
				karGlyph.code = "û"
			} else if !endsYa && karCons == 'ত' && karGlyph.kind != glyphFull &&
				(strings.HasSuffix(karGlyph.code, "Í") || strings.HasSuffix(karGlyph.code, "—")) &&
				utf8.RuneCountInString(karGlyph.code) <= 2 {
				switch karGlyph.code {
				case "šÍ", "š—":
					karGlyph.code = "š‘"
				case "¯Í", "¯—":
					karGlyph.code = "¯‘"
				default:
					runes := []rune(karGlyph.code)
					karGlyph.code = string(runes[:len(runes)-1]) + "‘"
				}
			} else if karCons == runeRa && endsWithRaGlyph(karGlyph.code) {
				if classic {
					post = '“'
				} else {
					post = 'æ'
				}
			} else if karCons == runeRra || karCons == runeRrha {
				if classic {
					post = '–'
				} else {
					post = 'z'
				}
			} else if !endsYa && len(cons) >= 2 && cons[len(cons)-2] == 'ষ' && karCons == 'ণ' {
				post = 'z'
			} else if wideKarConsonants[karCons] {
				post = 'y'
			} else {
				post = 'z'
			}
		case runeUuKar:
			if karCons == runeRa && endsWithRaGlyph(karGlyph.code) {
				post = 'ƒ'
			} else if classic && !wideKarConsonants[karCons] {
				post = '‚'
			} else {
				post = '~'
			}
		case runeRiKar:
			if karGlyph.kind == glyphFull && karGlyph.code == "n" {
				karGlyph.code = "ü"
			} else if wideKarConsonants[karCons] {
				post = '„'
			} else {
				post = '…'
			}
		default:
			if cfg.strictMode {
				return 0, &ConversionError{Op: "UnicodeToBijoy", Position: -1, Sequence: string(kar), Err: ErrUnrecognizedSequence}
			}
			extraPost = kar
		}
	}

	var lastOut rune
	if pre != 0 {
		out.WriteRune(pre)
		lastOut = pre
	}

	belowKar := kar == runeUKar || kar == runeUuKar || kar == runeRiKar
	for k := range glyphs {
		if endsYa && k == lastIdx {
			if belowKar && post != 0 {
				out.WriteRune(post)
				lastOut = post
				post = 0
			}
			if hasRef {
				out.WriteRune('©')
				lastOut = '©'
			}
		}
		if glyphs[k].code != "" {
			out.WriteString(glyphs[k].code)
			lastOut, _ = utf8.DecodeLastRuneInString(glyphs[k].code)
		}
	}

	if post != 0 {
		out.WriteRune(post)
		lastOut = post
	}
	if extraPost != 0 {
		out.WriteRune(extraPost)
		lastOut = extraPost
	}
	if hasRef && !endsYa {
		out.WriteRune('©')
		lastOut = '©'
	}
	if len(mods) > 0 {
		out.Write(mods)
		lastOut = rune(mods[len(mods)-1])
	}
	if finalHas {
		out.WriteByte('&')
		lastOut = '&'
	}
	return lastOut, nil
}

func endsWithRaGlyph(code string) bool {
	last, _ := utf8.DecodeLastRuneInString(code)
	return raGlyphSuffixes[last]
}

func buildClusterGlyphs(glyphs []bijoyGlyph, cons []rune, variant BijoyVariant) []bijoyGlyph {
	n := len(cons)
	pos := 0
	fresh := true

	for pos < n {
		if fresh {
			if n-pos >= 2 {
				if val, matchedCount, ok := unicodeConjTrie.matchLongestJoined(cons[pos:], runeHasanta, 4); ok {
					glyphs = append(glyphs, bijoyGlyph{
						code: val.forVariant(variant),
						kind: glyphLigature,
						cons: cons[pos+matchedCount-1],
					})
					pos += matchedCount
					fresh = false
					continue
				}
			}

			c := cons[pos]
			if pos+1 < n {
				nx := cons[pos+1]
				hasSecond := hasSecondHalf(nx) || (pos+2 < n && hasSecondHalfTwo(nx, cons[pos+2]))
				if !hasSecond {
					if h, ok := resolveFirstHalf(c, nx); ok {
						glyphs = append(glyphs, bijoyGlyph{
							code: runeStr(h),
							kind: glyphHalf,
							cons: c,
						})
						pos++
						fresh = true
						continue
					}
				}
			}

			full := unicodeConsonants[c]
			glyphs = append(glyphs, bijoyGlyph{
				code: runeStr(full),
				kind: glyphFull,
				cons: c,
			})
			pos++
			fresh = false
			continue
		}

		prev := &glyphs[len(glyphs)-1]
		if pos+1 < n {
			if code, ok := resolveSecondHalfTwo(cons[pos], cons[pos+1]); ok {
				glyphs = append(glyphs, bijoyGlyph{
					code: runeStr(code),
					kind: glyphSecond,
					cons: cons[pos+1],
				})
				pos += 2
				continue
			}
		}
		if code, ok := resolveSecondHalf(cons[pos], prev, variant); ok {
			glyphs = append(glyphs, bijoyGlyph{
				code: runeStr(code),
				kind: glyphSecond,
				cons: cons[pos],
			})
			pos++
			continue
		}

		glyphs = append(glyphs, bijoyGlyph{
			code: "&",
			kind: glyphHasanta,
		})
		fresh = true
	}

	return glyphs
}

func hasSecondHalf(c rune) bool {
	_, ok := unicodeSecondHalfRune[c]
	return ok
}

func hasSecondHalfTwo(c1, c2 rune) bool {
	return (c1 == 'ক' && c2 == 'র') || (c1 == 'ত' && c2 == 'র') || (c1 == 'ভ' && c2 == 'র')
}

func resolveFirstHalf(c, next rune) (rune, bool) {
	h, ok := unicodeFirstHalf[c]
	if !ok {
		return 0, false
	}
	if c == 'ন' {
		if next == 'ত' || next == 'থ' || next == 'ব' {
			return 'š', true
		}
		return '›', true
	}
	if c == 'দ' {
		if next == 'ভ' {
			return '™', true
		}
		return '˜', true
	}
	return h, true
}

func resolveSecondHalfTwo(c1, c2 rune) (rune, bool) {
	if c1 == 'ক' && c2 == 'র' {
		return 'Œ', true
	}
	if c1 == 'ত' && c2 == 'র' {
		return '¿', true
	}
	if c1 == 'ভ' && c2 == 'র' {
		return '£', true
	}
	return 0, false
}

func resolveSecondHalf(c rune, prev *bijoyGlyph, variant BijoyVariant) (rune, bool) {
	base, ok := unicodeSecondHalfRune[c]
	if !ok {
		return 0, false
	}
	isHalf := prev != nil && prev.kind == glyphHalf
	switch c {
	case 'ব':
		if isHalf {
			return '^', true
		}
		if prev != nil && prev.kind != glyphFull {
			return '¡', true
		}
		switch prev.cons {
		case 'স', 'ষ', 'ম', 'ন', 'দ', 'ণ':
			return '^', true
		case 'ধ', 'ব', 'হ':
			return 'Ÿ', true
		case 'শ', 'গ', 'প', 'ল':
			return '¦', true
		default:
			return '¡', true
		}
	case 'ম':
		if isHalf {
			return '§', true
		}
		return '¥', true
	case 'র':
		if prev != nil && prev.kind == glyphFull {
			if prev.code == "c" || prev.code == "M" {
				return 'Ö', true
			}
			if prev.code == "d" {
				return '«', true
			}
		}
		return 'ª', true
	case 'ত':
		if isHalf && variant != SutonnyMJ {
			return 'Í', true
		}
		return '—', true
	case 'ল':
		if variant == SutonnyMJ {
			return '¬', true
		}
		return 'ø', true
	default:
		return base, true
	}
}

var bijoySingleRuneStrings = map[rune]string{
	'K': "K", 'L': "L", 'M': "M", 'N': "N", 'O': "O", 'P': "P", 'Q': "Q", 'R': "R", 'S': "S", 'T': "T",
	'U': "U", 'V': "V", 'W': "W", 'X': "X", 'Y': "Y", 'Z': "Z", '_': "_", '`': "`", 'a': "a", 'b': "b",
	'c': "c", 'd': "d", 'e': "e", 'f': "f", 'g': "g", 'h': "h", 'i': "i", 'j': "j", 'k': "k", 'l': "l",
	'm': "m", 'n': "n", 'o': "o", 'p': "p", 'q': "q", '^': "^", '&': "&",
	'¤': "¤", '®': "®", '¯': "¯", 'š': "š", '›': "›", '˜': "˜", '™': "™", '•': "•", '”': "”",
	'¨': "¨", 'ª': "ª", 'Ö': "Ö", '«': "«", 'Ÿ': "Ÿ", '¡': "¡", '¦': "¦", '¢': "¢", '£': "£",
	'¥': "¥", '§': "§", '¬': "¬", 'ø': "ø", 'œ': "œ", 'è': "è", 'ú': "ú", '‹': "‹", 'Œ': "Œ",
	'¿': "¿", 'Í': "Í", '—': "—", '’': "’",
}

func runeStr(r rune) string {
	if s, ok := bijoySingleRuneStrings[r]; ok {
		return s
	}
	return string(r)
}
