# Bijoy–Unicode Conversion Research

This document summarizes Phase 1 research into open-source Bijoy (ANSI / SutonnyMJ) ↔ Unicode Bengali implementations, their licenses, algorithms, limitations, and the recommended architecture for `bijoyunicode`.

---

## 1. Go Ecosystem Survey

No dedicated, actively maintained open-source Go library for bidirectional Bijoy ↔ Unicode Bengali conversion was identified during this survey. Existing Go Bangla libraries (such as `mhshajib/avro-phonetic-go`) target Avro phonetic transliteration rather than legacy Bijoy ANSI glyph decoding/encoding.

---

## 2. Reference Implementations Inspected

Six open-source repositories across Rust, TypeScript/JavaScript, Python, and PHP were cloned and inspected directly.

| Repository | Language | License | Direction | Mapping Lineage |
|---|---|---|---|---|
| `OpenBangla/poriborton` | Rust | MIT | Unicode → Bijoy 2000 only | Avro Keyboard (`clsUnicodeToBijoy2000`), `bondhon`, Bangla Wikibooks |
| `KovaPDF/bijoy-unicode` | TypeScript / JS / Python | MIT | Bidirectional (Bijoy 52 + 2000) | Empirical verification on Bangladesh Gazette / NBR PDFs + Avro Bijoy 2000 |
| `Mad-FOX/bijoy2unicode` | Python 3 | MPL-2.0 | Bidirectional (Bijoy 2000) | Port of `bahar/BijoyToUnicode` + reverse map |
| `toufikforyou/banglalikhi` | TypeScript / JS | MIT | Bidirectional (prototype) | Community Bijoy 2000 tables |
| `MirazMac/BanglaString` | PHP | MIT | Bidirectional (Bijoy Classic) | Community tables + Avro rules |
| `bahar/BijoyToUnicode` | PHP | AGPL-3.0 | Bijoy → Unicode | Abdullah Ibne Alam / Shohag (`repulsivecoder.com`, 2009) |

> **License policy:** `bahar/BijoyToUnicode` (AGPL-3.0) and `Mad-FOX/bijoy2unicode` (MPL-2.0) were inspected solely to audit historical lineage and document mapping bugs/conflicts. No code or tables are copied from copyleft repositories.

---

## 3. Detailed Implementation Analysis

### 3.1 `OpenBangla/poriborton` (Rust, MIT)
- **Files inspected:** `Cargo.toml`, `README.md`, `src/bijoy2000.rs`, `src/chars.rs`, `src/utility.rs`, `tests/bijoy2000.rs`.
- **Mapping source:** Acknowledges Avro Keyboard (`mugli/Avro-Keyboard`) and `banglakit/bondhon`. Uses `phf::Map` for base letters, digits, curly quotes, and 190+ conjuncts.
- **Algorithm:** Single-pass rune/character scanner with a syllable cluster buffer (`buffer`) and `encountered_hasanta` state.
  - Handles `ো`/`ৌ` split kars and front-facing kars (`ি`, `ে`, `ৈ`) by checking `is_front_facing` on preceding text.
  - `convert_buffer` strips leading `র্` (`reph`), strips `র + ZWJ` before `্য` (`র‍্য`), strips trailing `্য` (*ya-phalaa*) and trailing `্` (*hasanta*), looks up the core consonant/conjunct in `MAP`, then appends `¨`, `©`, `&` in Bijoy visual order.
  - Contextual `replace_kar` selects between `y`/`z`/`“`/`–` (`ু`), `~`/`‚`/`ƒ` (`ূ`), and `„`/`…` (`ৃ`) using baseline-width consonant sets (`is_base_line_right_char`) and special *ra-phalaa* / *la-phalaa* combinations.
- **Limitations:**
  - Supports **Unicode → Bijoy 2000 only** (no Bijoy → Unicode decoder).
  - Classic Bijoy 2000 only (no Bijoy 52 codes `ÿ`, `æ`, `ø`, `Ð`, `Í`).
  - `replace_kar` panics on unsupported kars such as `ৄ` (`U+09C4`).
  - Maps `ড়্গ` → `ÿ` (legacy Avro artifact; `ÿ` is `ক্ষ` in Bijoy 52).

### 3.2 `KovaPDF/bijoy-unicode` (TypeScript/JS & Python, MIT)
- **Files inspected:** `LICENSE`, `README.md`, `src/engine/bijoy.ts`, `src/engine/bijoyMap.ts`, `test/vectors.json`.
- **Mapping source:** Combines classic Bijoy 2000 (Avro) codes with modern Bijoy 52 / SutonnyMJ codes attested in Bangladesh Gazette (2014–2015) and NBR PDF text layers.
- **Algorithm:**
  - **Bijoy → Unicode:** Four-stage linear-time pipeline over UTF-16 code units:
    1. Optional English token protection (`keepEnglish`).
    2. Input folding (`U+0080–U+009F` C1 controls → cp1252, `U+F020–U+F0FF` PUA → cp1252, `μ` `U+03BC` → `µ`).
    3. Contextual mapping (`mapBijoy`) resolving ambiguous codes (`©`, `Í`, `æ`, `ø`, `Ð`, `“`, `–`, `‚`, `ƒ`, `~`, `„`, `…`, `‘`, `’`, `—`, `”`, `•`, `&`, `×`, `÷`, `°`, `±`, `²`, `³`, `¼`, `½`, `¾`, `¶`, `−`, `@`) based on adjacent atoms and whitespace/digits.
    4. Visual-to-logical reordering (`reorder`): shifts pre-base kars past the full cluster, merges `ে+া` → `ো` and `ে+ৗ` → `ৌ`, relocates `©` (`র্`) to the front of the syllable cluster, moves `ু`/`ূ`/`ৃ` after trailing `্য` (`we`y¨r` → `বিদ্যুৎ`), and places `ঁ` after post-kars.
  - **Unicode → Bijoy:** Folds nukta combinations and `ে+া`/`ে+ৗ`/`ত্‍`, segments consonant syllables, decomposes clusters via longest-match `U2B_CONJUNCTS` (up to 4 consonants) + `U2B_FIRST_HALF` + `U2B_SECOND_HALF` fallback, and supports both `'modern'` (Bijoy 52) and `'classic'` (Bijoy 2000) output flavours.
- **Limitations:**
  - Default `nukta` output decomposes `ড়`/`ঢ়`/`য়` to base + nukta (`U+09A1 U+09BC`, etc.), which is Unicode NFC-canonical, whereas some consumers expect precomposed `U+09DC`/`U+09DD`/`U+09DF` unless configured.
  - Marks `´` (`ক্ম`), `¹` (`গ্গ`), `º` (`গ্দ`), `$` (`৳`) as uncertain in real-world corpus data.
  - `keepEnglish` relies on a large embedded English dictionary (heuristic, non-deterministic for short ambiguous ASCII tokens).

### 3.3 `Mad-FOX/bijoy2unicode` (Python 3, MPL-2.0)
- **Files inspected:** `LICENSE.txt`, `bijoy2unicode/converter.py`.
- **Mapping source:** Direct Python port of `bahar/BijoyToUnicode` (`preConversionMap`, `conversionMap`, `postConversionMap`, `reArrangeUnicodeConvertedText`), plus `convertUnicodeToBijoy` using `main_char` and `reArranceUnicodeTextForASCI`.
- **Algorithm:** Applies `doCharMap` (repeated `str.replace` over dictionary entries), followed by an index-by-index character-shifting loop using substring slicing.
- **Limitations:**
  - Repeated `str.replace` and `while` loops calling `mb_strlen` with string concatenation have quadratic worst-case behavior and order-dependent bugs.
  - Propagates known mapping errors from `bahar`: `²` → `ক্ষ্ণ` (should be `ক্ষ্ম`), `è` → `্ন` (should be `্ণ`), `¹` → `জ্ঞ` (duplicate of `Á`).
  - Only supports Bijoy 2000 classic codes (`ÿ` unmapped; `æ` always `ম্ন`; `ø` always `স্ন`; `Í` always `ত্ম`; `Ð` always `-`).
  - Reverse table uses `র‌্য` (`U+200C` ZWNJ) instead of `র‍্য` (`U+200D` ZWJ).

### 3.4 `toufikforyou/banglalikhi` (TypeScript, MIT)
- **Files inspected:** `LICENSE`, `src/bijoy2unicode/index.ts`, `src/unicode2bijoy/index.ts`, `src/common/bangladeshi-joined-alphabets.ts`, `src/common/bangladeshi-vowel-sign-alphabets.ts`, `src/common/mapping/re-arrangement-map.ts`.
- **Limitations:** Severe implementation defects found during inspection:
  - `re-arrangement-map.ts` maps `‡Z` → `ো` and `‡Y` → `ৌ` (confusing `ত`/`ণ` with `া`/`ৗ`).
  - Loops in `bijoyConverter`/`unicodeConverter` do not increment `i` when an input character has no match (risk of infinite loop on ASCII/English/punctuation) and iterate all mappings without breaking on match.
  - `bangladeshi-joined-alphabets.ts` maps `²` twice (`ক্ষ্ণ` at line 4 and `ক্ষ্ম` at line 71).

### 3.5 `MirazMac/BanglaString` (PHP, MIT)
- **Files inspected:** `LICENSE`, `src/Translator/BijoyToAvro/CharacterMap.php`, `src/Translator/BijoyToAvro/Translator.php`, `src/Translator/AvroToBijoy/KeyMapping.php`, `src/Translator/AvroToBijoy/Translator.php`.
- **Algorithm:** Sequential `str_replace` over sorted multi-character arrays plus regex callbacks (`preg_replace_callback`) for pre-kar/post-kar swapping.
- **Limitations:**
  - `str_replace` over multi-character sequences without single-pass longest-match scanning is fragile to cascading replacements.
  - Contains mapping defects: `š‘` → `ন্ত` (drops `ু`), `~p` → `ঢ়` (prepends `ূ`), `iªy` → `রু` (instead of `i“`/`iæ`), and several missing contextual disambiguations.

### 3.6 `bahar/BijoyToUnicode` (PHP, AGPL-3.0)
- **Files inspected:** `bijoy2unicode.php` (header and mapping structure).
- **Notes:** Historically influential PHP implementation crediting Abdullah Ibne Alam / Shohag (2009). Originated the `preConversionMap` / `conversionMap` / `reArrangeUnicodeConvertedText` / `postConversionMap` pattern and the `²` → `ক্ষ্ণ`, `è` → `্ন`, `¹` → `জ্ঞ` bugs later copied across many PHP/JS/Python forks. Excluded as a code/table source due to AGPL-3.0.

---

## 4. Recommended Conversion Strategy for `bijoyunicode`

1. **Zero-dependency, immutable lookup design:**
   - Precompute immutable sequence tables / prefix tries or compact lookup arrays at package initialization so `Converter` instances are completely concurrency-safe with zero locks.
   - Avoid regexes for character-by-character conversion and avoid repeated full-string `strings.Replace` loops.

2. **Bijoy → Unicode (Two-stage linear pass):**
   - **Stage 1 (Longest-match & contextual tokenization):** Scan UTF-8 runes left-to-right. Match multi-rune Bijoy sequences (`Av` → `আ`, `i¨` → `র‍্য`) first, then single-code entries with contextual disambiguation (resolving Bijoy 52 vs Bijoy 2000 dual-use glyphs `æ`, `ø`, `Í`, `Ð`, `©`, `”`, `•`, `‘`, `’`, `—`, `&`, `×`, `÷`, digit symbols, and second-half/first-half forms). Optional input folding for C1/PUA PDF artifacts under normalization/variant options.
   - **Stage 2 (Visual → Logical reordering):** Shift pre-base kars (`ি`, `ে`, `ৈ`) after the complete consonant cluster (including *phalaas* and ZWNJ-hasanta), merge split vowels (`ে + া` → `ো`, `ে + ৗ` → `ৌ`), move *reph* (`©`) to the start of the syllable cluster (`র্`), move below-base kars (`ু`, `ূ`, `ৃ`) after trailing *ya-phalaa*, and place `ঁ` after post-base kars.
   - **Unknown handling:** Preserve unknown/non-Bangla characters verbatim in default permissive mode; return structured errors in strict mode or on invalid UTF-8.

3. **Unicode → Bijoy (Syllable parser + variant-aware encoder):**
   - Segment Bangla syllables `[র্]? cluster [kar]? [ংঃঁ]* [্]?` (handling `র‍্য` with ZWJ vs `র্` reph, and `ত্‍` → `ৎ`).
   - Encode consonant clusters using longest-match conjunct ligatures (2–4 consonants), falling back to first-half + second-half glyph composition, and visible `&` (*hasanta*) only when no glyph pair exists.
   - Emit Bijoy visual order `[pre-kar] cluster [post-kar/below-kar] [©] [ংঃঁ] [&]` (handling `©` and below-base kars before trailing `¨` where required).
   - Parameterize variant output for `Bijoy52` (default for `BijoyAuto`/`Bijoy52`: `ÿ`, `æ`, `ø`, `Ð`, `šÍ`, `¯Í`, `Z¥`, `¤ú`/`¯ú`/`®ú` or variant-configured) vs `SutonnyMJ` (classic Bijoy 2000 compatibility: `¶`, `“`, `¬`, `Ê`, `š—`, `¯—`, `Í`).

4. **Mixed text & detection:**
   - Preserve ASCII whitespace, URLs, emails, English words, and unrelated Unicode scripts safely.
   - Implement `IsBijoy` and `IsUnicodeBangla` with explicit recognition that plain Bijoy ASCII tokens overlap with English letters, so detection is heuristic rather than 100% deterministic.
