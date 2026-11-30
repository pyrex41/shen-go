# Provenance — Shen standard library (StLib)

These sources are vendored from Mark Tarver's **S42 (2026-08-25 refresh)**
`Lib/StLib`. The kernel was moved to the community ShenOSKernel (43.7 and 43.4)
(see `kernel/<version>/klambda/PROVENANCE.md`); the StLib was deliberately left on this
vendoring, so it is no longer the same lineage as the kernel. Each ShenOSKernel
ships its own precompiled `klambda/stlib.kl` (with `stlib.initialise`,
loaded by shen-scheme 0.50), which shen-go does not boot.

Canonical source (designated mirror of Tarver's uploads):

- Repo: `pyrex41/shen-upstream` (formerly `pyrex41/shen-s41.1`; old URLs redirect)
- Tag: `s42-pristine-20260825`
- Archive SHA-256: `30abdc7e5a1e27b7a20109c1ed141e4712885e31f24d9710d16415fbbd4dfb23`
- Files vendored from `Lib/StLib/` in that tag, byte-identical. The 43.7 build
  replaces some of them (see Per kernel).

## Why this exists

The Shen **kernel** ships no standard library — `map`, `append`, `reverse`,
`element?` etc. are kernel functions, but `filter`, `mapc`, `take`/`drop`,
`foldl`/`foldr`, `sort`, and the Maths/Strings/Vectors/Tuples/Symbols helpers
live only in StLib. Before this, shen-go shipped **no** stdlib at all (the
community `stlib.kl` was vendored historically but never actually booted). This
directory is compiled into the image at startup (see `cmd/shen/stlib.go`) so those
functions work out of the box.

## What is loaded, and in what order

Each build uses the subset and order of its `install.shen`
(`stlibInstallOrder` in `cmd/shen/stlib_k437.go` or `stlib_k434.go`): Symbols → Maths (macros, then the `.dtype`s and their
sources) → Lists → Strings → Vectors → IO → Tuples → `package-stlib.shen`, then
the tail of `install.shen`. The 43.7 build loads Data (`read-data`, `eval-data`)
first. `make generate SHEN_KERNEL=<version>` compiles the ordered set to
`cmd/shen/stlibcompiled/` and snapshots the source digest, arities, package
metadata, and six macro forms. Startup replays the reader effects before
exposing the compiled functions. A source-digest mismatch falls back to the
interpreted load; `SHEN_STDLIB_INTERPRETED=1` selects that path explicitly.
Both paths turn type-checking off. Set `SHEN_NO_STDLIB=1` to skip StLib entirely.

## Files present but NOT loaded by default

The full `Lib/StLib` tree is vendored for provenance/source-of-truth. These are
present but not in the boot set (they are optional/extra upstream modules,
matching upstream `install.shen`, which also omits them):
`Calendar/date.shen`, `Data/data.shen` (loaded by the 43.7 build only),
`Maths/r.shen`, `Strings/regex.shen`, `Strings/smartmem.shen`, and the pre-built
`Lists/lists.shen.kl`.

## Per kernel

The 43.4 build loads the vendored files unchanged.

The 43.7 build applies the ShenOSKernel 43.7 StLib changes, taken from
`kernel/43.7/lib/stlib/`. Changed files are under `cmd/shen/stlib43.7/`:

- `Maths/macros.shen`: the `maths` package also exports `step`, `constructor`
  and `end`, beside `to`, `stop` and `done`.
- `package-stlib.shen`: `constructor`, `end` and `step` are left out of the
  `stlib` externals.
- `cmd/shen/stlib_k437.go`: `Data/data.shen` is loaded first, and every external,
  not only those with an arity, is registered with `systemf`, so
  `(for N = 1 to Pages ...)` expands inside a package.

Apart from line endings and whitespace, the StLib sources the 43.7 build loads
match the 43.7 `lib/stlib`.
