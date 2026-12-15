package bijoyunicode

import (
	"errors"
	"sync"
	"testing"
)

func TestBijoySeqTrieLongestMatch(t *testing.T) {
	tests := []struct {
		input   string
		want    string
		wantLen int
		wantOK  bool
	}{
		{input: "Avwg", want: "আ", wantLen: len("Av"), wantOK: true},
		{input: "Avgvi", want: "আ", wantLen: len("Av"), wantOK: true},
		{input: "A", want: "", wantLen: 0, wantOK: false},
		{input: "i¨ve", want: "র\u200D্য", wantLen: len("i¨"), wantOK: true},
		{input: "ivZ", want: "", wantLen: 0, wantOK: false},
		{input: "", want: "", wantLen: 0, wantOK: false},
	}

	for _, tc := range tests {
		got, n, ok := bijoySeqTrie.matchLongest(tc.input)
		if ok != tc.wantOK || got != tc.want || n != tc.wantLen {
			t.Errorf("bijoySeqTrie.matchLongest(%q) = (%q, %d, %v), want (%q, %d, %v)",
				tc.input, got, n, ok, tc.want, tc.wantLen, tc.wantOK)
		}
	}
}

func TestUnicodeConjTrieLongestMatchAndVariants(t *testing.T) {
	tests := []struct {
		input       string
		wantModern  string
		wantClassic string
		wantPrefix  string
	}{
		{input: "ক্ষ্ম্যব", wantModern: "²", wantClassic: "²", wantPrefix: "ক্ষ্ম"},
		{input: "ঙ্ক্ষিত", wantModern: "•ÿ", wantClassic: "•¶", wantPrefix: "ঙ্ক্ষ"},
		{input: "ক্ষতি", wantModern: "ÿ", wantClassic: "¶", wantPrefix: "ক্ষ"},
		{input: "খণ্ডন"[3:], wantModern: "Ð", wantClassic: "Ê", wantPrefix: "ণ্ড"},
		{input: "আত্মা"[3:], wantModern: "Z¥", wantClassic: "Í", wantPrefix: "ত্ম"},
		{input: "ন্ত্বনা", wantModern: "šÍ¡", wantClassic: "š—¡", wantPrefix: "ন্ত্ব"},
		{input: "ন্তু", wantModern: "šÍ", wantClassic: "š—", wantPrefix: "ন্ত"},
		{input: "স্ত্ব", wantModern: "¯Í¡", wantClassic: "¯—¡", wantPrefix: "স্ত্ব"},
		{input: "স্তব", wantModern: "¯Í", wantClassic: "¯—", wantPrefix: "স্ত"},
		{input: "স্প্ল", wantModern: "¯úø", wantClassic: "¯c¬", wantPrefix: "স্প্ল"},
		{input: "স্প্র", wantModern: "¯úª", wantClassic: "¯cÖ", wantPrefix: "স্প্র"},
		{input: "স্প", wantModern: "¯ú", wantClassic: "¯c", wantPrefix: "স্প"},
		{input: "ম্ন", wantModern: "gœ", wantClassic: "æ", wantPrefix: "ম্ন"},
		{input: "স্ন", wantModern: "mœ", wantClassic: "ø", wantPrefix: "স্ন"},
		{input: "ম্ল", wantModern: "¤ø", wantClassic: "¤¬", wantPrefix: "ম্ল"},
		{input: "স্ল", wantModern: "¯ø", wantClassic: "¯¬", wantPrefix: "স্ল"},
		{input: "ক্ত্র", wantModern: "³«", wantClassic: "³«", wantPrefix: "ক্ত্র"},
		{input: "ত্ত্র", wantModern: "Ë«", wantClassic: "Ë«", wantPrefix: "ত্ত্র"},
	}

	for _, tc := range tests {
		val, n, ok := unicodeConjTrie.matchLongest(tc.input)
		if !ok {
			t.Fatalf("unicodeConjTrie.matchLongest(%q) did not match", tc.input)
		}
		if n != len(tc.wantPrefix) {
			t.Errorf("unicodeConjTrie.matchLongest(%q) matched %d bytes (%q), want %d bytes (%q)",
				tc.input, n, tc.input[:n], len(tc.wantPrefix), tc.wantPrefix)
		}
		if got := val.forVariant(Bijoy52); got != tc.wantModern {
			t.Errorf("%q modern = %q, want %q", tc.wantPrefix, got, tc.wantModern)
		}
		if got := val.forVariant(BijoyAuto); got != tc.wantModern {
			t.Errorf("%q auto = %q, want %q", tc.wantPrefix, got, tc.wantModern)
		}
		if got := val.forVariant(SutonnyMJ); got != tc.wantClassic {
			t.Errorf("%q classic = %q, want %q", tc.wantPrefix, got, tc.wantClassic)
		}
	}
}

func TestResolvedMappingConflicts(t *testing.T) {
	cases := []struct {
		bijoy rune
		want  string
	}{
		{'²', "ক্ষ্ম"},
		{'è', "্ণ"},
		{'œ', "্ন"},
		{'ÿ', "ক্ষ"},
		{'¶', "ক্ষ"},
		{'Á', "জ্ঞ"},
		{'¹', "গ্গ"},
		{'Ñ', "—"},
		{'Ò', "“"},
		{'Ó', "”"},
		{'Ô', "‘"},
		{'Õ', "’"},
	}

	for _, tc := range cases {
		got, ok := lookupBijoyBase(tc.bijoy)
		if !ok || got != tc.want {
			t.Errorf("lookupBijoyBase(%q) = (%q, %v), want (%q, true)", tc.bijoy, got, ok, tc.want)
		}
	}
}

func TestCoreAlphabetAndDigitSymmetry(t *testing.T) {
	// Independent vowels (except আ which is sequence "Av")
	vowels := []rune{'অ', 'ই', 'ঈ', 'উ', 'ঊ', 'ঋ', 'এ', 'ঐ', 'ও', 'ঔ'}
	for _, v := range vowels {
		b, ok := unicodeVowels[v]
		if !ok {
			t.Fatalf("missing vowel %q in unicodeVowels", v)
		}
		if len([]rune(b)) != 1 {
			t.Fatalf("unexpected multi-rune vowel mapping %q -> %q", v, b)
		}
		br := []rune(b)[0]
		back, ok := lookupBijoyBase(br)
		if !ok || back != string(v) {
			t.Errorf("vowel symmetry failed: %q -> %q -> %q", v, b, back)
		}
	}

	// Consonants
	for u, b := range unicodeConsonants {
		back, ok := lookupBijoyBase(b)
		if !ok || back != string(u) {
			t.Errorf("consonant symmetry failed: %q -> %q -> %q", u, b, back)
		}
	}

	// Digits
	for d := rune('0'); d <= '9'; d++ {
		got, ok := lookupBijoyBase(d)
		want := string('০' + (d - '0'))
		if !ok || got != want {
			t.Errorf("digit %q -> (%q, %v), want (%q, true)", d, got, ok, want)
		}
		if unicodeSigns['০'+(d-'0')] != string(d) {
			t.Errorf("reverse digit %q missing", '০'+(d-'0'))
		}
	}
}

func TestFoldBijoyRune(t *testing.T) {
	tests := []struct {
		in   rune
		want rune
	}{
		{0x0086, '†'},
		{0x0087, '‡'},
		{0x0099, '™'},
		{0xF086, '†'},
		{0xF04B, 'K'},
		{0x03BC, 'µ'},
		{'K', 'K'},
	}
	for _, tc := range tests {
		if got := foldBijoyRune(tc.in); got != tc.want {
			t.Errorf("foldBijoyRune(U+%04X) = %q (U+%04X), want %q (U+%04X)", tc.in, got, got, tc.want, tc.want)
		}
	}
}

func TestASCIIFastTableMatchesBaseMap(t *testing.T) {
	for r := rune(0); r < 128; r++ {
		want, wantOK := bijoyBaseMap[r]
		got, gotOK := lookupBijoyBase(r)
		if gotOK != wantOK || got != want {
			t.Errorf("ASCII fast mismatch for 0x%02X: got (%q, %v), want (%q, %v)", r, got, gotOK, want, wantOK)
		}
	}
}

func TestOptionsAndErrors(t *testing.T) {
	cfg := defaultConfig()
	if err := cfg.validate(); err != nil {
		t.Fatalf("defaultConfig().validate() failed: %v", err)
	}
	WithStrictMode(true)(&cfg)
	WithNormalization(true)(&cfg)
	WithVariant(SutonnyMJ)(&cfg)
	if !cfg.strictMode || !cfg.normalize || cfg.variant != SutonnyMJ {
		t.Fatalf("options did not apply: %+v", cfg)
	}
	if err := cfg.validate(); err != nil {
		t.Fatalf("valid variant failed validation: %v", err)
	}

	WithVariant(BijoyVariant(99))(&cfg)
	if err := cfg.validate(); !errors.Is(err, ErrInvalidVariant) {
		t.Fatalf("invalid variant error = %v, want ErrInvalidVariant", err)
	}

	if !BijoyToUnicodeDirection.IsValid() || !UnicodeToBijoyDirection.IsValid() || Direction(99).IsValid() {
		t.Fatal("Direction.IsValid failed")
	}
	if BijoyToUnicodeDirection.String() != "bijoy-to-unicode" || UnicodeToBijoyDirection.String() != "unicode-to-bijoy" || Direction(99).String() != "unknown" {
		t.Fatal("Direction.String failed")
	}
	if BijoyAuto.String() != "auto" || Bijoy52.String() != "bijoy52" || SutonnyMJ.String() != "sutonny-mj" || BijoyVariant(99).String() != "unknown" {
		t.Fatal("BijoyVariant.String failed")
	}

	ce := &ConversionError{Op: "BijoyToUnicode", Position: 4, Sequence: "xyz", Err: ErrUnrecognizedSequence}
	if !errors.Is(ce, ErrUnrecognizedSequence) {
		t.Fatal("ConversionError unwrap failed")
	}
	if ce.Error() == "" {
		t.Fatal("ConversionError.Error returned empty string")
	}
}

func TestMappingConcurrentReads(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				if v, _, ok := bijoySeqTrie.matchLongest("Avgvi"); !ok || v != "আ" {
					t.Errorf("concurrent bijoySeqTrie mismatch: %q %v", v, ok)
				}
				if v, _, ok := unicodeConjTrie.matchLongest("ক্ষ্ম্য"); !ok || v.forVariant(Bijoy52) != "²" {
					t.Errorf("concurrent unicodeConjTrie mismatch: %v %v", v, ok)
				}
				if v, ok := lookupBijoyBase('ÿ'); !ok || v != "ক্ষ" {
					t.Errorf("concurrent lookupBijoyBase mismatch: %q %v", v, ok)
				}
				if lookupBijoyFlags('©')&flagContextual == 0 {
					t.Errorf("concurrent lookupBijoyFlags mismatch")
				}
			}
		}()
	}
	wg.Wait()
}
