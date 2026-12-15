package bijoyunicode

import "testing"

func TestComplexVowelsAndKars(t *testing.T) {
	b2u := []struct {
		name  string
		input string
		want  string
	}{
		{"all_independent_vowels", "A Av B C D E F G H I J", "অ আ ই ঈ উ ঊ ঋ এ ঐ ও ঔ"},
		{"vowel_with_ya_phalaa", "A¨vc G¨vwmW", "অ্যাপ এ্যাসিড"},
		{"pre_base_kars_single", "wK †K ˆK †Kv †KŠ", "কি কে কৈ কো কৌ"},
		{"pre_base_kars_midword", "cvwL e‡m ˆ`wbK †Kvb †KŠkj", "পাখি বসে দৈনিক কোন কৌশল"},
		{"kar_ligatures", "¸iæ ïiæ ûKzg ü`q e¯‘ wKš‘", "গুরু শুরু হুকুম হৃদয় বস্তু কিন্তু"},
		{"narrow_vs_wide_u_kar", "Kz gy Pz by Rz Yy Uzb Sz", "কু মু চু নু জু ণু টুন ঝু"},
		{"narrow_vs_wide_uu_kar", "K~ b~ f~wg m~² iƒc", "কূ নূ ভূমি সূক্ষ্ম রূপ"},
		{"narrow_vs_wide_ri_kar", "K…wl c„w_ex g„Zz¨ b„c", "কৃষি পৃথিবী মৃত্যু নৃপ"},
		{"ra_with_u_and_uu_variants", "iæ i“ iƒ `ªæZ `ª“Z ÎæwU", "রু রু রূ দ্রুত দ্রুত ত্রুটি"},
		{"rra_with_u_variants", "o– oz p– pz", "ড়ু ড়ু ঢ়ু ঢ়ু"},
		{"chandrabindu_reordering", "Pvu` nvum †Quvqv Puv`wb", "চাঁদ হাঁস ছোঁয়া চাঁদনি"},
	}

	for _, tc := range b2u {
		t.Run("b2u/"+tc.name, func(t *testing.T) {
			got := normalizeTestNukta(BijoyToUnicode(tc.input))
			want := normalizeTestNukta(tc.want)
			if got != want {
				t.Errorf("BijoyToUnicode(%q) = %q, want %q", tc.input, got, want)
			}
		})
	}

	u2b := []struct {
		name  string
		input string
		want  string
	}{
		{"kar_ligatures", "গুরু শুরু হুকুম হৃদয় বস্তু কিন্তু", "¸iæ ïiæ ûKzg ü`q e¯‘ wKš‘"},
		{"narrow_vs_wide_u_kar", "কু মু চু নু জু ণু টুন ঝু", "Kz gy Pz by Rz Yy Uzb Sz"},
		{"wide_vs_narrow_ri_kar", "কৃষি পৃথিবী মৃত্যু হৃদয়", "K…wl c„w_ex g„Zz¨ ü`q"},
		{"split_vowels_word_start_vs_mid", "কোথাও কৌশল কোন কোনা", "†Kv_vI †KŠkj †Kvb †Kvbv"},
		{"split_vowels_mid_word", "বসে কোনো কৌতূহল", "e‡m †Kv‡bv †KŠZ~nj"},
		{"decomposed_split_vowels", "ক\u09C7\u09BE ক\u09C7\u09D7", "†Kv †KŠ"},
		{"chandrabindu_with_kar", "চাঁদ হাঁস", "Pvu` nvum"},
	}

	for _, tc := range u2b {
		t.Run("u2b/"+tc.name, func(t *testing.T) {
			got := UnicodeToBijoy(tc.input)
			if got != tc.want {
				t.Errorf("UnicodeToBijoy(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestComplexRephRakaarPhalaa(t *testing.T) {
	cases := []struct {
		name  string
		bijoy string
		uni   string
	}{
		{"reph_basic", "Kg©", "কর্ম"},
		{"reph_after_post_kar_ii", "cieZx©", "পরবর্তী"},
		{"reph_before_post_kar_ii", "cieZ©x", "পরবর্তী"},
		{"reph_after_post_kar_ri", "KZ…©cÿ", "কর্তৃপক্ষ"},
		{"reph_before_post_kar_ri", "KZ©…cÿ", "কর্তৃপক্ষ"},
		{"reph_after_post_kar_u", "Dchy©³", "উপর্যুক্ত"},
		{"reph_before_post_kar_u", "Dch©y³", "উপর্যুক্ত"},
		{"reph_after_o_kar", "A‡_v©‡cwWK", "অর্থোপেডিক"},
		{"reph_before_o_kar_aa", "A‡_©v‡cwWK", "অর্থোপেডিক"},
		{"reph_inside_pre_kar_i", "wbev©Pb", "নির্বাচন"},
		{"reph_before_pre_kar_i_cluster", "wbe©vPb", "নির্বাচন"},
		{"reph_before_trailing_ya_phalaa", "Kvh©¨", "কার্য্য"},
		{"reph_with_ant_cluster", "ch©šÍ", "পর্যন্ত"},
		{"reph_with_rakaar", "Av`ª©", "আর্দ্র"},
		{"reph_multi_syllable", "`yj©•N¨", "দুর্লঙ্ঘ্য"},
		{"rakaar_pa_ga_pha_general", "cÖ_g MÖvg d«x kªwgK ågY eªZ nª`", "প্রথম গ্রাম ফ্রী শ্রমিক ভ্রমণ ব্রত হ্রদ"},
		{"ya_phalaa_after_below_kar", "we`y¨r", "বিদ্যুৎ"},
		{"ya_phalaa_after_u_with_o_kar", "ey¨‡iv", "ব্যুরো"},
		{"ya_phalaa_after_uu_kar", "b~¨bZg", "ন্যূনতম"},
		{"ra_ya_phalaa_zwj", "i¨ve", "র\u200D্যাব"},
		{"ba_phalaa_variants", "¯^‡`k aŸsm wek¦ R¡i Z¡K", "স্বদেশ ধ্বংস বিশ্ব জ্বর ত্বক"},
		{"ma_phalaa_variants", "AvZ¥v Rb¥ ¯§iY m‡¤§jb", "আত্মা জন্ম স্মরণ সম্মেলন"},
		{"na_nna_phalaa", "cÖkœ DbœZ mœvb Aciv‡nè Zxÿè", "প্রশ্ন উন্নত স্নান অপরাহ্ণে তীক্ষ্ণ"},
		{"la_phalaa_modern", "cøveb cjøx Møvwb køvNv", "প্লাবন পল্লী গ্লানি শ্লাঘা"},
	}

	for _, tc := range cases {
		t.Run("b2u/"+tc.name, func(t *testing.T) {
			got := normalizeTestNukta(BijoyToUnicode(tc.bijoy))
			want := normalizeTestNukta(tc.uni)
			if got != want {
				t.Errorf("BijoyToUnicode(%q) = %q, want %q", tc.bijoy, got, want)
			}
		})
	}

	// Verify BijoyToUnicode preserves classic variants too while decoding
	classicCases := []struct {
		name  string
		bijoy string
		uni   string
	}{
		{"classic_la_macron_soft_hyphen_minus", "cj¬x cj\u00ADx cj−x", "পল্লী পল্লী পল্লী"},
		{"classic_sna", "†øn øvb", "স্নেহ স্নান"},
		{"classic_mna", "wbæ", "নিম্ন"},
		{"classic_tma", "AvÍv", "আত্মা"},
		{"classic_nta_sta", "Aš—i ¯—i", "অন্তর স্তর"},
		{"classic_ksha_nda", "j¶ LÊ", "লক্ষ খণ্ড"},
		{"classic_mp", "m¤c`", "সম্পদ"},
	}

	for _, tc := range classicCases {
		t.Run("b2u_classic/"+tc.name, func(t *testing.T) {
			got := normalizeTestNukta(BijoyToUnicode(tc.bijoy))
			if got != tc.uni {
				t.Errorf("BijoyToUnicode(%q) = %q, want %q", tc.bijoy, got, tc.uni)
			}
		})
	}
}

func TestThreeAndFourCharConjuncts(t *testing.T) {
	cases := []struct {
		name  string
		bijoy string
		uni   string
	}{
		{"kshmya_4char", "†mŠ²¨", "সৌক্ষ্ম্য"},
		{"ntrya_4char", "¯^vZš¿¨", "স্বাতন্ত্র্য"},
		{"trya_with_oi", "ˆewPÎ¨", "বৈচিত্র্য"},
		{"nggya_with_o", "e¨‡½¨vw³", "ব্যঙ্গ্যোক্তি"},
		{"kktra", "e³«", "বক্ত্র"},
		{"ttra", "Ë«", "ত্ত্র"},
		{"ktra", "A±ªq", "অক্ট্রয়"},
		{"spr", "¯úªnv ¯ú„nv", "স্প্রহা স্পৃহা"},
		{"spr_a", "¯úªv", "স্প্রা"},
		{"mpr", "m¤úª`vq", "সম্প্রদায়"},
		{"spl", "¯úøve", "স্প্লাব"},
		{"skr", "w¯Œb", "স্ক্রিন"},
		{"sskr", "wbw®Œq", "নিষ্ক্রিয়"},
		{"str", "gš¿x ¯¿x", "মন্ত্রী স্ত্রী"},
		{"sstr", "ivóª", "রাষ্ট্র"},
		{"ntv_stv", "mvšÍ¡bv Aw¯ÍZ¡", "সান্ত্বনা অস্তিত্ব"},
		{"cchv", "R‡jv”Q¡vm", "জলোচ্ছ্বাস"},
		{"jjv", "D¾¡j", "উজ্জ্বল"},
		{"mbhr", "m¤£g", "সম্ভ্রম"},
		{"ndv", "Ø›Ø", "দ্বন্দ্ব"},
		{"ngksh", "AvKv•ÿv", "আকাঙ্ক্ষা"},
		{"dbhr", "™£", "দ্ভ্র"},
		{"ddv", "Ï¡", "দ্দ্ব"},
		{"gdhya", "ˆe`»¨", "বৈদগ্ধ্য"},
		{"gdhr", "†`v»ªx", "দোগ্ধ্রী"},
		{"gnya", "AMœ¨v¯¿", "অগ্ন্যাস্ত্র"},
		{"grah_ya", "HKvMÖ¨", "ঐকাগ্র্য"},
		{"ngghr", "Aw•Nª", "অঙ্ঘ্রি"},
	}

	for _, tc := range cases {
		t.Run("b2u/"+tc.name, func(t *testing.T) {
			got := normalizeTestNukta(BijoyToUnicode(tc.bijoy))
			want := normalizeTestNukta(tc.uni)
			if got != want {
				t.Errorf("BijoyToUnicode(%q) = %q, want %q", tc.bijoy, got, want)
			}
		})
	}

	// Also verify UnicodeToBijoy on key 3/4-char conjuncts
	u2b := []struct {
		uni   string
		bijoy string
	}{
		{"সৌক্ষ্ম্য", "†mŠ²¨"},
		{"বৈচিত্র্য", "ˆewPÎ¨"},
		{"ব্যঙ্গ্যোক্তি", "e¨‡½¨vw³"},
		{"জলোচ্ছ্বাস", "R‡jv”Q¡vm"},
		{"উজ্জ্বল", "D¾¡j"},
		{"সম্ভ্রম", "m¤£g"},
		{"আকাঙ্ক্ষা", "AvKv•ÿv"},
		{"সান্ত্বনা", "mvšÍ¡bv"},
		{"অস্তিত্ব", "Aw¯ÍZ¡"},
		{"স্ক্রিন", "w¯Œb"},
		{"নিষ্ক্রিয়", "wbw®Œq"},
		{"সম্প্রদায়", "m¤úª`vq"},
		{"বক্ত্র", "e³«"},
	}
	for _, tc := range u2b {
		if got := UnicodeToBijoy(tc.uni); got != tc.bijoy {
			t.Errorf("UnicodeToBijoy(%q) = %q, want %q", tc.uni, got, tc.bijoy)
		}
	}
}

func TestLegacyArtifactsAndAmbiguousSequences(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"c1_control_e_kar", "\u0086K", "কে"},
		{"pua_e_kar", "\uF086K", "কে"},
		{"greek_mu_kra", "ms\u03BCvšÍ", "সংক্রান্ত"},
		{"pdf_at_for_ta", "Af¨š@ixY", "অভ্যন্তরীণ"},
		{"visible_hasanta_before_prekar", "cO&w³", "পঙ্\u200Cক্তি"},
		{"visible_hasanta_at_end", "evK&", "বাক্"},
		{"visible_hasanta_between_consonants", "AK&‡Uvei", "অক্\u200Cটোবর"},
		{"standalone_copyright", "© 2026", "© ২০২৬"},
		{"standalone_bullet_not_nga", "• 2026", "• ২০২৬"},
		{"standalone_quotes", "ÒnvÓ ÔnvÕ", "“হা” ‘হা’"},
		{"ca_before_ba_phalaa", "”¡x", "চ্বী"},
		{"malformed_dangling_prekar", "Avwg †", "আমি ে"},
		{"malformed_consecutive_prekars", "w†K", "িকে"},
		{"malformed_half_form_at_end", "š ¯", "š ¯"},
		{"unsupported_sanskrit_assamese_preserved", "ঌ ৄ ৠ ৡ ৰ ৱ ঽ ঀ", "ঌ ৄ ৠ ৡ ৰ ৱ ঽ ঀ"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := normalizeTestNukta(BijoyToUnicode(tc.input))
			want := normalizeTestNukta(tc.want)
			if got != want {
				t.Errorf("BijoyToUnicode(%q) = %q, want %q", tc.input, got, want)
			}
		})
	}

	// Unicode -> Bijoy preserves unsupported Sanskrit/Assamese & extra kars safely without panic
	u2bSafe := []struct {
		input string
		want  string
	}{
		{"ঌ ৄ ৠ ৡ ৰ ৱ", "ঌ ৄ ৠ ৡ ৰ ৱ"},
		{"কাি", "Kvw"},
		{"অক্\u200Cটোবর", "AK&‡Uvei"},
		{"ক্ + ষ = ক্ষ", "K& + l = ÿ"},
	}
	for _, tc := range u2bSafe {
		if got := UnicodeToBijoy(tc.input); got != tc.want {
			t.Errorf("UnicodeToBijoy(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func normalizeTestNukta(s string) string {
	var out []rune
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		if i+1 < len(rs) && rs[i+1] == runeNukta {
			switch rs[i] {
			case runeDda:
				out = append(out, runeRra)
				i++
				continue
			case runeDdha:
				out = append(out, runeRrha)
				i++
				continue
			case runeYa:
				out = append(out, runeYya)
				i++
				continue
			}
		}
		out = append(out, rs[i])
	}
	return string(out)
}
