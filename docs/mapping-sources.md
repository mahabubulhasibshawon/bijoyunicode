# Mapping Sources, Conflicts, and Verification Checklist

This document records the provenance of mapping rules, all known conflicting or uncertain entries across reference implementations, and the verification checklist required before finalizing Phase 2 tables.

---

## 1. Provenance & Licensing Policy

- **Permissive reference sources used for cross-verification:**
  - `OpenBangla/poriborton` — **MIT License** (Copyright © 2021 OpenBangla). Used to cross-check Bijoy 2000 Unicode → Bijoy rules, *kar* width selection (`U2B_WIDE_KAR_CONSONANTS`), *reph*/*ya-phalaa* ordering, and conjunct coverage.
  - `KovaPDF/bijoy-unicode` — **MIT License** (Copyright © 2026 KovaPDF). Used to cross-check Bijoy 52 vs Bijoy 2000 differences, contextual disambiguation rules, PDF extraction aliases, and bidirectional reordering.
  - `MirazMac/BanglaString` — **MIT License** (Copyright © 2017 Miraz Mac) and `toufikforyou/banglalikhi` — **MIT License** (Copyright © 2025 SOPNO LIKHI ORG). Surveyed for edge cases and common pitfalls.
- **Excluded copyleft sources:**
  - `bahar/BijoyToUnicode` (**AGPL-3.0**) and `Mad-FOX/bijoy2unicode` (**MPL-2.0**) were audited only to identify historical bugs propagated across community converters. No tables or code are copied from them.
- All mapping tables in `bijoyunicode` are constructed cleanly from verified Unicode code points (`U+0980–U+09FF`), Windows-1252 / SutonnyMJ glyph behavior, and permissive MIT references, with each entry validated independently.

---

## 2. Verified Core Mappings Summary

- **Independent vowels:** `A`=অ, `Av`=আ, `B`=ই, `C`=ঈ, `D`=উ, `E`=ঊ, `F`=ঋ, `G`=এ, `H`=ঐ, `I`=ও, `J`=ঔ.
- **Consonants (ক–হ):** `K L M N O P Q R S T U V W X Y Z _ \` a b c d e f g h i j k l m n`.
- **Dotted & special consonants:** `o`=ড়, `p`=ঢ়, `q`=য়, `r`=ৎ, `s`=ং, `t`=ঃ, `u`=ঁ.
- **Numerals:** `0`–`9` ↔ `০`–`৯`.
- **Basic kars:** `v`=া, `w`=ি, `x`=ী, `y`/`z`/`“`/`–`/`æ`=ু, `~`/`‚`/`ƒ`=ূ, `„`/`…`=ৃ, `†`/`‡`=ে, `ˆ`/`‰`=ৈ, `Š`=ৗ, `†..v`/`‡..v`=ো, `†..Š`/`‡..Š`=ৌ.
- **Kar ligatures:** `¸`=গু, `ï`=শু, `û`=হু, `ü`=হৃ, `š‘`/`šÍ` vs `š—` (note: `‘` after `š`/`¯` = `্তু`).
- **Punctuation:** `|`=`।`.

---

## 3. Conflicting Mappings Across Implementations

Every discrepancy found during Phase 1 inspection is documented below along with the resolution for `bijoyunicode`:

| Code / Seq | Conflict Observed | Resolution in `bijoyunicode` |
|---|---|---|
| `²` (`U+00B2`) | `poriborton` & `KovaPDF` map `²` → `ক্ষ্ম`; `bahar` & `Mad-FOX` map `²` → `ক্ষ্ণ`; `banglalikhi` maps both | **Use `ক্ষ্ম`** (verified: `j²x` = `লক্ষ্মী`, `m~²` = `সূক্ষ্ম`). `ক্ষ্ণ` is `¶è` / `ÿè`. Also literal `²` after an ASCII digit (`m²` / `2²`). |
| `è` (`U+00E8`) | `KovaPDF` & `banglalikhi` map `è` → `্ণ`; `bahar` & `Mad-FOX` map `è` → `্ন`; `poriborton` uses `è` in `ক্ষ্ণ` (`¶è`), `ণ্ণ` (`Yè`) AND `ক্ন` (`Kè`), while using `œ` in `হ্ণ` (`nœ`) | **Map `è` → `্ণ` and `œ` → `্ন`** in general; document `Kè` (`ক্ন`) as a known Avro/Bijoy2000 quirk (`Kœ` vs `Kè`). |
| `ÿ` (`U+00FF`) | `KovaPDF` maps `ÿ` → `ক্ষ` (Bijoy 52); `poriborton` & `BanglaString` map `ড়্গ` → `ÿ` (Avro Bijoy 2000); `bahar`/`Mad-FOX` leave `ÿ` unmapped | **Map `ÿ` → `ক্ষ`** in `BijoyAuto` and `Bijoy52` (consistent with modern SutonnyMJ / Bangladesh Gazette). Document `ড়্গ` conflict in `SutonnyMJ` / Bijoy 2000 notes. |
| `¹` (`U+00B9`) | `bahar`/`Mad-FOX` map `¹` → `জ্ঞ` (duplicate of `Á`); `KovaPDF` maps `¹` → `গ্গ` (UNCERTAIN, from Avro); `poriborton` omits | **Treat `¹` as uncertain** (`গ্গ` vs `জ্ঞ` vs literal superscript `¹` after digits). Verify before enabling or document explicitly. |
| `æ` (`U+00E6`) | Classic (`poriborton`, `bahar`, `Mad-FOX`): `ম্ন`; Modern (`KovaPDF`): `ু` after `র`/`র-ফলা` | **Contextual decode:** `ু` after `র`, `ম্ন` otherwise. Encode per variant (`æ` for `Bijoy52`, `“` for classic `SutonnyMJ`). |
| `ø` (`U+00F8`) | Classic (`poriborton`, `bahar`, `Mad-FOX`): `স্ন`; Modern (`KovaPDF`): `্ল` | **Contextual decode:** `্ল` after consonant/hasanta, `স্ন` otherwise. Encode per variant. |
| `Í` (`U+00CD`) | Classic: `ত্ম`; Modern: `্ত` after `š`/`¯` | **Contextual decode:** `্ত` after `্`, `ত্ম` after Bangla letter. Encode per variant. |
| `Ð` (`U+00D0`) | Classic: `-`; Modern: `ণ্ড` | **Contextual decode:** `ণ্ড` after Bangla letter, `–` otherwise. Encode per variant. |
| `¤c` / `¯c` / `®c` vs `¤ú` / `¯ú` / `®ú` | `poriborton`/`bahar`/`Mad-FOX` use `c` for second-half `্প`; `KovaPDF`/`banglalikhi` use `ú` (`U+00FA`) | **Accept both `c` and `ú`** in `BijoyToUnicode` (when preceded by half-forms `¤`/`¯`/`®`); choose canonical form per variant in `UnicodeToBijoy`. |
| `o–` / `p–` vs `oz` / `pz` | `poriborton` uses `–` for `ু` under `ড়`/`ঢ়`; `KovaPDF` uses `z`; `BanglaString` uses `y` | **Accept `–`, `z`, `y`** in `BijoyToUnicode`; use `z` (modern) or `–` (classic) carefully. |
| `Ñ`, `Ò`, `Ó`, `Ô`, `Õ` | `poriborton`/`KovaPDF` preserve curly quotes (`“ ” ‘ ’`) and em-dash (`—`); `bahar`/`Mad-FOX` flatten to ASCII `"`, `'`, `-` | **Preserve typographic punctuation (`“`, `”`, `‘`, `’`, `—`)** as faithful Unicode equivalents. |
| `র‍্য` | `Mad-FOX` encodes with `ZWNJ` (`U+200C`); `poriborton` & `KovaPDF` use `ZWJ` (`U+200D`: `র + ZWJ + ্ + য`) | **Use `ZWJ` (`U+200D`)** per the Unicode Standard for Bengali *ya-phalaa* after `র`. |
| `ড়`, `ঢ়`, `য়` | `KovaPDF` defaults to NFC decomposed (`ড+়`); `poriborton`/`Mad-FOX` use precomposed `U+09DC`/`U+09DD`/`U+09DF` | **Accept both** in `UnicodeToBijoy`; default to standard precomposed or configurable via `WithNormalization` (to be finalized cleanly in Phase 5). |

---

## 4. Uncertain / Unmapped Cases

1. **`´` (`ক্ম`)**: Present in Avro/KovaPDF (`BIJOY_TO_UNICODE`), rarely attested in real SutonnyMJ documents (`K¥` is standard in modern writing).
2. **`¹` (`গ্গ`) and `º` (`গ্দ`)**: Attested in Avro's Bijoy 2000 table; rarely encountered in modern SutonnyMJ text.
3. **`$` (`৳`) and `\` (`॥`)**: Present in Avro (`A_Taka`, `A_DoubleDanda`) and `poriborton`; in mixed English/financial text `$` and `\` collide with ASCII dollar sign and backslash. Contextual handling required.
4. **Rare / Sanskrit / Assamese Bengali block code points**:
   - `ঌ` (`U+098C`), `ৄ` (`U+09C4`), `ৠ` (`U+09E0`), `ৡ` (`U+09E1`), `ৢ` (`U+09E2`), `ৣ` (`U+09E3`), `ঽ` (`U+09BD`), `ৰ` (`U+09F0`), `ৱ` (`U+09F1`), historical currency numerators (`U+09F4–U+09FB`): no standard SutonnyMJ Bijoy glyphs exist. Must be preserved unchanged in permissive mode and flagged in strict mode.

---

## 5. Mapping Verification Checklist (Gate for Phase 2)

Before any mapping table in Phase 2 is marked verified:

- [ ] **Independent vowels (11):** `অ` through `ঔ` + `অ্যা` verified in both directions.
- [ ] **Consonants (35 + 3 dotted + 4 signs):** `ক`–`হ`, `ড়`/`ঢ়`/`য়` (both precomposed and decomposed input), `ৎ`, `ং`, `ঃ`, `ঁ` verified.
- [ ] **Numerals & punctuation:** `০`–`৯`, `।`, `॥`, `৳`, curly quotes `“ ” ‘ ’`, dashes `–`/`—` verified, including ASCII preservation rules for `$`, `\`, `-`, digits.
- [ ] **All 10 vowel signs (`া`–`ৌ`) + `ৗ`:** pre-base (`ি`, `ে`, `ৈ`), post-base (`া`, `ী`), below-base (`ু`, `ূ`, `ৃ`), split (`ো`, `ৌ`), and ligatures (`গু`, `শু`, `হু`, `হৃ`, `ন্তু`, `স্তু`) verified across narrow, wide, `র`/`র-ফলা`, and `য়` bases.
- [ ] **Reph (`©`) & Phalaas (`¨`, `ª`/`Ö`/`«`, `^`/`Ÿ`/`¡`/`¦`, `¥`/`§`, `œ`, `è`, `ø`/`¬`):** verified in 2-, 3-, and 4-consonant clusters, with pre-kars, post-kars, below-kars, and trailing `¨`.
- [ ] **Conjuncts:** all atomic ligatures (`°`–`þ` + `ÿ` + `Ð`), first-half + second-half pairs, and common 3-consonant clusters verified with zero unverified guesses.
- [ ] **Variant matrix:** `BijoyAuto`, `Bijoy52`, and `SutonnyMJ` (classic) differences explicitly tested.
- [ ] **Conflicting/uncertain items:** each item in Section 3 and 4 explicitly covered by unit tests and documented behavior.
