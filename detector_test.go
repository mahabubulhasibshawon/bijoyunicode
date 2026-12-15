package bijoyunicode

import "testing"

func TestIsUnicodeBangla(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"empty", "", false},
		{"whitespace", "   \t\n", false},
		{"ascii_english", "Hello world 123", false},
		{"bijoy_text", "Avgvi †mvbvi evsjv", false},
		{"danda_only", "। ॥", false},
		{"invalid_utf8", string([]byte{0xff, 0xfe}), false},
		{"pure_bangla", "আমার সোনার বাংলা", true},
		{"single_bangla_char", "ক", true},
		{"bangla_digits", "২০২৬", true},
		{"mixed_english_bangla", "Hello বাংলা world", true},
		{"mixed_url_bangla", "Visit https://example.com বাংলা", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsUnicodeBangla(tc.input); got != tc.want {
				t.Errorf("IsUnicodeBangla(%q) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}

func TestIsBijoy(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"empty", "", false},
		{"whitespace", "   \n\t ", false},
		{"invalid_utf8", string([]byte{'A', 'v', 0xff}), false},
		{"pure_unicode_bangla", "আমার সোনার বাংলা, আমি তোমায় ভালবাসি।", false},
		{"unicode_bangla_with_english", "আমি PDF ফাইলটি Word এ খুলেছি।", false},
		{"english_sentence", "The quick brown fox jumps over the lazy dog.", false},
		{"english_greeting", "Hello world, this is a test.", false},
		{"english_with_copyright_and_symbols", "Copyright © 2026 Example Inc. Temperature 30° and 3 × 4 = 12.", false},
		{"urls_and_emails_only", "https://example.com test.user@example.org", false},
		{"ambiguous_short_english", "word", false},
		{"ambiguous_short_stopwords", "is me am to go", false},

		// Clear Bijoy inputs (both high-byte and pure-ASCII Bijoy)
		{"bijoy_anthem", "Avgvi †mvbvi evsjv", true},
		{"bijoy_pure_ascii_sentence", "Avwg evsjvq Mvb MvB", true},
		{"bijoy_pure_ascii_short", "Avgvi bvg", true},
		{"bijoy_with_danda_and_backtick", "evsjv‡`k GKwU ¯^vaxb `ytL|", true},
		{"bijoy_with_underscore_and_hasanta", "cÖ‡qvRbxq e¨e¯’v MÖnY Kiæb| evK&", true},
		{"bijoy_mixed_with_english", "GB file wU download Kiæb", true},
		{"bijoy_mixed_with_urls", "Avgvi mvBU https://example.com Ges user@example.org|", true},
		{"bijoy_modern_ksha_nda", "wkÿv gš¿Yvjq LÐ cjøx", true},
		{"bijoy_classic_ksha_nda", "wk¶v Aš—i LÊ cj¬x", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsBijoy(tc.input); got != tc.want {
				t.Errorf("IsBijoy(%q) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}
