# ShenOSKernel provenance

This directory vendors the 23-file community ShenOSKernel 43.7 KLambda kernel, byte-for-byte from the
`ShenOSKernel-43.7.tar.gz` release asset of Shen-Language/shen-sources. `(version)` is `"43.7"`. The Go port keeps its compiler in `src/compiler.shen`; `compiler.kl` is not part of the community release archive and is not vendored here.

- Upstream release: `shen-43.7` (tag object `4112f674b3d22a962324564b512bfcc2f9ee90ae`, commit `7b1d1305a4acab575cffda344c6048b14b0e37c7`)
- Archive: https://github.com/Shen-Language/shen-sources/releases/download/shen-43.7/ShenOSKernel-43.7.tar.gz
- Archive SHA-256: `55911dd95b719aa0eaeff8fbd926fcbbb9cfafab04dc01f6e283750b9461e487`
- Also carried: `shen-43.4`, in `kernel/43.4/` (see its provenance)
- Previous import: `shen-43.4` (archive SHA-256 `15e7972e6bf0cd65d37c2eba85750b8839d2dbadda41027eae0c88e5017a2756`)

The generated Go modules are produced from these KLambda files by
`compiled/script.kl`. Shen/Go supplies byte-stream host operations and binds
the 43.1 public character-stream names (`char-stream?`, `read-unit-string`,
and `write-string`) while reporting that its streams are not character
streams.

The 43.1 upgrade replaces the complete prior release kernel tree. Its port upgrade
guide requires the public character-stream interfaces and normal
`shen.initialise` boot, both of which are covered by the generated kernel and
the native primitive registry.
