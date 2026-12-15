package bijoyunicode

import (
	"errors"
	"testing"
)

func TestUnicodeToBijoyBasic(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: ""},
		{name: "national_anthem", input: "আমার সোনার বাংলা", want: "Avgvi †mvbvi evsjv"},
		{name: "ami_banglay", input: "আমি বাংলায় গান গাই", want: "Avwg evsjvq Mvb MvB"},
		{name: "vowels", input: "অ আ ই ঈ উ ঊ ঋ এ ঐ ও ঔ", want: "A Av B C D E F G H I J"},
		{name: "ya_after_vowel", input: "অ্যাকাউন্ট", want: "A¨vKvD›U"},
		{name: "decomposed_nukta_and_kars", input: "ড\u09BC ঢ\u09BC য\u09BC ক\u09C7\u09BE ক\u09C7\u09D7 ত\u09CD\u200D", want: "o p q †Kv †KŠ r"},
		{name: "digits_and_danda", input: "০১২৩৪৫৬৭৮৯৳।\u0965", want: "0123456789$|\\"},
		{name: "mixed_english_urls_emails", input: "আমার file https://example.com এবং user@example.com।", want: "Avgvi file https://example.com Ges user@example.com|"},
		{name: "whitespace_and_emoji", input: "আমি\tবাংলা\n😀", want: "Avwg\tevsjv\n😀"},
		{name: "ra_ya_phalaa_zwj", input: "র\u200D্যাব", want: "i¨ve"},
		{name: "curly_quotes_and_dashes", input: "“বাংলা” ‘ভাষা’ – — …", want: "ÒevsjvÓ ÔfvlvÕ Ñ Ñ ..."},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := UnicodeToBijoy(tc.input)
			if got != tc.want {
				t.Errorf("UnicodeToBijoy(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestConvertUnicodeToBijoyErrors(t *testing.T) {
	got, err := Convert("আমার সোনার বাংলা", UnicodeToBijoyDirection)
	if err != nil {
		t.Fatalf("Convert valid input failed: %v", err)
	}
	if got != "Avgvi †mvbvi evsjv" {
		t.Fatalf("Convert = %q, want %q", got, "Avgvi †mvbvi evsjv")
	}

	invalidUTF8 := string([]byte{0xfe, 0xff})
	if _, err := Convert(invalidUTF8, UnicodeToBijoyDirection); !errors.Is(err, ErrInvalidUTF8) {
		t.Fatalf("Convert invalid UTF-8 err = %v, want ErrInvalidUTF8", err)
	}
}
