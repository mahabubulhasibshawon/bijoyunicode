package main

import (
	"fmt"
	"log"

	"github.com/mahabubulhasibshawon/bijoyunicode"
)

func main() {
	// Bijoy to Unicode conversion
	bijoyInput := "Avgvi †mvbvi evsjv"
	unicodeOutput := bijoyunicode.BijoyToUnicode(bijoyInput)
	fmt.Println("Bijoy -> Unicode:", unicodeOutput)

	// Unicode to Bijoy conversion
	unicodeInput := "আমার সোনার বাংলা"
	bijoyOutput := bijoyunicode.UnicodeToBijoy(unicodeInput)
	fmt.Println("Unicode -> Bijoy:", bijoyOutput)

	// Detection helpers (heuristic for Bijoy)
	fmt.Println("IsBijoy(bijoyInput):", bijoyunicode.IsBijoy(bijoyInput))
	fmt.Println("IsUnicodeBangla(unicodeInput):", bijoyunicode.IsUnicodeBangla(unicodeInput))

	// Advanced Converter with explicit variant, normalization, and strict mode
	conv := bijoyunicode.NewConverter(
		bijoyunicode.WithVariant(bijoyunicode.SutonnyMJ),
		bijoyunicode.WithNormalization(true),
		bijoyunicode.WithStrictMode(true),
	)

	classicBijoy, err := conv.UnicodeToBijoy("শিক্ষা অন্তর খণ্ড পল্লী")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Unicode -> SutonnyMJ (classic):", classicBijoy)

	decoded, err := conv.Convert(classicBijoy, bijoyunicode.BijoyToUnicodeDirection)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("SutonnyMJ -> Unicode (normalized):", decoded)
}
