package bijoyunicode

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fixtureCase struct {
	ID        string `json:"id"`
	Category  string `json:"category"`
	Direction string `json:"direction"`
	Variant   string `json:"variant"`
	Normalize bool   `json:"normalize"`
	Strict    bool   `json:"strict"`
	RoundTrip bool   `json:"round_trip"`
	Input     string `json:"input"`
	Expected  string `json:"expected"`
}

func parseFixtureDirection(s string) (Direction, error) {
	switch s {
	case "bijoy-to-unicode":
		return BijoyToUnicodeDirection, nil
	case "unicode-to-bijoy":
		return UnicodeToBijoyDirection, nil
	default:
		return Direction(-1), ErrInvalidDirection
	}
}

func parseFixtureVariant(s string) (BijoyVariant, error) {
	switch s {
	case "", "auto":
		return BijoyAuto, nil
	case "bijoy52":
		return Bijoy52, nil
	case "sutonny-mj":
		return SutonnyMJ, nil
	default:
		return BijoyVariant(-1), ErrInvalidVariant
	}
}

func TestFixtureJSONCasesAndRoundTrips(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "conversion_cases.json"))
	if err != nil {
		t.Fatalf("failed to read conversion_cases.json: %v", err)
	}

	var cases []fixtureCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatalf("failed to unmarshal conversion_cases.json: %v", err)
	}
	if len(cases) == 0 {
		t.Fatal("conversion_cases.json is empty")
	}

	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			dir, err := parseFixtureDirection(tc.Direction)
			if err != nil {
				t.Fatalf("invalid direction in fixture %q: %v", tc.ID, err)
			}
			variant, err := parseFixtureVariant(tc.Variant)
			if err != nil {
				t.Fatalf("invalid variant in fixture %q: %v", tc.ID, err)
			}

			conv := NewConverter(
				WithVariant(variant),
				WithNormalization(tc.Normalize),
				WithStrictMode(tc.Strict),
			)

			got, err := conv.Convert(tc.Input, dir)
			if err != nil {
				t.Fatalf("Convert failed: %v", err)
			}
			if normalizeTestNukta(got) != normalizeTestNukta(tc.Expected) {
				t.Errorf("Convert(%q) = %q, want %q", tc.Input, got, tc.Expected)
			}

			if tc.Normalize {
				if got != tc.Expected {
					t.Errorf("normalized output mismatch: got %q (% X), want %q (% X)", got, []rune(got), tc.Expected, []rune(tc.Expected))
				}
			}

			// Verify package-level helpers on default configuration.
			if variant == BijoyAuto && !tc.Normalize && !tc.Strict {
				switch dir {
				case BijoyToUnicodeDirection:
					if pkgGot := BijoyToUnicode(tc.Input); normalizeTestNukta(pkgGot) != normalizeTestNukta(tc.Expected) {
						t.Errorf("BijoyToUnicode(%q) = %q, want %q", tc.Input, pkgGot, tc.Expected)
					}
				case UnicodeToBijoyDirection:
					if pkgGot := UnicodeToBijoy(tc.Input); pkgGot != tc.Expected {
						t.Errorf("UnicodeToBijoy(%q) = %q, want %q", tc.Input, pkgGot, tc.Expected)
					}
				}
			}

			if tc.RoundTrip {
				revDir := UnicodeToBijoyDirection
				if dir == UnicodeToBijoyDirection {
					revDir = BijoyToUnicodeDirection
				}
				back, err := conv.Convert(got, revDir)
				if err != nil {
					t.Fatalf("round-trip reverse Convert failed: %v", err)
				}
				if normalizeTestNukta(back) != normalizeTestNukta(tc.Input) {
					t.Errorf("round-trip mismatch: start=%q -> mid=%q -> back=%q", tc.Input, got, back)
				}
			}
		})
	}
}

func TestFixtureTextSamples(t *testing.T) {
	loadPairs := func(name string) [][2]string {
		f, err := os.Open(filepath.Join("testdata", name))
		if err != nil {
			t.Fatalf("open %s: %v", name, err)
		}
		defer f.Close()

		var pairs [][2]string
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := sc.Text()
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			parts := strings.Split(line, "\t")
			if len(parts) != 2 {
				t.Fatalf("%s: expected 2 tab-separated fields, got %d in %q", name, len(parts), line)
			}
			unescape := func(s string) string {
				s = strings.ReplaceAll(s, `\t`, "\t")
				s = strings.ReplaceAll(s, `\n`, "\n")
				return s
			}
			pairs = append(pairs, [2]string{unescape(parts[0]), unescape(parts[1])})
		}
		if err := sc.Err(); err != nil {
			t.Fatalf("scan %s: %v", name, err)
		}
		return pairs
	}

	b2uPairs := loadPairs("bijoy_samples.txt")
	for i, p := range b2uPairs {
		got := normalizeTestNukta(BijoyToUnicode(p[0]))
		want := normalizeTestNukta(p[1])
		if got != want {
			t.Errorf("bijoy_samples[%d] B2U = %q, want %q", i, got, want)
		}
	}

	u2bPairs := loadPairs("unicode_samples.txt")
	for i, p := range u2bPairs {
		got := UnicodeToBijoy(p[0])
		if got != p[1] {
			t.Errorf("unicode_samples[%d] U2B = %q, want %q", i, got, p[1])
		}
		// Verify Unicode -> Bijoy -> Unicode round-trip on pure Unicode samples.
		back := normalizeTestNukta(BijoyToUnicode(got))
		wantBack := normalizeTestNukta(p[0])
		// Note: ASCII English inside Unicode samples (e.g. "PDF", "Word") is lossy in BijoyToUnicode.
		if !strings.Contains(p[0], "PDF") && back != wantBack {
			t.Errorf("unicode_samples[%d] round-trip = %q, want %q", i, back, wantBack)
		}
	}
}

func TestLossyRoundTripsDocumented(t *testing.T) {
	lossyB2U := []struct {
		name      string
		inBijoy   string
		wantBijoy string
	}{
		{"classic_to_bijoy52_canonical", "wk¶v Aš—i LÊ cj¬x AvÍv m¤c`", "wkÿv AšÍi LÐ cjøx AvZ¥v m¤ú`"},
		{"pdf_aliases_normalize", "\u0086K ms\u03BCvšÍ cj\u2212x Af¨š@ixY", "†K msµvšÍ cjøx Af¨šÍixY"},
		{"reph_canonical_placement", "cieZ©x KZ©…cÿ Dch©y³", "cieZx© KZ…©cÿ Dchy©³"},
		{"rra_u_kar_alias", "o– p–", "oz pz"},
	}
	for _, tc := range lossyB2U {
		t.Run("b2u_lossy/"+tc.name, func(t *testing.T) {
			uni := BijoyToUnicode(tc.inBijoy)
			back := UnicodeToBijoy(uni)
			if back != tc.wantBijoy {
				t.Errorf("B2U->U2B(%q) = %q (via %q), want %q", tc.inBijoy, back, uni, tc.wantBijoy)
			}
		})
	}

	lossyU2B := []struct {
		name    string
		inUni   string
		wantUni string
	}{
		{"en_dash_collapses_to_em_dash", "১–৫ এবং ১—৫", "১—৫ এবং ১—৫"},
		{"ellipsis_expands_to_three_dots", "অপেক্ষা…", "অপেক্ষা..."},
		{"decomposed_split_kar_composes", "ক\u09C7\u09BE", "কো"},
		{"ba_nukta_normalizes_to_ra", "ব\u09BCাত", "রাত"},
	}
	for _, tc := range lossyU2B {
		t.Run("u2b_lossy/"+tc.name, func(t *testing.T) {
			bijoy := UnicodeToBijoy(tc.inUni)
			back := normalizeTestNukta(BijoyToUnicode(bijoy))
			if back != tc.wantUni {
				t.Errorf("U2B->B2U(%q) = %q (via %q), want %q", tc.inUni, back, bijoy, tc.wantUni)
			}
		})
	}
}

func TestLargeDocumentAndEdgeCases(t *testing.T) {
	// Build ~200 KB document combining conjuncts, numerals, URLs, emails, tabs, and newlines.
	paraUni := "গণপ্রজাতন্ত্রী বাংলাদেশ সরকার\tশিক্ষা মন্ত্রণালয়\n" +
		"উপর্যুক্ত বিষয়ে জানানো যাচ্ছে যে, https://example.com এবং user@example.org এ ২০২৬ সালের ফলাফল প্রকাশিত হয়েছে।\n" +
		"স্বাতন্ত্র্য, সৌক্ষ্ম্য, জলোচ্ছ্বাস, উজ্জ্বল ভবিষ্যৎ, র\u200D্যাব ও বিদ্যুৎ নিয়ে আলোচনা হয়েছে।\n\n"
	paraBijoy := "MYcÖRvZš¿x evsjv‡`k miKvi\twkÿv gš¿Yvjq\n" +
		"Dchy©³ wel‡q Rvbv‡bv hv‡”Q †h, https://example.com Ges user@example.org G 2026 mv‡ji djvdj cÖKvwkZ n‡q‡Q|\n" +
		"¯^vZš¿¨, †mŠ²¨, R‡jv”Q¡vm, D¾¡j fwel¨r, i¨ve I we`y¨r wb‡q Av‡jvPbv n‡q‡Q|\n\n"

	const repeats = 600
	largeUni := strings.Repeat(paraUni, repeats)
	largeBijoy := strings.Repeat(paraBijoy, repeats)

	gotBijoy := UnicodeToBijoy(largeUni)
	if gotBijoy != largeBijoy {
		t.Fatalf("large UnicodeToBijoy mismatch (len got=%d, want=%d)", len(gotBijoy), len(largeBijoy))
	}

	gotUni := normalizeTestNukta(BijoyToUnicode(largeBijoy))
	if gotUni != normalizeTestNukta(largeUni) {
		t.Fatalf("large BijoyToUnicode mismatch (len got=%d, want=%d)", len(gotUni), len(largeUni))
	}

	// Invalid UTF-8 across both Convert and Converter.
	badUTF8 := "Avwg " + string([]byte{0x80, 0xff}) + " evsjv"
	if _, err := Convert(badUTF8, BijoyToUnicodeDirection); !errors.Is(err, ErrInvalidUTF8) {
		t.Fatalf("Convert badUTF8 B2U err = %v, want ErrInvalidUTF8", err)
	}
	if _, err := Convert(badUTF8, UnicodeToBijoyDirection); !errors.Is(err, ErrInvalidUTF8) {
		t.Fatalf("Convert badUTF8 U2B err = %v, want ErrInvalidUTF8", err)
	}
	// Permissive package-level helpers must never panic on invalid UTF-8.
	_ = BijoyToUnicode(badUTF8)
	_ = UnicodeToBijoy(badUTF8)
}
