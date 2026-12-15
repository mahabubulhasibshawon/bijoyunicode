# Bijoy & Unicode Bengali Encoding Analysis

This document details the structural differences between legacy Bijoy ANSI glyph encoding (SutonnyMJ / Bijoy 2000 / Bijoy 52) and Unicode Bengali (`U+0980–U+09FF`), covering every orthographic category and encoding variant.

---

## 1. Fundamental Encoding Model

### 1.1 Bijoy (Visual Glyph Encoding)
- Bijoy is **not** a logical character encoding; it is a **font-dependent glyph encoding** designed for 8-bit Windows-1252 fonts such as **SutonnyMJ**.
- Bytes `0x20–0x7E` map Bangla letters, kars, digits, and signs onto ASCII code points (`A`=`অ`, `v`=`া`, `K`=`ক`, `|`=`।`, `&`=`্`).
- Bytes `0x80–0xFF` map conjunct ligatures, half-forms, and alternate glyphs onto Windows-1252 characters (`0x86` → `†` `U+2020`, `0x87` → `‡` `U+2021`, `0xA9` → `©` `U+00A9`, `0xFF` → `ÿ` `U+00FF`, etc.).
- When copied into UTF-8 environments, those bytes appear as their corresponding Unicode Latin/punctuation characters (`"Avgvi †mvbvi evsjv"` for `"আমার সোনার বাংলা"`).
- Glyphs are stored in **visual left-to-right order**, not phonetic/logical order.

### 1.2 Unicode Bengali (Logical Encoding)
- Uses block `U+0980–U+09FF` plus Indic danda `U+0964` (`।`) and double danda `U+0965` (`॥`), and formatters `ZWJ` (`U+200D`) / `ZWNJ` (`U+200C`).
- Characters are stored in **logical/phonetic order**: `[Reph (র্)] + Consonant Cluster + [Dependent Vowel Sign] + [Modifier Signs (ং/ঃ/ঁ)]`.
- OpenType shaping engines (HarfBuzz, CoreText, DirectWrite) compute visual positioning dynamically.

### 1.3 PDF / Legacy Copy-Paste Artifacts
Real-world Bijoy text extracted from PDFs or mis-decoded Latin-1 streams can contain:
- **C1 control characters (`U+0080–U+009F`)**: when raw Windows-1252 bytes were decoded as ISO-8859-1 (e.g., `0x86` `U+0086` instead of `†` `U+2020`).
- **Private Use Area (`U+F020–U+F0FF`)**: symbol-font PDF text layers shifting byte `XX` to `U+F0XX`.
- **Visual Unicode lookalikes**: Greek `μ` (`U+03BC`) for `µ` (`U+00B5`, `ক্র`); mathematical minus `−` (`U+2212`) for `্ল`; `@` seen occasionally in PDFs for `্ত` after `š`/`¯`.

---

## 2. Orthographic Categories & Mapping Mechanics

### 2.1 Independent Vowels (স্বরবর্ণ)
- `অ`=`A`, `আ`=`Av` (two-code sequence `অ` + `া`), `ই`=`B`, `ঈ`=`C`, `উ`=`D`, `ঊ`=`E`, `ঋ`=`F`, `এ`=`G`, `ঐ`=`H`, `ও`=`I`, `ঔ`=`J`.
- **Special vowel + phalaa sequence:** `অ্যা` is written `A¨v` (`অ` + `্য` + `া`, e.g., `অধ্যায়` = `Aa¨vq`, `অ্যাকাউন্ট` = `A¨vKvD›U`).

### 2.2 Consonants (ব্যঞ্জনবর্ণ) & Signs
- Standard 35 consonants map 1-to-1 onto ASCII (`K`..`n`):
  `K`=ক, `L`=খ, `M`=গ, `N`=ঘ, `O`=ঙ, `P`=চ, `Q`=ছ, `R`=জ, `S`=ঝ, `T`=ঞ, `U`=ট, `V`=ঠ, `W`=ড, `X`=ঢ, `Y`=ণ, `Z`=ত, `_`=থ, `` ` ``=দ, `a`=ধ, `b`=ন, `c`=প, `d`=ফ, `e`=ব, `f`=ভ, `g`=ম, `h`=য, `i`=র, `j`=ল, `k`=শ, `l`=ষ, `m`=স, `n`=হ.
- Dotted consonants: `o`=`ড়`, `p`=`ঢ়`, `q`=`য়`.
- Signs: `r`=`ৎ` (also `ত্‍` in some Unicode inputs), `s`=`ং`, `t`=`ঃ`, `u`=`ঁ`.
- **Typography quirk:** Bijoy typists frequently type `t` (`ঃ`) between spaces or after digits as a colon (`welq t` or `১ঃ` = `১:`).

### 2.3 Dependent Vowel Signs (কার / Kar)
Bijoy uses multiple glyph variants per vowel sign depending on word position and the width/shape of the host consonant:

| Vowel Sign | Bijoy Code(s) | Visual Position & Rules |
|---|---|---|
| `া` | `v` | Post-base |
| `ি` | `w` | Pre-base (stored **before** consonant cluster; moved **after** cluster in Unicode) |
| `ী` | `x` | Post-base |
| `ু` | `y`, `z`, `“`, `–`, `æ` | `y` under wide consonants (`খ গ ঘ ণ থ দ ধ ন প ব ম য র ল শ ষ স হ য়`); `z` under narrow consonants (`ক চ ছ জ ট ঠ ড ঢ ত ফ ভ ড় ঢ়`, and `ষ্ণু`/`ক্ষু`); `“` (classic) / `æ` (modern) after `র` / `র-ফলা`; `–` in Avro/classic after `ড়`/`ঢ়` |
| `ূ` | `~`, `‚`, `ƒ` | `~` under wide consonants (and default modern); `‚` in classic under narrow consonants; `ƒ` after `র` / `র-ফলা` |
| `ৃ` | `„`, `…` | `„` under wide consonants; `…` under narrow consonants |
| `ে` | `†`, `‡` | Pre-base (`†` at word start / after opening punctuation; `‡` mid-word) |
| `ৈ` | `ˆ`, `‰` | Pre-base (`ˆ` at word start; `‰` mid-word) |
| `ো` | `†..v`, `‡..v` | Split vowel: `†`/`‡` before cluster + `v` after cluster |
| `ৌ` | `†..Š`, `‡..Š` | Split vowel: `†`/`‡` before cluster + `Š` (`ৗ`) after cluster |

**Kar ligatures** (single glyph encoding consonant + vowel sign):
- `¸` = `গু`, `ï` = `শু`, `û` = `হু`, `ü` = `হৃ`, `‘` = `্তু` (after `š`/`¯`, e.g. `š‘` = `ন্তু`, `¯‘` = `স্তু`).

### 2.4 Hasanta (হসন্ত / `্`)
- Visible *hasanta* is `&`.
- In Bijoy → Unicode, `&` after a consonant maps to `্` (`U+09CD`), and when followed immediately by another consonant code it inserts `ZWNJ` (`্‌`) so the explicit *hasanta* is preserved rather than forming a conjunct (e.g., `M&Y` → `গ্‌ণ`, `O&³` → `ঙ্‌ক্ত`).
- When a half-form glyph (which already carries `্`) is followed by a second-half glyph (which also carries `্`), the duplicate `্` must be collapsed (`্্` → `্`).

### 2.5 Reph (রেফ / `র্`)
- **Logical Unicode:** `র` (`U+09B0`) + `্` (`U+09CD`) placed **before** the consonant cluster (`কর্ম` = `ক + র্` logically `র + ্ + ক + ম`? Wait: logically `ক + র + ্ + ম` = `কর্ম`! Specifically: `র্` precedes the consonant(s) it sits on: `কর্ম` = `ক` + `র` + `্` + `ম`).
- **Visual Bijoy (`©`):** Typed and stored **after** the consonant cluster, and in real-world Bijoy documents exhibits three positional patterns:
  1. Immediately after the cluster: `Kg©` → `কর্ম`, `wbe©vPb` → `নির্বাচন`.
  2. After post-base kars (`া`, `ী`, `ু`, `ূ`, `ৃ`) — common in Bijoy 52 / Gazette texts: `KZ…©` → `কর্তৃ`, `cieZx©` → `পরবর্তী`, `A‡_v©‡cwWK` → `অর্থোপেডিক`, `Dchy©³` → `উপর্যুক্ত`, `Kg©KZv©` → `কর্মকর্তা`.
  3. Before a trailing *ya-phalaa* (`¨`): `Kvh©¨` → `কার্য্য`, `ch©šÍ` → `পর্যন্ত` (and `ৈ` + cluster + `©` + `্য`, e.g., `‰` + cluster + `©¨`).
- During Bijoy → Unicode conversion, `©` must insert `র্` at the **start** of the current syllable cluster (before any pre-kar that was moved after the cluster, or right before the cluster start).

### 2.6 Rakaar / Ra-phalaa (র-ফলা / `্র`)
- General second-half glyph: `ª` (e.g., `Kª`? No, `ক্র` is ligature `µ`, `দ্র` = `` `ª ``, `ব্র` = `eª`, `শ্র` = `kª`, `ট্র` = `Uª`).
- Position-specific variants:
  - `Ö` after full `প` (`cÖ` = `প্র`) and full `গ` (`MÖ` = `গ্র`).
  - `«` after `ফ` (`d«` = `ফ্র`) and ligatures `ক্ত` (`³«` = `ক্ত্র`), `ত্ত` (`Ë«` = `ত্ত্র`).
- Integrated *ra-phalaa* ligatures: `µ` (`ক্র`), `Î` (`ত্র`), `å` (`ভ্র`), `Œ` (`্ক্র`), `¿` (`্ত্র`), `£` (`্ভ্র`).

### 2.7 Other Phalaas (ফলা)
- **Ya-phalaa (`্য` = `¨`):**
  - Can follow consonants, clusters, independent vowels (`A¨v` = `অ্যা`), or `র + ZWJ` (`i¨` = `র‍্য`, e.g., `i¨ve` = `র‍্যাব` using `U+200D` so it does not collapse into *reph*).
  - **Crucial ordering quirk:** Bijoy types below-base kars (`ু`, `ূ`, `ৃ`) **before** `¨` (e.g., `we`y¨r` = `বিদ্যুৎ`, `ey¨‡iv` = `ব্যুরো`, `Bmy¨` = `ইস্যু`). In Unicode, `¨` (`্য`) belongs to the consonant cluster *before* the kar (`দ + ্ + য + ু`).
- **Ba-phalaa (`্ব`):** `^` (after `স ষ ম ন দ ণ` & half forms), `Ÿ` (after `ধ ব হ`), `¦` (after `শ গ প ল`), `¡` (general).
- **Ma-phalaa (`্ম`):** `§` (after half-forms `¤ ¯ ®`), `¥` (after full consonants).
- **Na-phalaa / Nna-phalaa:** `œ` (`্ন`), `è` (`্ণ`).
- **La-phalaa (`্ল`):** `ø` (modern), `¬` / `\u00AD` (classic), `−` (PDF alias).

### 2.8 Multi-Consonant Conjuncts (যুক্তাক্ষর)
SutonnyMJ represents conjuncts via:
1. **Atomic ligatures** (e.g., `°`=`ক্ক`, `±`=`ক্ট`, `²`=`ক্ষ্ম`, `³`=`ক্ত`, `µ`=`ক্র`, `¶`/`ÿ`=`ক্ষ`, `Á`=`জ্ঞ`, `Î`=`ত্র`, `×`=`দ্ধ`, `Ø`=`দ্ব`, `Ù`=`দ্ম`, `ò`=`ষ্ণ`, `ó`=`ষ্ট`, `ô`=`ষ্ঠ`, `÷`=`স্ট`, `ý`=`হ্ন`, `þ`=`হ্ম`).
2. **First-half + Second-half pairs** (e.g., `¯` স্ + `‹` ্ক = `স্ক`; `¤` ম্ + `ú`/`c` প = `ম্প`; `š` ন্ + `Í`/`—` ত = `ন্ত`; `•` ঙ্ + `N` ঘ = `ঙ্ঘ`; `”` চ্ + `Q` ছ = `চ্ছ`).
3. **3- and 4-consonant clusters** combining ligatures/half-forms + phalaas (`ন্ত্র্য` = `š—¨©` or `šÍ¨©`, `ক্ষ্ম্য` = `²¨`, `স্প্র` = `¯cÖ` or `¯úÖ`, `ঙ্ক্ষ` = `•¶` or `•ÿ`, `চ্ছ্ব` = `”Q¡`, `জ্জ্ব` = `¾¡`, `ম্ভ্র` = `¤£`).

---

## 3. Variant Differences: Bijoy 2000 (Classic) vs Bijoy 52 (Modern)

| Code | Unicode | Bijoy 2000 (Classic / Avro) | Bijoy 52 (Modern / Gazette) | Disambiguation Rule (Decode) |
|---|---|---|---|---|
| `ÿ` | `U+00FF` | Unused / `ড়্গ` (Avro only) | `ক্ষ` (primary modern form) | Map `ÿ` → `ক্ষ` (classic `¶` also → `ক্ষ`) |
| `¶` | `U+00B6` | `ক্ষ` (primary classic form) | Rarely used (or pilcrow standalone) | Pilcrow `¶` if surrounded by spaces; else `ক্ষ` |
| `æ` | `U+00E6` | `ম্ন` (`wbæ` = `নিম্ন`) | `ু` after `র`/`র-ফলা` (`iæ` = `রু`) | `ু` if preceded by `র`; else `ম্ন` |
| `ø` | `U+00F8` | `স্ন` (`†øn` = `স্নেহ`) | `্ল` (`jø` = `ল্ল`, `kø` = `শ্ল`) | `্ল` if preceded by consonant/hasanta; else `স্ন` |
| `Í` | `U+00CD` | `ত্ম` (`AvÍv` = `আত্মা`) | `্ত` after `š`/`¯` (`šÍ` = `ন্ত`) | `্ত` if preceded by `্`; `ত্ম` after Bangla letter; else literal |
| `Ð` | `U+00D0` | `-` (dash) | `ণ্ড` (`LÐ` = `খণ্ড`) | `ণ্ড` if preceded by Bangla letter; else `–` |
| `—` | `U+2014` | `্ত` after `š`/`¯` | Literal em-dash `—` | `্ত` if preceded by `্`; else `—` |
| `“` | `U+201C` | `ু` after `র` (`i“` = `রু`) | Literal opening quote `“` | `ু` if preceded by consonant; else `“` |
| `Ê` | `U+00CA` | `ণ্ড` | Rarely used | `ণ্ড` |
| `¬` / `\u00AD` | `U+00AC`/`AD` | `্ল` | Rarely used (`ø` used instead) | `্ল` (when `\u00AD` follows consonant/hasanta) |
| `¤c` vs `¤ú` | `ম্প` | `¤c` (poriborton/bahar) | `¤ú` (KovaPDF/BanglaLikhi) | Accept both in decode; variant-aware in encode |
| `o–` vs `oz` | `ড়ু` | `o–` (poriborton) | `oz` (KovaPDF) | Accept both in decode |

---

## 4. Unicode Normalization Observations

Verified against the Unicode standard (`unicodedata.normalize('NFC', ...)`):
1. **Dotted consonants (`ড়`, `ঢ়`, `য়`):**
   - `U+09DC` (`ড়`), `U+09DD` (`ঢ়`), `U+09DF` (`য়`) are **Composition Exclusions** in Unicode.
   - Under **NFC**, `U+09DC` normalizes to `U+09A1 U+09BC` (`ড + ়`), `U+09DD` to `U+09A2 U+09BC` (`ঢ + ়`), and `U+09DF` to `U+09AF U+09BC` (`য + ়`).
   - Converters must accept **both** precomposed and decomposed forms in `UnicodeToBijoy`, and allow configuring whether `BijoyToUnicode` emits precomposed (`U+09DC`/`U+09DD`/`U+09DF`) or NFC-decomposed (`ড+়`/`ঢ+়`/`য+়`) output.
2. **Split vowel signs (`ো`, `ৌ`):**
   - `U+09C7 U+09BE` (`ে + া`) composes to `U+09CB` (`ো`) under NFC.
   - `U+09C7 U+09D7` (`ে + ৗ`) composes to `U+09CC` (`ৌ`) under NFC.
3. **Why blind normalization is unsafe:** Running full NFC/NFD over arbitrary mixed-script input can alter non-Bengali characters (e.g., Latin accented text, mathematical symbols) unexpectedly. Normalization should be opt-in and scoped carefully.
