# Mapping Provenance

This document records the provenance and verification status of every mapping table defined in [mapping.go](../mapping.go).

---

## 1. Lookup Architecture

- **`bijoySeqTrie` (`runeTrie[string]`)**: Immutable prefix trie for multi-rune Bijoy sequences (`"Av"` → `"আ"`, `"i¨"` → `"র\u200D্য"`), guaranteeing longest-match-first matching in O(sequence length) time with zero intermediate allocations.
- **`bijoyASCIIFast` & `bijoyBaseMap`**: O(1) `[128]string` array for ASCII bytes `0x00–0x7F` plus read-only map for non-ASCII Windows-1252 Bijoy glyphs.
- **`bijoyContextualRules`**: Explicit neighbor-disambiguation table for dual-role glyphs (`©`, `Í`, `æ`, `ø`, `Ð`, `“`, `–`, `‚`, `ƒ`, `~`, `„`, `…`, `‘`, `’`, `—`, `”`, `•`, `&`, `÷`, `¶`, `−`, `@`).
- **`unicodeConjTrie` (`runeTrie[variantValue]`)**: Immutable prefix trie for 2-, 3-, and 4-consonant Unicode Bengali conjunct clusters, supporting longest-match-first lookup and variant-aware encoding (`Bijoy52` vs `SutonnyMJ`).

---

## 2. Table-by-Table Provenance

| Table in `mapping.go` | Scope | Provenance & Cross-Verification |
|---|---|---|
| `bijoySequences` | Multi-rune Bijoy sequences (`Av`, `i¨`) | Verified against Unicode Bengali standard (`ZWJ` for `র‍্য`), `KovaPDF/bijoy-unicode` (`BIJOY_SEQUENCES`, MIT), and `OpenBangla/poriborton` (`tests/bijoy2000.rs`, MIT). |
| `bijoyBaseMap` (Vowels, Consonants, Signs, Digits) | `A`–`J`, `K`–`q`, `r`–`u`, `0`–`9` | Standard SutonnyMJ ASCII glyph layout; cross-checked against `OpenBangla/poriborton` (`src/bijoy2000.rs`, MIT) and `KovaPDF/bijoy-unicode` (`src/engine/bijoyMap.ts`, MIT). |
| `bijoyBaseMap` (Kars & Kar ligatures) | `v`, `w`, `x`, `y`, `z`, `†`, `‡`, `ˆ`, `‰`, `Š`, `¸`, `ï`, `û`, `ü` | Verified against `OpenBangla/poriborton` and `KovaPDF/bijoy-unicode`. |
| `bijoyBaseMap` (Phalaas, Half-forms, Conjuncts) | `¨`–`«`, `¤`–`™`, `^`–`¿`, `°`–`þ`, `ÿ` | Cross-verified against `KovaPDF/bijoy-unicode` and `OpenBangla/poriborton`; conflicts resolved per [mapping-sources.md](mapping-sources.md) (`²`=`ক্ষ্ম`, `è`=`্ণ`, `ÿ`=`ক্ষ`). |
| `bijoyContextualRules` | 23 context-sensitive glyphs | Based on visual-vs-typographic disambiguation documented in [encoding-analysis.md](encoding-analysis.md) and verified against `KovaPDF/bijoy-unicode`. |
| `cp1252C1Table`, `bijoyAliases` | `U+0080–009F`, `U+F020–F0FF`, `μ`→`µ` | Standard Windows-1252 codepage mapping and PDF extraction lookalike folding (`KovaPDF/bijoy-unicode`, MIT). |
| `unicodeConjuncts` | 100+ 2-, 3-, and 4-consonant clusters | Cross-checked across `KovaPDF/bijoy-unicode` (`U2B_CONJUNCTS`) and `OpenBangla/poriborton` (`MAP`), with explicit `modern` (`Bijoy52`) / `classic` (`SutonnyMJ`) splits. |
| `wideKarConsonants`, `raGlyphSuffixes` | Kar glyph width & `র` suffix sets | Verified against `OpenBangla/poriborton` (`is_base_line_right_char`, `is_special_combination_with_r_fola`) and `KovaPDF/bijoy-unicode` (`U2B_WIDE_KAR_CONSONANTS`, `RA_GLYPHS`). |

---

## 3. Mapping Verification Checklist Progress

- [x] Independent vowels (`অ`–`ঔ` + `Av`) verified in tables and `mapping_test.go`.
- [x] Consonants (`ক`–`হ`, `ড়`/`ঢ়`/`য়`, `ৎ`, `ং`, `ঃ`, `ঁ`) verified in tables and `mapping_test.go`.
- [x] Numerals (`০`–`৯`) & punctuation (`।`, `॥`, `৳`, curly quotes, dashes) verified in tables.
- [x] All 10 kars, kar ligatures, phalaas, first-half, second-half, and atomic conjuncts mapped with variant splits (`Bijoy52` vs `SutonnyMJ`).
- [x] Conflicting items (`²`, `è`, `ÿ`, `¹`, `æ`, `ø`, `Í`, `Ð`, `¤ú`/`¤c`) documented and verified by unit tests.
- [x] Complex Bangla character processing verified across reph, rakaar, phalaas, 3-/4-character conjuncts, PDF/C1/PUA artifacts, and ambiguous sequences (`complex_test.go`).
- [ ] Independent end-to-end sample fixtures & round-trip tests (Phase 7).

---

## 4. Unsupported Combinations & Known Lossy Cases

- **Unmapped Unicode Bengali block code points** (preserved verbatim in permissive mode; rejected in strict mode):
  - `ঀ` (`U+0980`), `ঌ` (`U+098C`), `ঽ` (`U+09BD`), `ৄ` (`U+09C4`), `ৠ`–`ৣ` (`U+09E0`–`U+09E3`), Assamese `ৰ`/`ৱ` (`U+09F0`–`U+09F1`), and historical currency/symbol marks (`U+09F2`, `U+09F4`–`U+09FE`).
- **SutonnyMJ-absent rare conjuncts**:
  - Combinations with no dedicated SutonnyMJ ligature or half-form (e.g., `ণ্ঢ`, `ক্ফ`) fall back to explicit visible `&` (*hasanta*) in `UnicodeToBijoy` (`K&d`).
  - `Avro`/`poriborton` legacy quirks `Kè` (`ক্ন`), `nœ` (`হ্ণ`), and `ÿ` (`ড়্গ`) differ from standard SutonnyMJ `œ` (`্ন`), `è` (`্ণ`), and `ÿ` (`ক্ষ`).
- **Lossy round-trips**:
  - Classic vs modern aliases (`¶`/`ÿ`, `š—`/`šÍ`, `i“`/`iæ`, `cj¬x`/`cjøx`), wide/narrow kar aliases (`oz`/`o–`), and curly/straight dash collapses (`–`/`—` → `Ñ`) normalize to canonical forms during round-tripping.
