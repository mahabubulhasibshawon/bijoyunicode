package bijoyunicode

import "unicode/utf8"

const (
	runeHasanta    = '\u09CD' // ্
	runeNukta      = '\u09BC' // ়
	runeZWJ        = '\u200D'
	runeZWNJ       = '\u200C'
	runeRa         = '\u09B0' // র
	runeYa         = '\u09AF' // য
	runeDda        = '\u09A1' // ড
	runeDdha       = '\u09A2' // ঢ
	runeRra        = '\u09DC' // ড়
	runeRrha       = '\u09DD' // ঢ়
	runeYya        = '\u09DF' // য়
	runeKhandaTa   = '\u09CE' // ৎ
	runeChandra    = '\u0981' // ঁ
	runeAnusvara   = '\u0982' // ং
	runeVisarga    = '\u0983' // ঃ
	runeAaKar      = '\u09BE' // া
	runeIKar       = '\u09BF' // ি
	runeIiKar      = '\u09C0' // ী
	runeUKar       = '\u09C1' // ু
	runeUuKar      = '\u09C2' // ূ
	runeRiKar      = '\u09C3' // ৃ
	runeEKar       = '\u09C7' // ে
	runeOiKar      = '\u09C8' // ৈ
	runeOKar       = '\u09CB' // ো
	runeOuKar      = '\u09CC' // ৌ
	runeAuLength   = '\u09D7' // ৗ
	runeDanda      = '\u0964' // ।
	runeDoubleDand = '\u0965' // ॥
)

// glyphFlags classify Bijoy runes for fast O(1) contextual checks.
type glyphFlags uint8

const (
	flagConsStart   glyphFlags = 1 << iota // Decodes to a sequence starting with a consonant.
	flagLetterStart                        // Decodes to a sequence starting with a consonant or hasanta.
	flagFirstHalf                          // First-half consonant glyph (requires following letter).
	flagSecondHalf                         // Second-half phalaa/subjoined glyph (requires preceding consonant/hasanta).
	flagDigitSym                           // Mathematical/superscript symbol when preceded by a digit.
	flagStandalone                         // Literal symbol when standing alone between spaces.
	flagContextual                         // Requires neighbor-aware contextual resolution.
)

// contextualKind identifies how a contextual Bijoy glyph is disambiguated.
type contextualKind uint8

const (
	ctxNone            contextualKind = iota
	ctxReph                           // © : র্ after Bangla consonant/post-kar, else "©"
	ctxIiOrTma                        // Í : ্ত after hasanta, ত্ম after Bangla letter, else "Í"
	ctxHasantaTa                      // @ : ্ত after hasanta (PDF artifact), else "@"
	ctxUOrMna                         // æ : ু after র, ম্ন after Bangla letter, else "æ"
	ctxLaOrSna                        // ø : ্ল after consonant/hasanta, else স্ন
	ctxNdaOrDash                      // Ð : ণ্ড after Bangla letter, else "–"
	ctxUKarAfterCons                  // “ – : ু after consonant, else literal
	ctxUuKarAfterCons                 // ‚ ƒ ~ : ূ after consonant, else literal
	ctxRiKarAfterCons                 // „ … : ৃ after consonant, else literal
	ctxTuAfterHasanta                 // ‘ : ্তু after hasanta, else literal
	ctxThaAfterHasanta                // ’ : ্থ after hasanta, else literal
	ctxTaAfterHasanta                 // — : ্ত after hasanta, else literal
	ctxCaBeforeCa                     // ” : চ্ before চ/ছ/ঞ, else literal
	ctxNgaBeforeCons                  // • : ঙ্ before consonant-start glyph, else literal
	ctxHasanta                        // & : ্ (+ ZWNJ before consonant) after consonant, else "&"
	ctxDivideOrSta                    // ÷ : literal ÷ between digits, else স্ট
	ctxPilcrowOrKsha                  // ¶ : literal ¶ when standalone, else ক্ষ
	ctxMinusOrLa                      // − : ্ল after consonant/hasanta, else literal
)

type contextualRule struct {
	kind    contextualKind
	bangla  string
	literal string
}

type variantValue struct {
	modern  string
	classic string
}

func (v variantValue) forVariant(variant BijoyVariant) string {
	if variant == SutonnyMJ {
		return v.classic
	}
	return v.modern
}

// trieNode is a node in an immutable rune prefix trie for longest-match-first lookups.
type trieNode[T any] struct {
	children map[rune]*trieNode[T]
	value    T
	hasValue bool
}

// runeTrie provides allocation-free longest-match-first lookup over UTF-8 strings.
type runeTrie[T any] struct {
	root *trieNode[T]
}

func newRuneTrie[T any]() *runeTrie[T] {
	return &runeTrie[T]{root: &trieNode[T]{}}
}

func (t *runeTrie[T]) insert(key string, val T) {
	node := t.root
	for _, r := range key {
		if node.children == nil {
			node.children = make(map[rune]*trieNode[T])
		}
		next := node.children[r]
		if next == nil {
			next = &trieNode[T]{}
			node.children[r] = next
		}
		node = next
	}
	node.value = val
	node.hasValue = true
}

// matchLongest finds the longest key in the trie that is a prefix of s.
// It returns the associated value, consumed byte length, and whether a match occurred.
func (t *runeTrie[T]) matchLongest(s string) (val T, byteLen int, ok bool) {
	node := t.root
	pos := 0
	for pos < len(s) {
		r, size := utf8.DecodeRuneInString(s[pos:])
		if r == utf8.RuneError && size == 1 {
			break
		}
		if node.children == nil {
			break
		}
		next := node.children[r]
		if next == nil {
			break
		}
		pos += size
		node = next
		if node.hasValue {
			val = node.value
			byteLen = pos
			ok = true
		}
	}
	return val, byteLen, ok
}

// matchLongestJoined finds the longest conjunct key joined by sep among cons[0..min(maxK, len(cons))].
// It allocates nothing and returns the matched value, consonant count consumed, and whether a match occurred.
func (t *runeTrie[T]) matchLongestJoined(cons []rune, sep rune, maxK int) (val T, matchedCons int, ok bool) {
	node := t.root
	limit := len(cons)
	if limit > maxK {
		limit = maxK
	}
	for k := 0; k < limit; k++ {
		if k > 0 {
			if node.children == nil {
				break
			}
			node = node.children[sep]
			if node == nil {
				break
			}
		}
		if node.children == nil {
			break
		}
		node = node.children[cons[k]]
		if node == nil {
			break
		}
		if node.hasValue {
			val = node.value
			matchedCons = k + 1
			ok = true
		}
	}
	return val, matchedCons, ok
}

// cp1252C1Table maps C1 control characters U+0080..U+009F (index = code - 0x80)
// to their Windows-1252 equivalents for PDF / Latin-1 artifact folding.
var cp1252C1Table = [32]rune{
	'€', 0, '‚', 'ƒ', '„', '…', '†', '‡', 'ˆ', '‰', 'Š', '‹', 'Œ', 0, 'Ž', 0,
	0, '‘', '’', '“', '”', '•', '–', '—', '˜', '™', 'š', '›', 'œ', 0, 'ž', 'Ÿ',
}

// bijoyAliases maps common PDF extraction lookalikes to canonical Bijoy runes.
var bijoyAliases = map[rune]rune{
	'\u03BC': 'µ', // Greek mu -> micro / ক্র
}

// foldBijoyRune normalizes PDF/C1/PUA aliases to canonical cp1252 Bijoy runes.
func foldBijoyRune(r rune) rune {
	if r >= 0x0080 && r <= 0x009F {
		if m := cp1252C1Table[r-0x0080]; m != 0 {
			return m
		}
		return r
	}
	if r >= 0xF020 && r <= 0xF0FF {
		b := r - 0xF000
		if b >= 0x0080 && b <= 0x009F {
			if m := cp1252C1Table[b-0x0080]; m != 0 {
				return m
			}
		}
		return b
	}
	if m, ok := bijoyAliases[r]; ok {
		return m
	}
	return r
}

// bijoySequences defines multi-rune Bijoy sequences resolved longest-match-first.
var bijoySequences = map[string]string{
	"Av": "আ",
	"i¨": "র\u200D্য",
}

// bijoyBaseMap defines verified single-rune Bijoy -> Unicode mappings (in visual order).
var bijoyBaseMap = map[rune]string{
	// Independent vowels (অ + া -> আ is handled via bijoySequences)
	'A': "অ",
	'B': "ই",
	'C': "ঈ",
	'D': "উ",
	'E': "ঊ",
	'F': "ঋ",
	'G': "এ",
	'H': "ঐ",
	'I': "ও",
	'J': "ঔ",

	// Consonants
	'K': "ক", 'L': "খ", 'M': "গ", 'N': "ঘ", 'O': "ঙ",
	'P': "চ", 'Q': "ছ", 'R': "জ", 'S': "ঝ", 'T': "ঞ",
	'U': "ট", 'V': "ঠ", 'W': "ড", 'X': "ঢ", 'Y': "ণ",
	'Z': "ত", '_': "থ", '`': "দ", 'a': "ধ", 'b': "ন",
	'c': "প", 'd': "ফ", 'e': "ব", 'f': "ভ", 'g': "ম",
	'h': "য", 'i': "র", 'j': "ল", 'k': "শ", 'l': "ষ",
	'm': "স", 'n': "হ",
	'o': "\u09DC", // ড়
	'p': "\u09DD", // ঢ়
	'q': "\u09DF", // য়

	// Signs
	'r': "ৎ",
	's': "ং",
	't': "ঃ",
	'u': "ঁ",

	// Vowel signs (kars)
	'v': "া",
	'w': "ি",
	'x': "ী",
	'y': "ু",
	'z': "ু",
	'†': "ে",
	'‡': "ে",
	'ˆ': "ৈ",
	'‰': "ৈ",
	'Š': "ৗ",

	// Kar ligatures
	'¸': "গু",
	'ï': "শু",
	'û': "হু",
	'ü': "হৃ",

	// Bengali numerals
	'0': "০", '1': "১", '2': "২", '3': "৩", '4': "৪",
	'5': "৫", '6': "৬", '7': "৭", '8': "৮", '9': "৯",

	// Punctuation and currency
	'|':  "।",
	'\\': "॥",
	'$':  "৳",
	'Ò':  "“",
	'Ó':  "”",
	'Ô':  "‘",
	'Õ':  "’",
	'Ñ':  "—",

	// Phalaas
	'¨': "্য",
	'ª': "্র",
	'Ö': "্র",
	'«': "্র",

	// First-half forms
	'¤': "ম্",
	'®': "ষ্",
	'¯': "স্",
	'š': "ন্",
	'›': "ন্",
	'˜': "দ্",
	'™': "দ্",

	// Second-half forms
	'^':      "্ব",
	'Ÿ':      "্ব",
	'¡':      "্ব",
	'¦':      "্ব",
	'¢':      "্ভ",
	'£':      "্ভ্র",
	'¥':      "্ম",
	'§':      "্ম",
	'¬':      "্ল",
	'\u00AD': "্ল",
	'œ':      "্ন",
	'è':      "্ণ",
	'ú':      "্প",
	'‹':      "্ক",
	'Œ':      "্ক্র",
	'¿':      "্ত্র",

	// Atomic conjunct ligatures
	'°': "ক্ক",
	'±': "ক্ট",
	'²': "ক্ষ্ম",
	'³': "ক্ত",
	'´': "ক্ম",
	'µ': "ক্র",
	'¶': "ক্ষ",
	'ÿ': "ক্ষ",
	'·': "ক্স",
	'¹': "গ্গ",
	'º': "গ্দ",
	'»': "গ্ধ",
	'¼': "ঙ্ক",
	'½': "ঙ্গ",
	'¾': "জ্জ",
	'À': "জ্ঝ",
	'Á': "জ্ঞ",
	'Â': "ঞ্চ",
	'Ã': "ঞ্ছ",
	'Ä': "ঞ্জ",
	'Å': "ঞ্ঝ",
	'Æ': "ট্ট",
	'Ç': "ড্ড",
	'È': "ণ্ট",
	'É': "ণ্ঠ",
	'Ê': "ণ্ড",
	'Ë': "ত্ত",
	'Ì': "ত্থ",
	'Î': "ত্র",
	'Ï': "দ্দ",
	'×': "দ্ধ",
	'Ø': "দ্ব",
	'Ù': "দ্ম",
	'Ú': "ন্ঠ",
	'Û': "ন্ড",
	'Ü': "ন্ধ",
	'Ý': "ন্স",
	'Þ': "প্ট",
	'ß': "প্ত",
	'à': "প্প",
	'á': "প্স",
	'â': "ব্জ",
	'ã': "ব্দ",
	'ä': "ব্ধ",
	'å': "ভ্র",
	'ç': "ম্ফ",
	'é': "ল্ক",
	'ê': "ল্গ",
	'ë': "ল্ট",
	'ì': "ল্ড",
	'í': "ল্প",
	'î': "ল্ফ",
	'ð': "শ্চ",
	'ñ': "শ্ছ",
	'ò': "ষ্ণ",
	'ó': "ষ্ট",
	'ô': "ষ্ঠ",
	'õ': "ষ্ফ",
	'ö': "স্খ",
	'÷': "স্ট",
	'ù': "স্ফ",
	'ý': "হ্ন",
	'þ': "হ্ম",
}

// bijoyContextualRules defines neighbor-dependent Bijoy glyph rules.
var bijoyContextualRules = map[rune]contextualRule{
	'©':      {kind: ctxReph, bangla: "র্", literal: "©"},
	'Í':      {kind: ctxIiOrTma, bangla: "্ত", literal: "ত্ম"},
	'@':      {kind: ctxHasantaTa, bangla: "্ত", literal: "@"},
	'æ':      {kind: ctxUOrMna, bangla: "ু", literal: "ম্ন"},
	'ø':      {kind: ctxLaOrSna, bangla: "্ল", literal: "স্ন"},
	'Ð':      {kind: ctxNdaOrDash, bangla: "ণ্ড", literal: "–"},
	'“':      {kind: ctxUKarAfterCons, bangla: "ু", literal: "“"},
	'–':      {kind: ctxUKarAfterCons, bangla: "ু", literal: "–"},
	'‚':      {kind: ctxUuKarAfterCons, bangla: "ূ", literal: "‚"},
	'ƒ':      {kind: ctxUuKarAfterCons, bangla: "ূ", literal: "ƒ"},
	'~':      {kind: ctxUuKarAfterCons, bangla: "ূ", literal: "~"},
	'„':      {kind: ctxRiKarAfterCons, bangla: "ৃ", literal: "„"},
	'…':      {kind: ctxRiKarAfterCons, bangla: "ৃ", literal: "…"},
	'‘':      {kind: ctxTuAfterHasanta, bangla: "্তু", literal: "‘"},
	'’':      {kind: ctxThaAfterHasanta, bangla: "্থ", literal: "’"},
	'—':      {kind: ctxTaAfterHasanta, bangla: "্ত", literal: "—"},
	'”':      {kind: ctxCaBeforeCa, bangla: "চ্", literal: "”"},
	'•':      {kind: ctxNgaBeforeCons, bangla: "ঙ্", literal: "•"},
	'&':      {kind: ctxHasanta, bangla: "্", literal: "&"},
	'÷':      {kind: ctxDivideOrSta, bangla: "স্ট", literal: "÷"},
	'¶':      {kind: ctxPilcrowOrKsha, bangla: "ক্ষ", literal: "¶"},
	'\u2212': {kind: ctxMinusOrLa, bangla: "্ল", literal: "\u2212"},
}

// Unicode -> Bijoy tables.

var unicodeVowels = map[rune]string{
	'অ': "A",
	'আ': "Av",
	'ই': "B",
	'ঈ': "C",
	'উ': "D",
	'ঊ': "E",
	'ঋ': "F",
	'এ': "G",
	'ঐ': "H",
	'ও': "I",
	'ঔ': "J",
}

var unicodeConsonants = map[rune]rune{
	'ক': 'K', 'খ': 'L', 'গ': 'M', 'ঘ': 'N', 'ঙ': 'O',
	'চ': 'P', 'ছ': 'Q', 'জ': 'R', 'ঝ': 'S', 'ঞ': 'T',
	'ট': 'U', 'ঠ': 'V', 'ড': 'W', 'ঢ': 'X', 'ণ': 'Y',
	'ত': 'Z', 'থ': '_', 'দ': '`', 'ধ': 'a', 'ন': 'b',
	'প': 'c', 'ফ': 'd', 'ব': 'e', 'ভ': 'f', 'ম': 'g',
	'য': 'h', 'র': 'i', 'ল': 'j', 'শ': 'k', 'ষ': 'l',
	'স': 'm', 'হ': 'n',
	runeRra:  'o',
	runeRrha: 'p',
	runeYya:  'q',
}

var unicodeSigns = map[rune]string{
	'ৎ': "r",
	'ং': "s",
	'ঃ': "t",
	'ঁ': "u",
	'০': "0", '১': "1", '২': "2", '৩': "3", '৪': "4",
	'৫': "5", '৬': "6", '৭': "7", '৮': "8", '৯': "9",
	'।':      "|",
	'॥':      "\\",
	'৳':      "$",
	'“':      "Ò",
	'”':      "Ó",
	'‘':      "Ô",
	'’':      "Õ",
	'–':      "Ñ",
	'—':      "Ñ",
	'\u2026': "...",
}

// unicodeConjuncts maps 2-, 3-, and 4-consonant Unicode clusters (joined by ্)
// to Bijoy glyph sequences, parameterized by variant where Bijoy 52 and classic SutonnyMJ differ.
var unicodeConjuncts = map[string]variantValue{
	// ক
	"ক্ক":   {modern: "°", classic: "°"},
	"ক্ট":   {modern: "±", classic: "±"},
	"ক্ট্র": {modern: "±ª", classic: "±ª"},
	"ক্ত":   {modern: "³", classic: "³"},
	"ক্ত্র": {modern: "³«", classic: "³«"},
	"ক্র":   {modern: "µ", classic: "µ"},
	"ক্স":   {modern: "·", classic: "·"},
	"ক্ষ":   {modern: "ÿ", classic: "¶"},
	"ক্ষ্ম": {modern: "²", classic: "²"},
	"ক্ম":   {modern: "K¥", classic: "K¥"},

	// গ ঘ ঙ
	"গ্ধ":   {modern: "»", classic: "»"},
	"গ্গ":   {modern: "¹", classic: "¹"},
	"গ্দ":   {modern: "º", classic: "º"},
	"ঙ্ক":   {modern: "¼", classic: "¼"},
	"ঙ্গ":   {modern: "½", classic: "½"},
	"ঙ্খ":   {modern: "•L", classic: "•L"},
	"ঙ্ঘ":   {modern: "•N", classic: "•N"},
	"ঙ্ক্ষ": {modern: "•ÿ", classic: "•¶"},

	// চ জ ঞ
	"চ্চ":   {modern: "”P", classic: "”P"},
	"চ্ছ":   {modern: "”Q", classic: "”Q"},
	"চ্ছ্ব": {modern: "”Q¡", classic: "”Q¡"},
	"চ্ঞ":   {modern: "”T", classic: "”T"},
	"জ্জ":   {modern: "¾", classic: "¾"},
	"জ্জ্ব": {modern: "¾¡", classic: "¾¡"},
	"জ্ঝ":   {modern: "À", classic: "À"},
	"জ্ঞ":   {modern: "Á", classic: "Á"},
	"ঞ্চ":   {modern: "Â", classic: "Â"},
	"ঞ্ছ":   {modern: "Ã", classic: "Ã"},
	"ঞ্জ":   {modern: "Ä", classic: "Ä"},
	"ঞ্ঝ":   {modern: "Å", classic: "Å"},

	// ট ড ণ
	"ট্ট": {modern: "Æ", classic: "Æ"},
	"ড্ড": {modern: "Ç", classic: "Ç"},
	"ণ্ট": {modern: "È", classic: "È"},
	"ণ্ঠ": {modern: "É", classic: "É"},
	"ণ্ড": {modern: "Ð", classic: "Ê"},
	"ণ্ঢ": {modern: "YX", classic: "YX"},

	// ত থ দ ধ
	"ত্ত":   {modern: "Ë", classic: "Ë"},
	"ত্ত্ব": {modern: "Ë¡", classic: "Ë¡"},
	"ত্ত্র": {modern: "Ë«", classic: "Ë«"},
	"ত্থ":   {modern: "Ì", classic: "Ì"},
	"ত্র":   {modern: "Î", classic: "Î"},
	"ত্ম":   {modern: "Z¥", classic: "Í"},
	"দ্দ":   {modern: "Ï", classic: "Ï"},
	"দ্দ্ব": {modern: "Ï¡", classic: "Ï¡"},
	"দ্ধ":   {modern: "×", classic: "×"},
	"দ্ব":   {modern: "Ø", classic: "Ø"},
	"দ্ম":   {modern: "Ù", classic: "Ù"},
	"দ্ভ":   {modern: "™¢", classic: "™¢"},
	"দ্গ":   {modern: "˜M", classic: "˜M"},
	"দ্ঘ":   {modern: "˜N", classic: "˜N"},

	// ন
	"ন্ঠ":   {modern: "Ú", classic: "Ú"},
	"ন্ড":   {modern: "Û", classic: "Û"},
	"ন্স":   {modern: "Ý", classic: "Ý"},
	"ন্ধ":   {modern: "Ü", classic: "Ü"},
	"ন্ত":   {modern: "šÍ", classic: "š—"},
	"ন্ত্র": {modern: "š¿", classic: "š¿"},
	"ন্থ":   {modern: "š’", classic: "š’"},
	"ন্দ":   {modern: "›`", classic: "›`"},
	"ন্ট":   {modern: "›U", classic: "›U"},
	"ন্ব":   {modern: "š^", classic: "š^"},
	"ন্দ্ব": {modern: "›Ø", classic: "›Ø"},
	"ন্ত্ব": {modern: "šÍ¡", classic: "š—¡"},
	"ন্হ":   {modern: "›n", classic: "›n"},

	// প ফ ব ভ ম
	"প্ট":   {modern: "Þ", classic: "Þ"},
	"প্ত":   {modern: "ß", classic: "ß"},
	"প্প":   {modern: "à", classic: "à"},
	"প্স":   {modern: "á", classic: "á"},
	"ব্জ":   {modern: "â", classic: "â"},
	"ব্দ":   {modern: "ã", classic: "ã"},
	"ব্ধ":   {modern: "ä", classic: "ä"},
	"ভ্র":   {modern: "å", classic: "å"},
	"ম্ন":   {modern: "gœ", classic: "æ"},
	"ম্ফ":   {modern: "ç", classic: "ç"},
	"ম্প":   {modern: "¤ú", classic: "¤c"},
	"ম্প্র": {modern: "¤úª", classic: "¤cÖ"},
	"ম্ব":   {modern: "¤^", classic: "¤^"},
	"ম্ভ":   {modern: "¤¢", classic: "¤¢"},
	"ম্ভ্র": {modern: "¤£", classic: "¤£"},
	"ম্ম":   {modern: "¤§", classic: "¤§"},
	"ম্ল":   {modern: "¤ø", classic: "¤¬"},

	// ল শ ষ স হ
	"ল্ক":   {modern: "é", classic: "é"},
	"ল্গ":   {modern: "ê", classic: "ê"},
	"ল্ট":   {modern: "ë", classic: "ë"},
	"ল্ড":   {modern: "ì", classic: "ì"},
	"ল্প":   {modern: "í", classic: "í"},
	"ল্ফ":   {modern: "î", classic: "î"},
	"ল্ভ":   {modern: "j¢", classic: "j¢"},
	"শ্চ":   {modern: "ð", classic: "ð"},
	"শ্ছ":   {modern: "ñ", classic: "ñ"},
	"ষ্ণ":   {modern: "ò", classic: "ò"},
	"ষ্ট":   {modern: "ó", classic: "ó"},
	"ষ্ঠ":   {modern: "ô", classic: "ô"},
	"ষ্ফ":   {modern: "õ", classic: "õ"},
	"ষ্ক":   {modern: "®‹", classic: "®‹"},
	"ষ্প":   {modern: "®ú", classic: "®c"},
	"ষ্প্র": {modern: "®úª", classic: "®cÖ"},
	"ষ্ম":   {modern: "®§", classic: "®§"},
	"ষ্ক্র": {modern: "®Œ", classic: "®Œ"},
	"স্খ":   {modern: "ö", classic: "ö"},
	"স্ট":   {modern: "÷", classic: "÷"},
	"স্ফ":   {modern: "ù", classic: "ù"},
	"স্ক":   {modern: "¯‹", classic: "¯‹"},
	"স্ক্র": {modern: "¯Œ", classic: "¯Œ"},
	"স্ত":   {modern: "¯Í", classic: "¯—"},
	"স্ত্র": {modern: "¯¿", classic: "¯¿"},
	"স্ত্ব": {modern: "¯Í¡", classic: "¯—¡"},
	"স্থ":   {modern: "¯’", classic: "¯’"},
	"স্ন":   {modern: "mœ", classic: "ø"},
	"স্প":   {modern: "¯ú", classic: "¯c"},
	"স্প্র": {modern: "¯úª", classic: "¯cÖ"},
	"স্প্ল": {modern: "¯úø", classic: "¯c¬"},
	"স্ব":   {modern: "¯^", classic: "¯^"},
	"স্ম":   {modern: "¯§", classic: "¯§"},
	"স্ল":   {modern: "¯ø", classic: "¯¬"},
	"হ্ন":   {modern: "ý", classic: "ý"},
	"হ্ম":   {modern: "þ", classic: "þ"},
}

var unicodeFirstHalf = map[rune]rune{
	'ম': '¤',
	'ষ': '®',
	'স': '¯',
	'চ': '”',
	'ঙ': '•',
	'ন': '›', // 'š' before ত থ ব
	'দ': '˜', // '™' before ভ
}

var unicodeSecondHalfRune = map[rune]rune{
	'য': '¨',
	'র': 'ª',
	'ব': '¡',
	'ম': '¥',
	'ল': 'ø',
	'ন': 'œ',
	'ণ': 'è',
	'ক': '‹',
	'ত': 'Í',
	'থ': '’',
	'ভ': '¢',
	'প': 'ú',
}

// wideKarConsonants lists consonants that take wide below-base kars (y, ~, „).
var wideKarConsonants = map[rune]bool{
	'খ': true, 'গ': true, 'ঘ': true, 'ণ': true, 'থ': true,
	'দ': true, 'ধ': true, 'ন': true, 'প': true, 'ব': true,
	'ম': true, 'য': true, 'র': true, 'ল': true, 'শ': true,
	'ষ': true, 'স': true, 'হ': true, runeYya: true,
}

// raGlyphSuffixes identifies Bijoy glyphs whose final stroke is র / র-ফলা.
var raGlyphSuffixes = map[rune]bool{
	'i': true, 'ª': true, 'Ö': true, '«': true, 'Î': true,
	'µ': true, 'å': true, '¿': true, 'Œ': true, '£': true,
}

// Precomputed immutable lookup structures built once at package initialization.
var (
	bijoySeqTrie    *runeTrie[string]
	unicodeConjTrie *runeTrie[variantValue]
	bijoyASCIIFast  [128]string
	bijoyGlyphFlags map[rune]glyphFlags
	bijoyASCIIFlags [128]glyphFlags
)

func init() {
	bijoySeqTrie = newRuneTrie[string]()
	for seq, uni := range bijoySequences {
		bijoySeqTrie.insert(seq, uni)
	}

	unicodeConjTrie = newRuneTrie[variantValue]()
	for conj, val := range unicodeConjuncts {
		unicodeConjTrie.insert(conj, val)
	}

	bijoyGlyphFlags = make(map[rune]glyphFlags, len(bijoyBaseMap)+len(bijoyContextualRules))

	setFlag := func(r rune, f glyphFlags) {
		bijoyGlyphFlags[r] |= f
		if r >= 0 && r < 128 {
			bijoyASCIIFlags[r] |= f
		}
	}

	for r, uni := range bijoyBaseMap {
		if r >= 0 && r < 128 {
			bijoyASCIIFast[r] = uni
		}
		first, _ := utf8.DecodeRuneInString(uni)
		if isBanglaConsonant(first) {
			setFlag(r, flagConsStart|flagLetterStart)
		} else if first == runeHasanta {
			setFlag(r, flagLetterStart)
		}
	}

	for _, r := range []rune{'Í', 'æ', 'ø', 'Ð', '÷'} {
		setFlag(r, flagConsStart|flagLetterStart)
	}
	for _, r := range []rune{'—', '@', '\u2212', '‘', '’'} {
		setFlag(r, flagLetterStart)
	}
	for _, r := range []rune{'¨', 'ª', 'Ö', '«', '^', 'Ÿ', '¡', '¦', '¢', '£', '¥', '§', '¬', '\u00AD', 'œ', 'è', 'ú', '‹', 'Œ', '¿', '\u2212'} {
		setFlag(r, flagSecondHalf)
	}
	for _, r := range []rune{'¤', '®', '¯', 'š', '›', '˜', '™', '•', '”'} {
		setFlag(r, flagFirstHalf)
	}
	for _, r := range []rune{'×', '±', '°', 'µ', '¹', '²', '³', '¼', '½', '¾'} {
		setFlag(r, flagDigitSym)
	}
	for _, r := range []rune{'·', '°', '±', '×', '÷', '¹', '²', '³', '¼', '½', '¾', '»', '§'} {
		setFlag(r, flagStandalone)
	}
	for r := range bijoyContextualRules {
		setFlag(r, flagContextual)
	}
}

func isBanglaConsonant(r rune) bool {
	if r >= '\u0995' && r <= '\u09B9' {
		return r != '\u09A9' && r != '\u09B1' && (r < '\u09B3' || r > '\u09B5')
	}
	return r == runeRra || r == runeRrha || r == runeYya
}

func lookupBijoyBase(r rune) (string, bool) {
	if r >= 0 && r < 128 {
		v := bijoyASCIIFast[r]
		return v, v != ""
	}
	v, ok := bijoyBaseMap[r]
	return v, ok
}

func lookupBijoyFlags(r rune) glyphFlags {
	if r >= 0 && r < 128 {
		return bijoyASCIIFlags[r]
	}
	return bijoyGlyphFlags[r]
}
