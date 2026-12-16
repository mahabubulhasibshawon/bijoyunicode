# bijoyunicode

A lightweight, dependency-free Go library for converting Bengali text between legacy **Bijoy** (ANSI / SutonnyMJ / Bijoy 52 / Bijoy 2000) encoding and standard **Unicode Bengali**.

- **Zero external runtime dependencies** (Go standard library only)
- **Go 1.22+** compatible
- **Concurrency-safe** (`Converter` instances use immutable precomputed tries and lookup tables)
- **Bidirectional** conversion with visual ↔ logical reordering for *kar* signs, *reph*, *rakaar*, *phalaa*, and complex conjuncts
- **Variant-aware** (`BijoyAuto`, `Bijoy52`, `SutonnyMJ`) with optional strict validation and Bengali normalization

---

## Supported Encodings

- **Bijoy 52 (modern)** — modern SutonnyMJ glyph conventions (e.g., `ÿ` for ক্ষ, `æ` for রু, `ø` for ্ল, `Ð` for ণ্ড, `šÍ`/`¯Í` for ন্ত/স্ত).
- **SutonnyMJ / Bijoy 2000 (classic)** — legacy SutonnyMJ conventions (e.g., `¶` for ক্ষ, `“` for রু, `¬` for ্ল, `Ê` for ণ্ড, `š—`/`¯—` for ন্ত/স্ত, `Í` for ত্ম, `æ` for ম্ন, `ø` for স্ন).
- **PDF / legacy extraction artifacts** — automatically folds C1 control bytes (`U+0080–U+009F`), symbol-font PUA (`U+F020–U+F0FF`), Greek `μ` (`U+03BC` → `µ` ক্র), minus `−` (`U+2212` → `্ল`), and `@` (`্ত` after `š`/`¯`).
- **Standard Unicode Bengali** (`U+0980–U+09FF`, `।` `U+0964`, `॥` `U+0965`).

---

## Installation

```bash
go get github.com/mahabubulhasibshawon/bijoyunicode
```

---

## Quick Start

### Bijoy to Unicode

```go
package main

import (
	"fmt"

	"github.com/mahabubulhasibshawon/bijoyunicode"
)

func main() {
	input := "Avgvi †mvbvi evsjv"

	output := bijoyunicode.BijoyToUnicode(input)

	fmt.Println(output) // আমার সোনার বাংলা
}
```

### Unicode to Bijoy

```go
package main

import (
	"fmt"

	"github.com/mahabubulhasibshawon/bijoyunicode"
)

func main() {
	input := "আমার সোনার বাংলা"

	output := bijoyunicode.UnicodeToBijoy(input)

	fmt.Println(output) // Avgvi †mvbvi evsjv
}
```

### Directional Conversion with Validation

```go
out, err := bijoyunicode.Convert("Avgvi †mvbvi evsjv", bijoyunicode.BijoyToUnicodeDirection)
if err != nil {
	log.Fatal(err)
}
fmt.Println(out)
```

---

## API Reference

### Package-Level Functions

- `BijoyToUnicode(input string) string` — permissive conversion from Bijoy to Unicode Bengali.
- `UnicodeToBijoy(input string) string` — permissive conversion from Unicode Bengali to Bijoy (Bijoy 52 default).
- `Convert(input string, direction Direction) (string, error)` — validates direction and UTF-8, returning `*ConversionError` on error.
- `IsBijoy(input string) bool` — heuristic detection for legacy Bijoy text.
- `IsUnicodeBangla(input string) bool` — detects Unicode Bengali (`U+0980–U+09FF`).

### Types & Constants

- `Direction`: `BijoyToUnicodeDirection`, `UnicodeToBijoyDirection`
- `BijoyVariant`: `BijoyAuto`, `Bijoy52`, `SutonnyMJ`
- `Converter`: `NewConverter(opts ...Option) *Converter`
  - `(*Converter).BijoyToUnicode(input string) (string, error)`
  - `(*Converter).UnicodeToBijoy(input string) (string, error)`
  - `(*Converter).Convert(input string, direction Direction) (string, error)`
- `Option` functions:
  - `WithStrictMode(enabled bool)`
  - `WithNormalization(enabled bool)`
  - `WithVariant(variant BijoyVariant)`
- Sentinel errors: `ErrInvalidUTF8`, `ErrInvalidDirection`, `ErrInvalidVariant`, `ErrUnrecognizedSequence` (wrapped by `*ConversionError`).

---

## Advanced Converter Configuration

```go
conv := bijoyunicode.NewConverter(
	bijoyunicode.WithVariant(bijoyunicode.SutonnyMJ),
	bijoyunicode.WithNormalization(true),
	bijoyunicode.WithStrictMode(true),
)

bijoy, err := conv.UnicodeToBijoy("শিক্ষা অন্তর রুমাল খণ্ড পল্লী")
if err != nil {
	log.Fatal(err)
}
fmt.Println(bijoy) // wk¶v Aš—i i“gvj LÊ cj¬x
```

`Converter` instances store immutable configuration and share read-only lookup tries and tables, making a single `*Converter` safe to share across goroutines without synchronization.

### Encoding Variants

- **`BijoyAuto`** (default): accepts both Bijoy 52 and classic SutonnyMJ glyphs during `BijoyToUnicode` using neighbor-aware disambiguation (`æ`, `ø`, `Í`, `Ð`), and encodes using modern Bijoy 52 conventions in `UnicodeToBijoy`. Note that automatic mode cannot always determine which historical variant produced an ambiguous legacy input.
- **`Bijoy52`**: targets modern Bijoy 52 / Bangladesh Gazette conventions (`ÿ`, `æ`, `ø`, `Ð`, `šÍ`, `¯Í`, `Z¥`, `¤ú`/`¯ú`/`®ú`).
- **`SutonnyMJ`**: targets classic Bijoy 2000 / SutonnyMJ conventions (`¶`, `“`, `¬`, `Ê`, `š—`, `¯—`, `Í`, `æ`=`ম্ন`, `ø`=`স্ন`, `Ð`=`–`).

### Strict Mode

By default (`WithStrictMode(false)`), unknown characters, emojis, unrelated scripts, and unmapped glyphs are preserved verbatim. With `WithStrictMode(true)`:

- Invalid UTF-8 returns `*ConversionError` wrapping `ErrInvalidUTF8`.
- Unmapped Windows-1252/control characters, dangling half-forms/phalaas/pre-kars in `BijoyToUnicode`, and unmapped Bengali block code points (such as `ঌ`, `ৄ`, `ৰ`, `ৱ`) in `UnicodeToBijoy` return `*ConversionError` wrapping `ErrUnrecognizedSequence`.

```go
strictConv := bijoyunicode.NewConverter(bijoyunicode.WithStrictMode(true))
_, err := strictConv.BijoyToUnicode("Avwg €")
if errors.Is(err, bijoyunicode.ErrUnrecognizedSequence) {
	fmt.Println("invalid sequence:", err)
}
```

### Normalization

With `WithNormalization(true)`:

- `BijoyToUnicode` outputs canonical Bengali NFC sequences (`ড়`/`ঢ়`/`য়` as `ড+়`, `ঢ+়`, `য+়`), while preserving `ZWJ` in `র‍্য` and leaving non-Bengali text untouched.
- `UnicodeToBijoy` normalizes Bengali input (`ব+়` → `র`, `ে+া` → `ো`, `ে+ৗ` → `ৌ`, `ত+্+ZWJ` → `ৎ`) prior to encoding.

---

## Detection Examples

```go
fmt.Println(bijoyunicode.IsBijoy("Avgvi †mvbvi evsjv"))       // true
fmt.Println(bijoyunicode.IsBijoy("Avwg evsjvq Mvb MvB"))       // true
fmt.Println(bijoyunicode.IsBijoy("Hello world"))               // false
fmt.Println(bijoyunicode.IsUnicodeBangla("আমার সোনার বাংলা")) // true
fmt.Println(bijoyunicode.IsUnicodeBangla("Avgvi †mvbvi evsjv")) // false
```

---

## Runnable Examples

Two runnable example programs are included under [examples/](examples):

```bash
go run ./examples/basic
go run ./examples/file-conversion -in input.txt -dir b2u
```

---

## Known Limitations

- **ASCII collision in Bijoy**: Legacy Bijoy encodes Bangla letters using standard ASCII (`A–Z`, `a–z`, `0–9`, `` ` ``, `_`, `|`, `&`, `^`, `~`). While `BijoyToUnicode` preserves URLs (`http://`, `https://`, `ftp://`, `www.`) and email addresses (`local@domain.tld`), plain English words mixed inside Bijoy strings are converted as Bijoy characters by default. By contrast, `UnicodeToBijoy` preserves all English words, URLs, and emails losslessly.
- **Probabilistic `IsBijoy` detection**: Because Bijoy shares ASCII code points with English, short isolated ASCII tokens (e.g., `"am"`, `"is"`, `"word"`) cannot be classified with 100% certainty. `IsBijoy` is conservative on short ambiguous English words to avoid false positives.
- **Lossy round-trips**: Multiple legacy glyphs can decode to the same Unicode sequence (e.g., `¶` and `ÿ` → `ক্ষ`; `cieZ©x` and `cieZx©` → `পরবর্তী`), and Unicode en-dash/em-dash (`–`/`—`) both encode to `Ñ`, while `…` expands to `...`. Such inputs canonicalize on round-trip.
- **Unmapped Unicode extensions**: Rare Sanskrit/Assamese code points in the Bengali block (`ঀ`, `ঌ`, `ঽ`, `ৄ`, `ৠ`–`ৣ`, `ৰ`, `ৱ`, historical currency marks `U+09F2`, `U+09F4`–`U+09FE`) have no SutonnyMJ glyph equivalents; they are preserved verbatim in permissive mode and rejected in strict mode.

---

## Performance Benchmarks

Measured with `go test -bench=. -benchmem ./...` on `darwin/arm64` (`Apple M5`, Go 1.27.3):

| Benchmark | ns/op | Throughput | B/op | allocs/op |
|---|---|---|---|---|
| `BenchmarkBijoyToUnicode/SmallSentence` | 956.5 | 46.00 MB/s | 752 | 3 |
| `BenchmarkBijoyToUnicode/LargeParagraph` | 7369 | 42.34 MB/s | 5376 | 3 |
| `BenchmarkBijoyToUnicode/MixedBanglaEnglish` | 1778 | 59.61 MB/s | 1856 | 3 |
| `BenchmarkBijoyToUnicode/ComplexConjuncts` | 4090 | 41.32 MB/s | 3072 | 3 |
| `BenchmarkBijoyToUnicode/LongDocument` | 1436414 | 43.58 MB/s | 999425 | 3 |
| `BenchmarkUnicodeToBijoy/SmallSentence` | 457.8 | 216.27 MB/s | 528 | 2 |
| `BenchmarkUnicodeToBijoy/LargeParagraph` | 3923 | 194.24 MB/s | 3840 | 2 |
| `BenchmarkUnicodeToBijoy/MixedBanglaEnglish` | 1494 | 111.12 MB/s | 880 | 2 |
| `BenchmarkUnicodeToBijoy/ComplexConjuncts` | 2310 | 203.01 MB/s | 2528 | 2 |
| `BenchmarkUnicodeToBijoy/LongDocument` | 801391 | 190.42 MB/s | 770048 | 2 |
| `BenchmarkConcurrentConversion/BijoyToUnicode` | 2221 | 140.50 MB/s | 5376 | 3 |
| `BenchmarkConcurrentConversion/UnicodeToBijoy` | 1420 | 536.64 MB/s | 3840 | 2 |

---

## Research & Mapping Provenance

Detailed encoding analysis, reference comparisons, conflict resolutions, and mapping provenance are documented in:

- [Research Survey](docs/research.md)
- [Encoding Analysis](docs/encoding-analysis.md)
- [Mapping Sources & Conflicts](docs/mapping-sources.md)
- [Mapping Provenance](docs/mapping-provenance.md)

---

## Contributing

1. Fork the repository and create a topic branch.
2. Any mapping change must include independent verification and a regression test in `testdata/` or `*_test.go`.
3. Run quality checks before opening a pull request:
   ```bash
   gofmt -w .
   go vet ./...
   go test -race ./...
   ```

---

## License

MIT License — see [LICENSE](LICENSE).
