# Changelog

All notable changes to this project will be documented in this file.

## [Unreleased]

### Phase 1
- Completed open-source Bijoy/Unicode research, encoding analysis, and mapping verification checklist in `docs/`.

### Phase 2
- Initialized Go 1.22+ module (`github.com/mahabubulhasibshawon/bijoyunicode`) with zero runtime dependencies.
- Added error types (`errors.go`), converter options (`options.go`), and verified immutable sequence mapping tables and prefix tries (`mapping.go`).
- Documented mapping provenance in `docs/mapping-provenance.md`.

### Phase 3
- Implemented core conversion functions `BijoyToUnicode`, `UnicodeToBijoy`, and `Convert` with longest-match-first lookups, URL/email preservation, and UTF-8 validation.

### Phase 4
- Fixed first-half/pre-kar contextual edge cases and added comprehensive complex Bangla conjunct, reph, rakaar, phalaa, and legacy artifact tests (`complex_test.go`).

### Phase 5
- Implemented concurrency-safe `Converter` API (`NewConverter`, `WithStrictMode`, `WithNormalization`, `WithVariant`) and Bengali-scoped normalization (`normalize.go`).

### Phase 6
- Implemented `IsBijoy` heuristic detection and `IsUnicodeBangla` (`detector.go`) with explicit error handling.

### Phase 7
- Added independent fixtures (`testdata/`) and integration, round-trip, lossy, and large-document tests (`fixture_test.go`).

### Phase 8
- Added performance benchmarks (`benchmark_test.go`) and reduced `UnicodeToBijoy` allocations to 2 allocs/op via direct `strings.Builder` streaming and allocation-free trie matching.

### Phase 9
- Added comprehensive `README.md` and runnable examples under `examples/basic` and `examples/file-conversion`.
