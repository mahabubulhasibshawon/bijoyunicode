package bijoyunicode

import (
	"strings"
	"unicode/utf8"
)

const runeRefMarker = '\uE000' // internal sentinel for visual-order reph (©)

type b2uAtom struct {
	r      rune
	opaque bool
}

// BijoyToUnicode converts legacy Bijoy (ANSI/SutonnyMJ/Bijoy 52) text to standard Unicode Bengali.
// Unknown characters, English words/URLs/emails, and unrelated Unicode scripts are preserved.
func BijoyToUnicode(input string) string {
	if input == "" {
		return ""
	}
	out, _ := bijoyToUnicodeInternal(input, defaultConfig())
	return out
}

// Convert converts input in the specified conversion direction.
func Convert(input string, direction Direction) (string, error) {
	return convertWithConfig(input, direction, defaultConfig())
}

func convertWithConfig(input string, direction Direction, cfg config) (string, error) {
	if err := cfg.validate(); err != nil {
		return "", &ConversionError{Op: "Convert", Position: -1, Err: err}
	}
	if !direction.IsValid() {
		return "", &ConversionError{Op: "Convert", Position: -1, Err: ErrInvalidDirection}
	}
	if !utf8.ValidString(input) {
		pos := firstInvalidUTF8Byte(input)
		return "", &ConversionError{Op: "Convert", Position: pos, Err: ErrInvalidUTF8}
	}
	if input == "" {
		return "", nil
	}
	switch direction {
	case BijoyToUnicodeDirection:
		return bijoyToUnicodeInternal(input, cfg)
	case UnicodeToBijoyDirection:
		return unicodeToBijoyInternal(input, cfg)
	default:
		return "", &ConversionError{Op: "Convert", Position: -1, Err: ErrInvalidDirection}
	}
}

func firstInvalidUTF8Byte(s string) int {
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			return i
		}
		i += size
	}
	return -1
}

func bijoyToUnicodeInternal(input string, cfg config) (string, error) {
	atoms, err := tokenizeBijoy(input, cfg)
	if err != nil {
		return "", err
	}
	out, err := reorderBijoyAtoms(atoms, cfg)
	if err != nil {
		return "", err
	}
	if cfg.normalize {
		out = normalizeBengali(out)
	}
	return out, nil
}

func tokenizeBijoy(input string, cfg config) ([]b2uAtom, error) {
	atoms := make([]b2uAtom, 0, len(input))
	lastLive := rune(0)

	pushLive := func(r rune) {
		if r == runeHasanta && lastLive == runeHasanta {
			return
		}
		atoms = append(atoms, b2uAtom{r: r})
		lastLive = r
	}
	pushLiveString := func(s string) {
		for _, r := range s {
			pushLive(r)
		}
	}
	pushOpaque := func(r rune) {
		atoms = append(atoms, b2uAtom{r: r, opaque: true})
		lastLive = 0
	}
	pushOpaqueBytes := func(s string) {
		for i := 0; i < len(s); {
			r, size := utf8.DecodeRuneInString(s[i:])
			if r == utf8.RuneError && size == 1 {
				atoms = append(atoms, b2uAtom{r: rune(s[i]), opaque: true})
				lastLive = 0
				i++
				continue
			}
			pushOpaque(r)
			i += size
		}
	}

	lastIsCons := func() bool {
		return isBanglaConsonant(lastLive) || lastLive == runeNukta
	}
	lastIsConsOrHas := func() bool {
		return lastIsCons() || lastLive == runeHasanta
	}
	lastIsBangla := func() bool {
		return isBanglaLetterish(lastLive)
	}

	n := len(input)
	for i := 0; i < n; {
		// Preserve unmistakable URLs and email addresses verbatim.
		if spanLen := matchProtectedSpan(input, i); spanLen > 0 {
			pushOpaqueBytes(input[i : i+spanLen])
			i += spanLen
			continue
		}

		// Longest-match-first for multi-rune Bijoy sequences (e.g. "Av", "i¨").
		if seqVal, seqLen, ok := bijoySeqTrie.matchLongest(input[i:]); ok {
			pushLiveString(seqVal)
			i += seqLen
			continue
		}

		r, size := utf8.DecodeRuneInString(input[i:])
		if r == utf8.RuneError && size == 1 {
			if cfg.strictMode {
				return nil, &ConversionError{Op: "BijoyToUnicode", Position: i, Err: ErrInvalidUTF8}
			}
			pushOpaque(rune(input[i]))
			i++
			continue
		}

		folded := foldBijoyRune(r)
		nextRune, nextFolded := peekFoldedRune(input, i+size)
		flags := lookupBijoyFlags(folded)

		// Fast path for unambiguous base characters (vowels, consonants, digits, plain ligatures).
		if flags == 0 || flags == flagLetterStart || flags == (flagLetterStart|flagConsStart) {
			if mapped, ok := lookupBijoyBase(folded); ok {
				pushLiveString(mapped)
				i += size
				continue
			}
		}

		// Standalone symbols between whitespace / punctuation boundaries.
		if flags&flagStandalone != 0 {
			prevSpace := i == 0 || isWhitespaceByte(input[i-1])
			afterIdx := i + size
			nextBoundary := afterIdx >= n || isWhitespaceByte(input[afterIdx]) || isTrailingASCIIPunct(nextRune)
			if prevSpace && nextBoundary {
				pushOpaque(folded)
				i += size
				continue
			}
		}

		// Contextual rules.
		if flags&flagContextual != 0 {
			rule := bijoyContextualRules[folded]
			switch rule.kind {
			case ctxReph:
				if lastIsCons() || isBanglaPostKar(lastLive) {
					atoms = append(atoms, b2uAtom{r: runeRefMarker})
				} else {
					pushOpaque(folded)
				}
				i += size
				continue

			case ctxIiOrTma:
				if cfg.variant == SutonnyMJ {
					if lastIsBangla() {
						pushLiveString("ত্ম")
					} else {
						pushOpaque(folded)
					}
				} else if lastLive == runeHasanta {
					pushLive('ত')
				} else if lastIsBangla() {
					pushLiveString("ত্ম")
				} else {
					pushOpaque(folded)
				}
				i += size
				continue

			case ctxHasantaTa:
				if lastLive == runeHasanta {
					pushLive('ত')
				} else {
					pushOpaque(folded)
				}
				i += size
				continue

			case ctxUOrMna:
				if cfg.variant == SutonnyMJ {
					if lastIsBangla() {
						pushLiveString("ম্ন")
					} else {
						pushOpaque(folded)
					}
				} else if lastLive == runeRa {
					pushLive(runeUKar)
				} else if lastIsBangla() {
					pushLiveString("ম্ন")
				} else {
					pushOpaque(folded)
				}
				i += size
				continue

			case ctxLaOrSna:
				if cfg.variant == SutonnyMJ {
					pushLiveString("স্ন")
				} else if lastIsConsOrHas() {
					pushLiveString("্ল")
				} else {
					pushLiveString("স্ন")
				}
				i += size
				continue

			case ctxNdaOrDash:
				if cfg.variant != SutonnyMJ && lastIsBangla() {
					pushLiveString("ণ্ড")
				} else {
					pushOpaque('–')
				}
				i += size
				continue

			case ctxUKarAfterCons:
				if lastIsCons() {
					pushLive(runeUKar)
				} else {
					pushOpaque(folded)
				}
				i += size
				continue

			case ctxUuKarAfterCons:
				if lastIsCons() {
					pushLive(runeUuKar)
				} else {
					pushOpaque(folded)
				}
				i += size
				continue

			case ctxRiKarAfterCons:
				if lastIsCons() {
					pushLive(runeRiKar)
				} else {
					pushOpaque(folded)
				}
				i += size
				continue

			case ctxTuAfterHasanta:
				if lastLive == runeHasanta {
					pushLiveString("তু")
				} else {
					pushOpaque(folded)
				}
				i += size
				continue

			case ctxThaAfterHasanta:
				if lastLive == runeHasanta {
					pushLive('থ')
				} else {
					pushOpaque(folded)
				}
				i += size
				continue

			case ctxTaAfterHasanta:
				if lastLive == runeHasanta {
					pushLive('ত')
				} else {
					pushOpaque(folded)
				}
				i += size
				continue

			case ctxCaBeforeCa:
				if nextFolded == 'P' || nextFolded == 'Q' || nextFolded == 'T' || nextFolded == '¡' {
					pushLiveString("চ্")
				} else {
					pushOpaque(folded)
				}
				i += size
				continue

			case ctxNgaBeforeCons:
				if nextFolded != 0 && (lookupBijoyFlags(nextFolded)&flagConsStart != 0) {
					pushLiveString("ঙ্")
				} else {
					pushOpaque(folded)
				}
				i += size
				continue

			case ctxHasanta:
				if lastIsCons() {
					pushLive(runeHasanta)
					checkNext := nextFolded
					if isBijoyPreKarRune(checkNext) {
						_, nextAfterKar := peekAfterRune(input, i+size)
						checkNext = nextAfterKar
					}
					if checkNext != 0 && (lookupBijoyFlags(checkNext)&flagConsStart != 0) {
						pushLive(runeZWNJ)
					}
				} else {
					pushOpaque(folded)
				}
				i += size
				continue

			case ctxDivideOrSta:
				if isBetweenASCIIDigits(input, i, i+size) {
					pushOpaque(folded)
				} else {
					pushLiveString("স্ট")
				}
				i += size
				continue

			case ctxPilcrowOrKsha:
				prevSpace := i == 0 || isWhitespaceByte(input[i-1])
				afterIdx := i + size
				nextSpace := afterIdx >= n || isWhitespaceByte(input[afterIdx])
				if prevSpace && nextSpace {
					pushOpaque(folded)
				} else {
					pushLiveString("ক্ষ")
				}
				i += size
				continue

			case ctxMinusOrLa:
				if lastIsConsOrHas() {
					pushLiveString("্ল")
				} else {
					pushOpaque(folded)
				}
				i += size
				continue
			}
		}

		// Digit-adjacent symbols (e.g. 30°, 1½, 3 × 4, m²).
		if flags&flagDigitSym != 0 {
			prevIdx := i - 1
			if folded == '×' {
				for prevIdx >= 0 && input[prevIdx] == ' ' {
					prevIdx--
				}
			}
			if prevIdx >= 0 && isASCIIDigit(input[prevIdx]) {
				pushOpaque(folded)
				i += size
				continue
			}
			if folded == '×' && !lastIsBangla() {
				pushOpaque(folded)
				i += size
				continue
			}
		}

		// Second-half glyphs require a preceding consonant/hasanta (or vowel/below-kar for ¨).
		if flags&flagSecondHalf != 0 {
			ok := lastIsConsOrHas() || lastLive == runeZWJ
			if !ok && folded == '¨' {
				ok = isBanglaVowelLetter(lastLive) || lastLive == runeUKar || lastLive == runeUuKar || lastLive == runeRiKar
			}
			if !ok {
				if cfg.strictMode && folded != '\u2212' && folded != '\u00AD' {
					return nil, &ConversionError{
						Op:       "BijoyToUnicode",
						Position: i,
						Sequence: string(r),
						Err:      ErrUnrecognizedSequence,
					}
				}
				pushOpaque(folded)
				i += size
				continue
			}
		} else if flags&flagFirstHalf != 0 {
			nf := lookupBijoyFlags(nextFolded)
			if nf&flagLetterStart == 0 {
				if cfg.strictMode && folded != '”' && folded != '•' {
					return nil, &ConversionError{
						Op:       "BijoyToUnicode",
						Position: i,
						Sequence: string(r),
						Err:      ErrUnrecognizedSequence,
					}
				}
				pushOpaque(folded)
				i += size
				continue
			}
		}

		if mapped, ok := lookupBijoyBase(folded); ok {
			pushLiveString(mapped)
			i += size
			continue
		}

		// Unmapped rune: preserve in permissive mode; fail in strict mode for unmapped/control tokens.
		if cfg.strictMode && !isWhitespaceRune(r) && !isBanglaBlockRune(r) && r != runeZWJ && r != runeZWNJ && !isASCIIPrintable(r) {
			return nil, &ConversionError{
				Op:       "BijoyToUnicode",
				Position: i,
				Sequence: string(r),
				Err:      ErrUnrecognizedSequence,
			}
		}
		pushOpaque(r)
		i += size
	}

	return atoms, nil
}

func reorderBijoyAtoms(atoms []b2uAtom, cfg config) (string, error) {
	n := len(atoms)
	out := make([]rune, 0, n+(n>>1)+8)
	lastClusterStart := -1

	live := func(j int) bool {
		return j < n && !atoms[j].opaque
	}
	isConsAt := func(j int) bool {
		return live(j) && isBanglaConsonant(atoms[j].r)
	}
	insertRefAt := func(pos int) {
		if pos < 0 || pos > len(out) {
			out = append(out, runeRa, runeHasanta)
			return
		}
		out = append(out, 0, 0)
		copy(out[pos+2:], out[pos:])
		out[pos] = runeRa
		out[pos+1] = runeHasanta
	}

	emitCluster := func(j int) int {
		out = append(out, atoms[j].r)
		j++
		for {
			if !live(j) {
				break
			}
			a := atoms[j].r
			if a == runeNukta {
				out = append(out, a)
				j++
				continue
			}
			if a == runeHasanta {
				if isConsAt(j + 1) {
					out = append(out, a, atoms[j+1].r)
					j += 2
					continue
				}
				if live(j+1) && atoms[j+1].r == runeZWNJ && isConsAt(j+2) {
					out = append(out, a, runeZWNJ, atoms[j+2].r)
					j += 3
					continue
				}
				break
			}
			if a == runeZWJ && live(j+1) && atoms[j+1].r == runeHasanta && isConsAt(j+2) {
				out = append(out, a, runeHasanta, atoms[j+2].r)
				j += 3
				continue
			}
			break
		}
		return j
	}

	for i := 0; i < n; {
		a := atoms[i]
		if a.opaque {
			out = append(out, a.r)
			lastClusterStart = -1
			i++
			continue
		}

		if a.r == runeRefMarker {
			if lastClusterStart >= 0 {
				insertRefAt(lastClusterStart)
				lastClusterStart = -1
			} else {
				out = append(out, runeRa, runeHasanta)
			}
			i++
			continue
		}

		if isBanglaPreKar(a.r) {
			j := i + 1
			chandra := false
			for live(j) && atoms[j].r == runeChandra {
				chandra = true
				j++
			}
			if !isConsAt(j) {
				if cfg.strictMode {
					return "", &ConversionError{
						Op:       "BijoyToUnicode",
						Position: -1,
						Sequence: string(a.r),
						Err:      ErrUnrecognizedSequence,
					}
				}
				out = append(out, a.r)
				if chandra {
					out = append(out, runeChandra)
				}
				lastClusterStart = -1
				i = j
				continue
			}

			start := len(out)
			j = emitCluster(j)

			hasRef := false
			for live(j) && (atoms[j].r == runeRefMarker || atoms[j].r == runeChandra) {
				if atoms[j].r == runeRefMarker {
					hasRef = true
				} else {
					chandra = true
				}
				j++
			}

			// Handle trailing phalaa after reph inside pre-kar scope (e.g. দৈর্ঘ্য).
			if hasRef {
				for live(j) && atoms[j].r == runeHasanta && isConsAt(j+1) {
					out = append(out, runeHasanta, atoms[j+1].r)
					j += 2
				}
			}

			kar := a.r
			if a.r == runeEKar && live(j) && atoms[j].r == runeAaKar {
				kar = runeOKar
				j++
			} else if a.r == runeEKar && live(j) && atoms[j].r == runeAuLength {
				kar = runeOuKar
				j++
			}
			out = append(out, kar)

			if live(j) && atoms[j].r == runeChandra {
				chandra = true
				j++
			}
			if chandra {
				out = append(out, runeChandra)
			}
			if hasRef {
				insertRefAt(start)
				lastClusterStart = -1
			} else {
				lastClusterStart = start
			}
			i = j
			continue
		}

		if isBanglaConsonant(a.r) {
			start := len(out)
			i = emitCluster(i)
			lastClusterStart = start
			continue
		}

		if a.r == runeChandra && live(i+1) && isBanglaPostKar(atoms[i+1].r) {
			out = append(out, atoms[i+1].r, runeChandra)
			i += 2
			continue
		}

		// Bijoy stores below-base kars (ু ূ ৃ) before trailing ya-phalaa (e.g. বিদ্যুৎ = we`y¨r).
		if (a.r == runeUKar || a.r == runeUuKar || a.r == runeRiKar) &&
			lastClusterStart >= 0 && live(i+1) && atoms[i+1].r == runeHasanta && isConsAt(i+2) {
			j := i + 1
			for live(j) && atoms[j].r == runeHasanta && isConsAt(j+1) {
				out = append(out, runeHasanta, atoms[j+1].r)
				j += 2
			}
			out = append(out, a.r)
			i = j
			continue
		}

		out = append(out, a.r)
		if !(isBanglaPostKar(a.r) || a.r == runeAnusvara || a.r == runeVisarga || a.r == runeChandra || a.r == runeHasanta || a.r == runeZWNJ) {
			lastClusterStart = -1
		}
		i++
	}

	var sb strings.Builder
	sb.Grow(len(out) * 3)
	for _, r := range out {
		sb.WriteRune(r)
	}
	return sb.String(), nil
}

func peekFoldedRune(s string, idx int) (raw rune, folded rune) {
	if idx >= len(s) {
		return 0, 0
	}
	r, size := utf8.DecodeRuneInString(s[idx:])
	if r == utf8.RuneError && size == 1 {
		return 0, 0
	}
	return r, foldBijoyRune(r)
}

func peekAfterRune(s string, idx int) (raw rune, folded rune) {
	if idx >= len(s) {
		return 0, 0
	}
	_, size := utf8.DecodeRuneInString(s[idx:])
	return peekFoldedRune(s, idx+size)
}

func isBijoyPreKarRune(r rune) bool {
	return r == 'w' || r == '†' || r == '‡' || r == 'ˆ' || r == '‰'
}

func isBetweenASCIIDigits(s string, start, end int) bool {
	a := start - 1
	for a >= 0 && s[a] == ' ' {
		a--
	}
	b := end
	for b < len(s) && s[b] == ' ' {
		b++
	}
	return a >= 0 && b < len(s) && isASCIIDigit(s[a]) && isASCIIDigit(s[b])
}

func isASCIIDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

func isWhitespaceByte(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\v' || b == '\f'
}

func isWhitespaceRune(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\v' || r == '\f' || r == '\u00A0'
}

func isTrailingASCIIPunct(r rune) bool {
	switch r {
	case ',', '.', ';', ':', '!', '?', ')', ']', '}':
		return true
	default:
		return false
	}
}

func isASCIIPrintable(r rune) bool {
	return r >= 0x20 && r <= 0x7E
}

func isBanglaBlockRune(r rune) bool {
	return (r >= 0x0980 && r <= 0x09FF) || r == runeDanda || r == runeDoubleDand
}

func isBanglaPreKar(r rune) bool {
	return r == runeIKar || r == runeEKar || r == runeOiKar
}

func isBanglaPostKar(r rune) bool {
	return r == runeAaKar || (r >= runeIiKar && r <= '\u09C4') || r == runeAuLength || r == runeOKar || r == runeOuKar
}

func isBanglaVowelLetter(r rune) bool {
	return r >= '\u0985' && r <= '\u0994' && r != '\u098D' && r != '\u098E' && r != '\u0991' && r != '\u0992'
}

func isBanglaLetterish(r rune) bool {
	return r >= 0x0980 && r <= 0x09FF && (r < '\u09E6' || r > '\u09EF')
}

// matchProtectedSpan detects URLs and email addresses at token start so they are not corrupted.
// It uses linear scanning with no regexes.
func matchProtectedSpan(s string, start int) int {
	if start > 0 && !isWhitespaceByte(s[start-1]) && !isLeadingDelimiter(s[start-1]) {
		return 0
	}

	rest := s[start:]
	// URL prefixes
	if hasPrefixFoldASCII(rest, "https://") || hasPrefixFoldASCII(rest, "http://") || hasPrefixFoldASCII(rest, "ftp://") || hasPrefixFoldASCII(rest, "www.") {
		end := scanNonSpaceTokenEnd(rest)
		if end > 4 {
			return end
		}
		return 0
	}

	// Email addresses: local@domain.tld
	end := scanNonSpaceTokenEnd(rest)
	if end < 5 || end > 256 {
		return 0
	}
	tok := trimTrailingURLPunct(rest[:end])
	if isEmailToken(tok) {
		return len(tok)
	}
	return 0
}

func isLeadingDelimiter(b byte) bool {
	return b == '(' || b == '[' || b == '{' || b == '<' || b == '"' || b == '\''
}

func scanNonSpaceTokenEnd(s string) int {
	for i := 0; i < len(s); i++ {
		if isWhitespaceByte(s[i]) {
			return i
		}
	}
	return len(s)
}

func trimTrailingURLPunct(tok string) string {
	for len(tok) > 0 {
		last := tok[len(tok)-1]
		switch last {
		case '.', ',', ';', '!', '?', ')', ']', '}', '"', '\'', '|':
			tok = tok[:len(tok)-1]
		default:
			return tok
		}
	}
	return tok
}

func hasPrefixFoldASCII(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	for i := 0; i < len(prefix); i++ {
		a := s[i]
		b := prefix[i]
		if a == b {
			continue
		}
		if a >= 'A' && a <= 'Z' {
			a += 'a' - 'A'
		}
		if a != b {
			return false
		}
	}
	return true
}

func isEmailToken(tok string) bool {
	at := strings.IndexByte(tok, '@')
	if at <= 0 || at >= len(tok)-3 {
		return false
	}
	local := tok[:at]
	domain := tok[at+1:]
	if strings.IndexByte(domain, '@') >= 0 {
		return false
	}
	for i := 0; i < len(local); i++ {
		c := local[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '.' || c == '_' || c == '%' || c == '+' || c == '-') {
			return false
		}
	}
	lastDot := strings.LastIndexByte(domain, '.')
	if lastDot <= 0 || lastDot >= len(domain)-2 {
		return false
	}
	for i := 0; i < len(domain); i++ {
		c := domain[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '.' || c == '-') {
			return false
		}
	}
	tld := domain[lastDot+1:]
	if len(tld) < 2 {
		return false
	}
	for i := 0; i < len(tld); i++ {
		c := tld[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
			return false
		}
	}
	return true
}
