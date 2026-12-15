package bijoyunicode

import (
	"errors"
	"sync"
	"testing"
)

func TestConverterDefaultsAndNilSafety(t *testing.T) {
	c := NewConverter()
	got, err := c.BijoyToUnicode("Avgvi †mvbvi evsjv")
	if err != nil || got != "আমার সোনার বাংলা" {
		t.Fatalf("NewConverter().BijoyToUnicode = (%q, %v), want (%q, nil)", got, err, "আমার সোনার বাংলা")
	}

	got, err = c.UnicodeToBijoy("আমার সোনার বাংলা")
	if err != nil || got != "Avgvi †mvbvi evsjv" {
		t.Fatalf("NewConverter().UnicodeToBijoy = (%q, %v), want (%q, nil)", got, err, "Avgvi †mvbvi evsjv")
	}

	got, err = c.Convert("আমার সোনার বাংলা", UnicodeToBijoyDirection)
	if err != nil || got != "Avgvi †mvbvi evsjv" {
		t.Fatalf("NewConverter().Convert = (%q, %v), want (%q, nil)", got, err, "Avgvi †mvbvi evsjv")
	}

	var zero Converter
	if out, err := zero.BijoyToUnicode("Avgvi"); err != nil || out != "আমার" {
		t.Fatalf("zero Converter failed: (%q, %v)", out, err)
	}

	var nilConv *Converter
	if out, err := nilConv.UnicodeToBijoy("আমার"); err != nil || out != "Avgvi" {
		t.Fatalf("nil *Converter failed: (%q, %v)", out, err)
	}
}

func TestConverterStrictMode(t *testing.T) {
	strict := NewConverter(WithStrictMode(true))
	permissive := NewConverter(WithStrictMode(false))

	badBijoy := []string{
		"Avwg €",  // unmapped Windows-1252 symbol
		"Avwg ¯",  // dangling first-half glyph
		"¨Avwg",   // dangling ya-phalaa at start
		"Avwg †",  // dangling pre-kar
		"š",       // dangling half-form alone
		"\x01abc", // control char
	}
	for _, in := range badBijoy {
		if _, err := permissive.BijoyToUnicode(in); err != nil {
			t.Errorf("permissive BijoyToUnicode(%q) returned unexpected err: %v", in, err)
		}
		if _, err := strict.BijoyToUnicode(in); !errors.Is(err, ErrUnrecognizedSequence) {
			t.Errorf("strict BijoyToUnicode(%q) err = %v, want ErrUnrecognizedSequence", in, err)
		}
	}

	badUnicode := []string{
		"আমি ৄ",
		"ঌ বাংলা",
		"অসমীয়া ৰ ৱ",
	}
	for _, in := range badUnicode {
		if _, err := permissive.UnicodeToBijoy(in); err != nil {
			t.Errorf("permissive UnicodeToBijoy(%q) returned unexpected err: %v", in, err)
		}
		if _, err := strict.UnicodeToBijoy(in); !errors.Is(err, ErrUnrecognizedSequence) {
			t.Errorf("strict UnicodeToBijoy(%q) err = %v, want ErrUnrecognizedSequence", in, err)
		}
	}

	// Valid text must succeed in strict mode.
	if out, err := strict.BijoyToUnicode("Avgvi †mvbvi evsjv|"); err != nil || out != "আমার সোনার বাংলা।" {
		t.Errorf("strict valid BijoyToUnicode = (%q, %v)", out, err)
	}
	if out, err := strict.UnicodeToBijoy("আমার সোনার বাংলা।"); err != nil || out != "Avgvi †mvbvi evsjv|" {
		t.Errorf("strict valid UnicodeToBijoy = (%q, %v)", out, err)
	}
}

func TestConverterNormalization(t *testing.T) {
	noNorm := NewConverter(WithNormalization(false))
	withNorm := NewConverter(WithNormalization(true))

	// Precomposed vs NFC decomposed dotted consonants.
	outRaw, err := noNorm.BijoyToUnicode("evwo Avlvp Avqbv")
	if err != nil {
		t.Fatalf("noNorm error: %v", err)
	}
	if outRaw != "বা\u09DCি আষা\u09DD আ\u09DFনা" {
		t.Errorf("noNorm = %q (% X), want precomposed ড়/ঢ়/য়", outRaw, []rune(outRaw))
	}

	outNFC, err := withNorm.BijoyToUnicode("evwo Avlvp Avqbv")
	if err != nil {
		t.Fatalf("withNorm error: %v", err)
	}
	if outNFC != "বা\u09A1\u09BCি আষা\u09A2\u09BC আ\u09AF\u09BCনা" {
		t.Errorf("withNorm = %q (% X), want NFC decomposed", outNFC, []rune(outNFC))
	}

	// ZWJ in র‍্যাব must be preserved under normalization.
	outZWJ, err := withNorm.BijoyToUnicode("i¨ve")
	if err != nil || outZWJ != "র\u200D্যাব" {
		t.Errorf("withNorm preserved ZWJ failed: (%q, %v)", outZWJ, err)
	}

	// Normalization on Unicode -> Bijoy handles ব+় -> র, ে+া -> ো, ত+্+ZWJ -> ৎ.
	outU2B, err := withNorm.UnicodeToBijoy("ব\u09BCাম ক\u09C7\u09BE ত\u09CD\u200D")
	if err != nil || outU2B != "ivg †Kv r" {
		t.Errorf("withNorm UnicodeToBijoy = (%q, %v), want %q", outU2B, err, "ivg †Kv r")
	}

	// Non-Bengali combining mark in Unicode -> Bijoy must not be corrupted by Bengali normalization.
	latin := "cafe\u0301"
	if got, err := withNorm.UnicodeToBijoy(latin); err != nil || got != latin {
		t.Errorf("withNorm altered non-Bengali text: got %q, want %q (err=%v)", got, latin, err)
	}
}

func TestConverterVariants(t *testing.T) {
	autoConv := NewConverter(WithVariant(BijoyAuto))
	b52Conv := NewConverter(WithVariant(Bijoy52))
	classicConv := NewConverter(WithVariant(SutonnyMJ))

	uniSample := "শিক্ষা অন্তর রুমাল খণ্ড পল্লী আত্মা"
	wantModern := "wkÿv AšÍi iægvj LÐ cjøx AvZ¥v"
	wantClassic := "wk¶v Aš—i i“gvj LÊ cj¬x AvÍv"

	if got, err := autoConv.UnicodeToBijoy(uniSample); err != nil || got != wantModern {
		t.Errorf("BijoyAuto U2B = (%q, %v), want %q", got, err, wantModern)
	}
	if got, err := b52Conv.UnicodeToBijoy(uniSample); err != nil || got != wantModern {
		t.Errorf("Bijoy52 U2B = (%q, %v), want %q", got, err, wantModern)
	}
	if got, err := classicConv.UnicodeToBijoy(uniSample); err != nil || got != wantClassic {
		t.Errorf("SutonnyMJ U2B = (%q, %v), want %q", got, err, wantClassic)
	}

	// SutonnyMJ B2U uses classic rules for Ð (dash), æ (ম্ন), ø (স্ন), Í (ত্ম).
	if got, err := classicConv.BijoyToUnicode("KÐL wbæ †øn AvÍv"); err != nil || got != "ক–খ নিম্ন স্নেহ আত্মা" {
		t.Errorf("SutonnyMJ B2U = (%q, %v), want %q", got, err, "ক–খ নিম্ন স্নেহ আত্মা")
	}
	// BijoyAuto / Bijoy52 disambiguate Ð as ণ্ড after Bangla letters.
	if got, err := b52Conv.BijoyToUnicode("LÐ"); err != nil || got != "খণ্ড" {
		t.Errorf("Bijoy52 B2U = (%q, %v), want %q", got, err, "খণ্ড")
	}
}

func TestConverterOptionAndDirectionValidation(t *testing.T) {
	invalidVar := NewConverter(WithVariant(BijoyVariant(99)))
	if _, err := invalidVar.BijoyToUnicode("Avwg"); !errors.Is(err, ErrInvalidVariant) {
		t.Errorf("BijoyToUnicode invalid variant err = %v, want ErrInvalidVariant", err)
	}
	if _, err := invalidVar.UnicodeToBijoy("আমি"); !errors.Is(err, ErrInvalidVariant) {
		t.Errorf("UnicodeToBijoy invalid variant err = %v, want ErrInvalidVariant", err)
	}
	if _, err := invalidVar.Convert("আমি", UnicodeToBijoyDirection); !errors.Is(err, ErrInvalidVariant) {
		t.Errorf("Convert invalid variant err = %v, want ErrInvalidVariant", err)
	}

	valid := NewConverter()
	if _, err := valid.Convert("আমি", Direction(77)); !errors.Is(err, ErrInvalidDirection) {
		t.Errorf("Convert invalid direction err = %v, want ErrInvalidDirection", err)
	}
	if _, err := valid.BijoyToUnicode(string([]byte{0xff})); !errors.Is(err, ErrInvalidUTF8) {
		t.Errorf("BijoyToUnicode invalid UTF-8 err = %v, want ErrInvalidUTF8", err)
	}
	if _, err := valid.UnicodeToBijoy(string([]byte{0xfe})); !errors.Is(err, ErrInvalidUTF8) {
		t.Errorf("UnicodeToBijoy invalid UTF-8 err = %v, want ErrInvalidUTF8", err)
	}
}

func TestConverterConcurrentUse(t *testing.T) {
	sharedModern := NewConverter(WithVariant(Bijoy52), WithNormalization(true), WithStrictMode(true))
	sharedClassic := NewConverter(WithVariant(SutonnyMJ), WithStrictMode(true))

	var wg sync.WaitGroup
	for g := 0; g < 24; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				u, err := sharedModern.BijoyToUnicode("MYcÖRvZš¿x evsjv‡`k miKvi")
				if err != nil || u != "গণপ্রজাতন্ত্রী বাংলাদেশ সরকার" {
					t.Errorf("concurrent modern B2U failed: (%q, %v)", u, err)
					return
				}
				b, err := sharedModern.UnicodeToBijoy("শিক্ষা মন্ত্রণালয়")
				if err != nil || b != "wkÿv gš¿Yvjq" {
					t.Errorf("concurrent modern U2B failed: (%q, %v)", b, err)
					return
				}
				bc, err := sharedClassic.UnicodeToBijoy("শিক্ষা অন্তর")
				if err != nil || bc != "wk¶v Aš—i" {
					t.Errorf("concurrent classic U2B failed: (%q, %v)", bc, err)
					return
				}
			}
		}()
	}
	wg.Wait()
}
