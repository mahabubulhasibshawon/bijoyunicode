package bijoyunicode

import (
	"strings"
	"unicode/utf8"
)

// IsUnicodeBangla reports whether input appears to contain standard Unicode Bengali text.
// It returns false for empty strings, invalid UTF-8, pure ASCII/Bijoy text, and strings
// containing only shared Indic punctuation (such as ।) without Bengali code points.
func IsUnicodeBangla(input string) bool {
	if input == "" || !utf8.ValidString(input) {
		return false
	}

	banglaCount := 0
	for _, r := range input {
		if r >= 0x0980 && r <= 0x09FF {
			banglaCount++
		}
	}
	return banglaCount > 0
}

// IsBijoy reports whether input is heuristically likely to contain legacy Bijoy-encoded text.
//
// Because Bijoy maps Bangla letters onto standard ASCII and Windows-1252 code points,
// short or ambiguous ASCII strings (such as common English words) cannot be classified with
// 100% certainty. This function uses multi-signal scoring over glyph distributions, common
// Bijoy sequences, English stopword filtering, and decoded Bengali plausibility.
func IsBijoy(input string) bool {
	if input == "" || !utf8.ValidString(input) {
		return false
	}

	var (
		unicodeBanglaRunes int
		strongBijoyGlyphs  int
		bijoySpecialASCII  int
		midCapsTokens      int
		bijoySeqHits       int
		plausibleBijoyToks int
		englishHits        int
		alphaTokens        int
		nonSpaceTokens     int
	)

	// Quick pass for Unicode Bengali runes vs strong Bijoy non-ASCII markers.
	for _, r := range input {
		if r >= 0x0980 && r <= 0x09FF {
			unicodeBanglaRunes++
		}
	}

	// Tokenize on whitespace to evaluate word-level signals without regexes.
	i := 0
	n := len(input)
	for i < n {
		for i < n && isWhitespaceByte(input[i]) {
			i++
		}
		if i >= n {
			break
		}
		j := i
		for j < n && !isWhitespaceByte(input[j]) {
			j++
		}
		tok := input[i:j]
		i = j
		nonSpaceTokens++

		// Skip unmistakable URLs and email addresses.
		if hasPrefixFoldASCII(tok, "https://") || hasPrefixFoldASCII(tok, "http://") || hasPrefixFoldASCII(tok, "ftp://") || hasPrefixFoldASCII(tok, "www.") {
			continue
		}
		trimmed := trimTrailingURLPunct(tok)
		if isEmailToken(trimmed) {
			continue
		}

		// Strip leading/trailing standard punctuation to inspect core token.
		core := trimDetectorEdgePunct(tok)
		if core == "" {
			// Standalone punctuation/symbol token (e.g. "©", "×", "÷", "•", "–", "—").
			continue
		}

		// Ignore pure ASCII numbers, percentages, or numeric expressions (e.g. "30°", "1½", "10:30").
		if isNumericOrUnitToken(core) {
			continue
		}

		// Count strong Bijoy non-ASCII glyphs inside word tokens (not standalone symbols).
		tokStrong := 0
		tokSpecialASCII := 0
		hasUnicodeBangla := false
		for idx, r := range core {
			if r >= 0x0980 && r <= 0x09FF {
				hasUnicodeBangla = true
				continue
			}
			folded := foldBijoyRune(r)
			if isStrongBijoyNonASCII(folded) {
				// Avoid counting superscripts/fractions immediately after digits (e.g. "m²", "1½").
				if isDigitSymbol(folded) && idx > 0 && isASCIIDigit(core[idx-1]) {
					continue
				}
				tokStrong++
			} else if isBijoyWordSpecialASCII(folded) {
				tokSpecialASCII++
			}
		}

		if hasUnicodeBangla && tokStrong == 0 && tokSpecialASCII == 0 {
			continue
		}

		strongBijoyGlyphs += tokStrong
		bijoySpecialASCII += tokSpecialASCII

		// Trailing '|' (danda) or '&' (hasanta) attached to an ASCII word is a strong Bijoy signal.
		if strings.HasSuffix(tok, "|") && len(tok) > 1 && isASCIILetter(tok[len(tok)-2]) {
			bijoySpecialASCII++
		}
		if strings.HasSuffix(core, "&") && len(core) > 1 {
			bijoySpecialASCII++
		}

		if tokStrong > 0 || tokSpecialASCII > 0 {
			continue
		}

		// Pure ASCII alphabetic / apostrophe token analysis.
		if !isASCIIWordToken(core) {
			continue
		}
		alphaTokens++

		if hasBijoyMidWordCaps(core) {
			midCapsTokens++
		}
		if hasBijoySignatureSequence(core) {
			bijoySeqHits++
		}

		lower := strings.ToLower(core)
		if isCommonEnglishWord(lower) {
			englishHits++
			continue
		}

		if isPlausibleASCIIBijoyWord(core) {
			plausibleBijoyToks++
		}
	}

	if nonSpaceTokens == 0 {
		return false
	}

	// Strong Bijoy non-ASCII glyphs (e.g. †, ‡, ˆ, ‰, Š, ¨, ª, Ö, ÿ, ¶, ¤, ¯, š, © after letters)
	// are decisive unless completely outweighed by pure noise.
	if strongBijoyGlyphs > 0 {
		return true
	}

	// Bijoy special ASCII characters (` _ ^ ~) inside words (e.g. "`j", "_vKv", "¯^‡`k").
	if bijoySpecialASCII > 0 && unicodeBanglaRunes == 0 {
		return true
	}
	if bijoySpecialASCII >= 2 {
		return true
	}

	// If pure Unicode Bengali with no Bijoy glyph/special signals, it's not Bijoy.
	if unicodeBanglaRunes > 0 && midCapsTokens == 0 && bijoySeqHits == 0 {
		return false
	}

	// Pure ASCII heuristic: weigh Bijoy structural signals against English word hits.
	if alphaTokens == 0 {
		return false
	}

	// Clear English text: common English words dominate and no mid-word Bijoy caps exist.
	if englishHits > 0 && midCapsTokens == 0 && bijoySeqHits == 0 {
		return false
	}

	score := midCapsTokens*3 + bijoySeqHits*2 + plausibleBijoyToks - englishHits*2
	if alphaTokens == 1 {
		// Require strong evidence for a single isolated ASCII word to avoid false positives on English.
		return midCapsTokens > 0 || (bijoySeqHits > 0 && plausibleBijoyToks > 0 && englishHits == 0)
	}
	return score >= 2
}

func trimDetectorEdgePunct(tok string) string {
	start := 0
	end := len(tok)
	for start < end {
		r, size := utf8.DecodeRuneInString(tok[start:])
		if isDetectorEdgePunct(r) {
			start += size
			continue
		}
		break
	}
	for end > start {
		r, size := utf8.DecodeLastRuneInString(tok[start:end])
		if isDetectorEdgePunct(r) {
			end -= size
			continue
		}
		break
	}
	return tok[start:end]
}

func isDetectorEdgePunct(r rune) bool {
	switch r {
	case '(', '[', '{', '<', '"', '\'', ')', ']', '}', '>', '.', ',', ';', ':', '!', '?', '|', '\\',
		'Ò', 'Ó', 'Ô', 'Õ', '“', '”', '‘', '’', '—', '–', '«', '»', '/':
		return true
	default:
		return false
	}
}

func isNumericOrUnitToken(core string) bool {
	hasDigit := false
	for _, r := range core {
		if r >= '0' && r <= '9' {
			hasDigit = true
			continue
		}
		switch r {
		case '.', ',', ':', '/', '-', '%', '°', '½', '¼', '¾', '¹', '²', '³', '$', '৳':
			continue
		default:
			return false
		}
	}
	return hasDigit
}

func isDigitSymbol(r rune) bool {
	return lookupBijoyFlags(r)&flagDigitSym != 0
}

func isStrongBijoyNonASCII(r rune) bool {
	if r <= 0x7E {
		return false
	}
	// Exclude standard typographic symbols common in English/Unicode prose.
	switch r {
	case '“', '”', '‘', '’', '—', '–', '•', '°', '½', '¼', '¾', '¹', '²', '³', '×', '÷', '€', '©':
		return false
	}
	if _, ok := bijoyBaseMap[r]; ok {
		return true
	}
	if _, ok := bijoyContextualRules[r]; ok {
		return true
	}
	return false
}

func isBijoyWordSpecialASCII(r rune) bool {
	switch r {
	case '`', '_', '^', '~', '\\':
		return true
	default:
		return false
	}
}

func isASCIILetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isASCIIWordToken(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !isASCIILetter(s[i]) {
			return false
		}
	}
	return true
}

// hasBijoyMidWordCaps detects mid-word or trailing uppercase letters characteristic of Bijoy
// (e.g. "Avgvi", "evsjv", "KviY", "MvB", "miKvi", "evwo"), ignoring ALL-CAPS acronyms.
func hasBijoyMidWordCaps(s string) bool {
	if len(s) < 2 {
		return false
	}
	hasUpper := false
	hasLower := false
	midOrTrailUpper := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			hasUpper = true
			if i > 0 {
				midOrTrailUpper = true
			}
		} else if c >= 'a' && c <= 'z' {
			hasLower = true
		}
	}
	return hasUpper && hasLower && midOrTrailUpper
}

// hasBijoySignatureSequence detects characteristic Bijoy ASCII digraphs/patterns
// such as "Av" (আ), "ev" (বা), "vi" (ার), "vq" (ায়), "gv" (মা), "bv" (না), "Kv" (কা).
func hasBijoySignatureSequence(s string) bool {
	if strings.Contains(s, "Av") {
		return true
	}
	if len(s) >= 3 && (strings.HasSuffix(s, "vi") || strings.HasSuffix(s, "vq") || strings.HasSuffix(s, "vw") || strings.HasSuffix(s, "gv") || strings.HasSuffix(s, "bv") || strings.HasSuffix(s, "Kv") || strings.HasSuffix(s, "jv")) {
		return true
	}
	if strings.HasPrefix(s, "ev") || strings.HasPrefix(s, "fv") || strings.HasPrefix(s, "cv") || strings.HasPrefix(s, "mv") || strings.HasPrefix(s, "nv") {
		return true
	}
	return false
}

// isPlausibleASCIIBijoyWord decodes a pure-ASCII token as Bijoy and checks basic Bengali
// phonotactic sanity (rejecting English-like artifacts such as mid-word ৎ, misplaced ঁ/ং/ঃ, or 4+ raw consonants).
func isPlausibleASCIIBijoyWord(tok string) bool {
	decoded := BijoyToUnicode(tok)
	if decoded == "" {
		return false
	}
	rs := []rune(decoded)
	rawConsRun := 0
	for i, r := range rs {
		if r == runeKhandaTa && i < len(rs)-1 {
			nx := rs[i+1]
			if nx != 'ক' && nx != 'ত' && nx != 'প' && nx != 'ম' && nx != 'স' && nx != 'ল' && nx != 'খ' {
				return false
			}
		}
		if (r == runeAnusvara || r == runeVisarga) && i == 0 {
			return false
		}
		if r == runeChandra {
			if i == 0 {
				return false
			}
			if i+1 < len(rs) && (rs[i+1] == runeVisarga || rs[i+1] == runeAnusvara || rs[i+1] == runeKhandaTa) {
				return false
			}
		}
		if isBanglaConsonant(r) {
			rawConsRun++
			if rawConsRun >= 4 {
				return false
			}
		} else {
			rawConsRun = 0
		}
	}
	return true
}

func isCommonEnglishWord(lower string) bool {
	_, ok := commonEnglishWords[lower]
	return ok
}

var commonEnglishWords = map[string]struct{}{
	"a": {}, "an": {}, "the": {}, "and": {}, "or": {}, "but": {}, "if": {}, "in": {}, "on": {}, "at": {},
	"to": {}, "of": {}, "for": {}, "by": {}, "with": {}, "from": {}, "into": {}, "over": {}, "under": {}, "about": {},
	"is": {}, "am": {}, "are": {}, "was": {}, "were": {}, "be": {}, "been": {}, "being": {},
	"have": {}, "has": {}, "had": {}, "do": {}, "does": {}, "did": {}, "will": {}, "would": {}, "should": {}, "could": {},
	"can": {}, "may": {}, "might": {}, "must": {}, "shall": {},
	"i": {}, "you": {}, "he": {}, "she": {}, "it": {}, "we": {}, "they": {}, "me": {}, "him": {}, "her": {}, "us": {}, "them": {},
	"my": {}, "your": {}, "his": {}, "its": {}, "our": {}, "their": {},
	"this": {}, "that": {}, "these": {}, "those": {}, "here": {}, "there": {}, "when": {}, "where": {}, "why": {}, "how": {}, "who": {}, "what": {}, "which": {},
	"not": {}, "no": {}, "yes": {}, "all": {}, "some": {}, "any": {}, "one": {}, "two": {}, "three": {},
	"hello": {}, "world": {}, "test": {}, "text": {}, "file": {}, "data": {}, "user": {}, "name": {}, "email": {}, "code": {},
	"quick": {}, "brown": {}, "fox": {}, "jumps": {}, "lazy": {}, "dog": {}, "good": {}, "bad": {}, "new": {}, "old": {},
	"go": {}, "get": {}, "set": {}, "run": {}, "make": {}, "use": {}, "see": {}, "work": {}, "time": {}, "day": {},
	"true": {}, "false": {}, "null": {}, "nil": {}, "error": {}, "func": {}, "type": {}, "var": {}, "return": {}, "package": {}, "import": {},
	"english": {}, "bangla": {}, "unicode": {}, "bijoy": {}, "convert": {}, "converter": {}, "server": {}, "client": {},
	"please": {}, "thank": {}, "thanks": {}, "fine": {}, "document": {}, "report": {}, "download": {}, "open": {}, "close": {},
	"word": {}, "pdf": {}, "json": {}, "xml": {}, "html": {}, "http": {}, "https": {},
}
