package bijoyunicode

import (
	"errors"
	"testing"
)

func TestBijoyToUnicodeBasic(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: ""},
		{name: "national_anthem", input: "Avgvi †mvbvi evsjv", want: "আমার সোনার বাংলা"},
		{name: "ami_banglay", input: "Avwg evsjvq Mvb MvB", want: "আমি বাংলা\u09DF গান গাই"},
		{name: "vowels", input: "A Av B C D E F G H I J", want: "অ আ ই ঈ উ ঊ ঋ এ ঐ ও ঔ"},
		{name: "ya_after_vowel", input: "A¨vKvD›U", want: "অ্যাকাউন্ট"},
		{name: "digits", input: "0123456789", want: "০১২৩৪৫৬৭৮৯"},
		{name: "danda_double_danda", input: "evsjv Avgvi fvlv|", want: "বাংলা আমার ভাষা।"},
		{name: "whitespace_preserved", input: "Avgvi\t†mvbvi\n\nevsjv  ", want: "আমার\tসোনার\n\nবাংলা  "},
		{name: "urls_and_emails_preserved", input: "Avgvi mvBU https://example.com/path?a=1 Ges test.user@example.org|", want: "আমার সাইট https://example.com/path?a=1 এবং test.user@example.org।"},
		{name: "unrelated_scripts_preserved", input: "Avwg 😀 বাংলা مرحبا", want: "আমি 😀 বাংলা مرحبا"},
		{name: "math_and_symbols", input: "30° 1½ 3 × 4 10 ÷ 2", want: "৩০° ১½ ৩ × ৪ ১০ ÷ ২"},
		{name: "ra_ya_phalaa_zwj", input: "i¨ve", want: "র\u200D্যাব"},
		{name: "unknown_chars_preserved", input: "Avwg ~ # @ %", want: "আমি ~ # @ %"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := BijoyToUnicode(tc.input)
			if got != tc.want {
				t.Errorf("BijoyToUnicode(%q) = %q (% X), want %q (% X)", tc.input, got, []rune(got), tc.want, []rune(tc.want))
			}
		})
	}
}

func TestConvertBijoyToUnicodeErrors(t *testing.T) {
	got, err := Convert("Avgvi †mvbvi evsjv", BijoyToUnicodeDirection)
	if err != nil {
		t.Fatalf("Convert valid input failed: %v", err)
	}
	if got != "আমার সোনার বাংলা" {
		t.Fatalf("Convert = %q, want %q", got, "আমার সোনার বাংলা")
	}

	if _, err := Convert("abc", Direction(42)); !errors.Is(err, ErrInvalidDirection) {
		t.Fatalf("Convert invalid direction err = %v, want ErrInvalidDirection", err)
	}

	invalidUTF8 := string([]byte{'A', 'v', 0xff, 'g'})
	if _, err := Convert(invalidUTF8, BijoyToUnicodeDirection); !errors.Is(err, ErrInvalidUTF8) {
		t.Fatalf("Convert invalid UTF-8 err = %v, want ErrInvalidUTF8", err)
	}
}
