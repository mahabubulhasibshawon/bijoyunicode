package bijoyunicode

import (
	"strings"
	"testing"
)

const (
	benchSmallBijoy = "Avgvi †mvbvi evsjv, Avwg †Zvgvq fvjevwm|"
	benchSmallUni   = "আমার সোনার বাংলা, আমি তোমায় ভালবাসি।"

	benchParagraphBijoy = "MYcÖRvZš¿x evsjv‡`k miKvi, wkÿv gš¿Yvjq| Dchy©³ wel‡q Rvbv‡bv hv‡”Q †h, mswkøó mKj wkÿv cÖwZôv‡bi cÖavb‡`i wbw`©ó mg‡qi g‡a¨ djvdj cÖKv‡ki cÖ‡qvRbxq e¨e¯’v MÖn‡Yi Rb¨ wb‡`©kµ‡g Aby‡iva Kiv n‡jv| AvR 21‡k †deªæqvwi, AvšÍRv©wZK gvZ…fvlv w`em|"
	benchParagraphUni   = "গণপ্রজাতন্ত্রী বাংলাদেশ সরকার, শিক্ষা মন্ত্রণালয়। উপর্যুক্ত বিষয়ে জানানো যাচ্ছে যে, সংশ্লিষ্ট সকল শিক্ষা প্রতিষ্ঠানের প্রধানদের নির্দিষ্ট সময়ের মধ্যে ফলাফল প্রকাশের প্রয়োজনীয় ব্যবস্থা গ্রহণের জন্য নির্দেশক্রমে অনুরোধ করা হলো। আজ ২১শে ফেব্রুয়ারি, আন্তর্জাতিক মাতৃভাষা দিবস।"

	benchMixedBijoy = "Avgvi Go library https://example.com/docs Ges user@example.org G e¨envi Kiæb| 30° I 1½ ev 3 × 4 = 12|"
	benchMixedUni   = "আমার Go library https://example.com/docs এবং user@example.org এ ব্যবহার করুন। ৩০° ও ১½ বা ৩ × ৪ = ১২।"

	benchConjunctBijoy = "¯^vZš¿¨ †mŠ²¨ R‡jv”Q¡vm D¾¡j m¤£g AvKv•ÿv mvšÍ¡bv Aw¯ÍZ¡ w¯Œb wbw®Œq m¤úª`vq e¨‡½¨vw³ ˆewPÎ¨ KZ…©cÿ Dchy©³ we`y¨r i¨ve"
	benchConjunctUni   = "স্বাতন্ত্র্য সৌক্ষ্ম্য জলোচ্ছ্বাস উজ্জ্বল সম্ভ্রম আকাঙ্ক্ষা সান্ত্বনা অস্তিত্ব স্ক্রিন নিষ্ক্রিয় সম্প্রদায় ব্যঙ্গ্যোক্তি বৈচিত্র্য কর্তৃপক্ষ উপর্যুক্ত বিদ্যুৎ র‍্যাব"
)

var (
	benchLongBijoy = strings.Repeat(benchParagraphBijoy+"\n", 200)
	benchLongUni   = strings.Repeat(benchParagraphUni+"\n", 200)
	benchSink      string
	benchBoolSink  bool
)

func BenchmarkBijoyToUnicode(b *testing.B) {
	cases := []struct {
		name  string
		input string
	}{
		{"SmallSentence", benchSmallBijoy},
		{"LargeParagraph", benchParagraphBijoy},
		{"MixedBanglaEnglish", benchMixedBijoy},
		{"ComplexConjuncts", benchConjunctBijoy},
		{"LongDocument", benchLongBijoy},
	}

	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(tc.input)))
			var res string
			for i := 0; i < b.N; i++ {
				res = BijoyToUnicode(tc.input)
			}
			benchSink = res
		})
	}
}

func BenchmarkUnicodeToBijoy(b *testing.B) {
	cases := []struct {
		name  string
		input string
	}{
		{"SmallSentence", benchSmallUni},
		{"LargeParagraph", benchParagraphUni},
		{"MixedBanglaEnglish", benchMixedUni},
		{"ComplexConjuncts", benchConjunctUni},
		{"LongDocument", benchLongUni},
	}

	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(tc.input)))
			var res string
			for i := 0; i < b.N; i++ {
				res = UnicodeToBijoy(tc.input)
			}
			benchSink = res
		})
	}
}

func BenchmarkConcurrentConversion(b *testing.B) {
	conv := NewConverter(WithVariant(Bijoy52))

	b.Run("BijoyToUnicode", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(len(benchParagraphBijoy)))
		b.RunParallel(func(pb *testing.PB) {
			var res string
			for pb.Next() {
				res, _ = conv.BijoyToUnicode(benchParagraphBijoy)
			}
			benchSink = res
		})
	})

	b.Run("UnicodeToBijoy", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(len(benchParagraphUni)))
		b.RunParallel(func(pb *testing.PB) {
			var res string
			for pb.Next() {
				res, _ = conv.UnicodeToBijoy(benchParagraphUni)
			}
			benchSink = res
		})
	})
}

func BenchmarkDetectors(b *testing.B) {
	b.Run("IsBijoy_Paragraph", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(len(benchParagraphBijoy)))
		var res bool
		for i := 0; i < b.N; i++ {
			res = IsBijoy(benchParagraphBijoy)
		}
		benchBoolSink = res
	})

	b.Run("IsUnicodeBangla_Paragraph", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(len(benchParagraphUni)))
		var res bool
		for i := 0; i < b.N; i++ {
			res = IsUnicodeBangla(benchParagraphUni)
		}
		benchBoolSink = res
	})
}
