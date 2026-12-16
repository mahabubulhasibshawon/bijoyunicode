package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/mahabubulhasibshawon/bijoyunicode"
)

func main() {
	inPath := flag.String("in", "", "path to input UTF-8 text file (required)")
	outPath := flag.String("out", "", "path to output file (optional; defaults to stdout)")
	dirFlag := flag.String("dir", "b2u", "conversion direction: b2u (bijoy-to-unicode) or u2b (unicode-to-bijoy)")
	variantFlag := flag.String("variant", "auto", "Bijoy variant: auto, bijoy52, or sutonny-mj")
	strict := flag.Bool("strict", false, "return an error on unrecognized sequences")
	normalize := flag.Bool("normalize", false, "enable Bengali Unicode normalization")
	flag.Parse()

	if *inPath == "" {
		fmt.Fprintln(os.Stderr, "usage: file-conversion -in <input.txt> [-out <output.txt>] [-dir b2u|u2b] [-variant auto|bijoy52|sutonny-mj] [-strict] [-normalize]")
		os.Exit(2)
	}

	var dir bijoyunicode.Direction
	switch *dirFlag {
	case "b2u", "bijoy-to-unicode":
		dir = bijoyunicode.BijoyToUnicodeDirection
	case "u2b", "unicode-to-bijoy":
		dir = bijoyunicode.UnicodeToBijoyDirection
	default:
		fmt.Fprintf(os.Stderr, "unsupported direction %q (expected b2u or u2b)\n", *dirFlag)
		os.Exit(2)
	}

	var variant bijoyunicode.BijoyVariant
	switch *variantFlag {
	case "auto":
		variant = bijoyunicode.BijoyAuto
	case "bijoy52":
		variant = bijoyunicode.Bijoy52
	case "sutonny-mj":
		variant = bijoyunicode.SutonnyMJ
	default:
		fmt.Fprintf(os.Stderr, "unsupported variant %q (expected auto, bijoy52, or sutonny-mj)\n", *variantFlag)
		os.Exit(2)
	}

	raw, err := os.ReadFile(*inPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read input: %v\n", err)
		os.Exit(1)
	}

	conv := bijoyunicode.NewConverter(
		bijoyunicode.WithVariant(variant),
		bijoyunicode.WithStrictMode(*strict),
		bijoyunicode.WithNormalization(*normalize),
	)

	converted, err := conv.Convert(string(raw), dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "convert: %v\n", err)
		os.Exit(1)
	}

	if *outPath == "" {
		fmt.Print(converted)
		return
	}

	if err := os.WriteFile(*outPath, []byte(converted), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write output: %v\n", err)
		os.Exit(1)
	}
}
