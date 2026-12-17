# Shen/Go

A [Go](https://go.dev) port of [Shen](https://shen-language.github.io/) — pattern matching, optional types, Prolog, and a compiler-compiler on a single binary.

## Build and run

Go 1.27 or newer.

```
make shen
./shen                 # REPL
./shen eval -e '(+ 1 2)'
./shen script path/to/file.shen
```

Windows: `make shen-exe`. The binary has no runtime dependencies.

A standard library (filter, mapc, fold, sort, …) loads at startup from Tarver's StLib. Set `SHEN_NO_STDLIB=1` to skip it. See `cmd/shen/stlib/PROVENANCE.md`.

StLib is compiled into the binary for faster startup. Regenerate it after changing the vendored sources or compiler with `python3 scripts/generate-stlib.py`. The source digest test detects stale artifacts. Set `SHEN_STDLIB_INTERPRETED=1` to compare with the original loader.

## Kernels

Shen/Go carries ShenOSKernel **43.7** (the default) and **43.4**, one directory each under `kernel/`. The kernel is compiled into `shen`, so it is chosen when building:

```
make shen                      # 43.7
make shen SHEN_KERNEL=43.4     # 43.4
go build -tags shen43.4 ./cmd/shen
```

`make test SHEN_KERNEL=43.4` and `make certify SHEN_KERNEL=43.4` run the tests and that kernel's own suites. Programs that load KLambda at boot (`cmd/yggdrasil-build`'s compiler image, `kl equiv-check`) also read the `SHEN_KERNEL` environment variable at run time. The built `shen` binary does not: its kernel is fixed. An unknown version is an error that lists the supported ones. Plain `go build` ignores `SHEN_KERNEL`; use the tag.

Each build has the StLib of its kernel (`cmd/shen/stlib/PROVENANCE.md`). In the 43.7 build every StLib export is a system function, so a program cannot redefine names such as `filter` or `g` outside a package; the 43.4 build behaves as before.

Where kernels differ, the Go natives look for the feature in the loaded kernel (such as `shen.dict-index`), not for a version number, so shaken slices of either kernel work.

### Adding a kernel

Use Bifrost from the repository root. Obtain the upstream release digest
and review both suite totals independently before setting them. For 43.9
the kernel and extension suites have 159 and 244 assertions respectively.

```sh
SHEN_SUITE_COUNTS="159 244" bifrost kernel upgrade 43.9 \
  --sha256 "$SHA256" --execute --out ../go-candidate .
```

The checkout under `../go-candidate/ports` contains staged changes for review.
The first row of `kernel/pins.tsv` is the default. Each row records the
version, SHA-256 and both suite totals. The minimum is 43.4. Make and CI
discover installed entries, and the staging script generates the Go selectors.
A new entry leaves the default unchanged. Use `make shen SHEN_KERNEL=43.9`
in the candidate checkout to select the new build. Raw Go tags are not
validated by Go, so use Make when selecting a kernel.

Changes to compiled modules or StLib require review. Inspect the native
equivalence table and generated diff before merging.

## Tests

Three layers, three questions:

| Command | Question |
|---------|----------|
| `make certify` | Does this port implement Shen? Official ShenOSKernel suite of the selected kernel. |
| `make test` | Do our VM/CLI internals work? Fast Go tests; skip cert with `-short`. |
| `make test-all` | Both of the above. Prefer this over `go test ./...` (that would cache cert). |

**Do the ports agree?** That suite lives in [Bifrost](https://github.com/pyrex41/bifrost), not here. From a sibling checkout:

```
cd ../bifrost
go run . --impls shen-go
```

The kernel suite stays in this repo. Bifrost is the cross-port corpus (predicates, equality, tuples, property-vector, …).

**Do the natives match the kernel?** `kl.InstallKernelFast` rebinds 58 kernel functions to Go. [`kl/equiv.json`](kl/equiv.json) is the audited table. It holds one row per rebound symbol, with the native, its arity, the globals it touches, a `verified` verdict, and the differential cases behind that verdict in `inputs`. Every case is run twice, once against the kernel's own KL definition and once against the native, and the two results must agree. `go test ./kl -run TestEquiv` rebuilds the table and fails if the committed file differs; `EQUIV_WRITE=1` rewrites it. `kl equiv-check kl/equiv.json` replays the stored cases on any host, prints exactly one `equiv NAME ok|FAIL` line per row plus a summary, and exits non-zero on a FAIL. Where a native and the kernel disagree the row is marked unverified rather than the native changed; the `reason`, `disagreement` and `note` fields say what differed. The top-level `harness` object documents what the verdicts mean and the vocabulary the cases use.

## Optional: compile hot files to Go

The REPL and `define` run on the bytecode VM. For a hot file you can AOT-compile to a plugin and load it at startup (Linux/macOS; same Go module and toolchain as `./shen`):

```
make precompile FILE=bench/hot.shen OUT=hot.so
./shen -precompiled hot.so
```

After `(load F)`, a plugin compiled from the same bytes is re-engaged automatically. Details and flags: `SPIKE-compile-to-go.md`.

Profile a run with `./shen -cpuprofile FILE script …`.

A caught or uncaught Shen error leaves nothing on stdout. To see where the interpreter recovered a raised error (expression, message and Go stack, on stderr), run with `SHEN_DEBUG_RECOVER=1`. A Go panic inside a native is a bug rather than an error path, and is always traced to stderr.

## Bootstrap

To regenerate the modules and StLib compiled from a kernel:

```
make generate                      # 43.7: cmd/shen/*.go
make generate SHEN_KERNEL=43.4     # 43.4: cmd/shen/*_k434.go
make shen
```

`kl` is a small KLambda interpreter. `scripts/generate-kernel.py` runs `script.kl`, which loads the selected kernel's modules (defuns only, so order does not matter), runs `shen.initialise`, then compiles Shen → KL → IR → Go, one Go file per module (`dict.go` and `init.go` included). At startup `regist` (`cmd/shen/main.go`) runs the module thunks, swaps in the native `hash`, installs the native kernel hot paths and calls `shen.initialise`. Provenance (tag, commit, SHA-256, lineage choice): `kernel/<version>/klambda/PROVENANCE.md`.

The generator named in `script.kl` must match the committed kernel: `cmd/shen/*.go` is the output of `make-code-generator` (unsealed: primitives go through the guarded helpers in `kl/guarded.go`, which honour a rebinding), and regenerating with `make-sealed-code-generator` rewrites every file. `script.kl` pins `shen.*gensym*` after loading `compiler.shen` because the `tmp`/`ifres` register names in the IR, and so in the Go, continue from wherever compiling `compiler.shen` left the counter; without the pin an edit to `compiler.shen` renames every register (the KL reader has no comment syntax, so the pin is explained here). Symbol declarations in `launcher.go` come out in map order, so a fresh regeneration reorders that block; the content is the same. `cmd/shen`'s `TestCompiledKernelHasNoFailDots` rejects a kernel whose IR went through the `~R` printer (issue #54).

## Nix

Optional. `nix develop` or `direnv allow` for a pinned toolchain. `nix shell .#toolchain` is what [Bifrost](https://github.com/pyrex41/bifrost) composes. Nix is never required at runtime.

## Learn Shen

- [shenlanguage.org](https://www.shenlanguage.org/)
- [Community wiki](https://github.com/Shen-Language/wiki/wiki)

## License

- Shen © 2010–2015 Mark Tarver — [license](http://www.shenlanguage.org/license.pdf)
- shen-go © 2017–2022 Arthur Mao — [BSD 3-Clause](http://opensource.org/licenses/BSD-3-Clause)

## Reviewing a kernel with Bifrost

Run these optional maintainer commands from the repository root with the
standard Bifrost CLI, shen-compose 0.4.0, and two verified upstream source
trees. Set PREVIOUS to the baseline (for example 43.7) and CANDIDATE
to the new release. No kernel version is encoded in the profile.

```sh
bifrost kernel review --previous "$PREVIOUS" --kernel "$CANDIDATE" .
out=$(mktemp -d)
bifrost kernel compose --kernel "$CANDIDATE" --out "$out" .
bifrost kernel check --kernel "$CANDIDATE" --out "$out" .
```

The [upgrade layer](port/bifrost/upgrade.shen)
anchors checks to **append**, **reverse**, **map**, **length**.
These checks cover list fast paths in `kl/kernelfast.go`. Review flagged definitions before accepting an upgrade.
The generated `$out/shen-go/sys.shen` contains only the added checks.
Load it in a fresh session of the rebuilt port and require a successful exit and
`BIFROST-PASS shen-go` followed by the expected runtime version.
To enforce both checks automatically, add `--runner ./shen --runner-arg script`
before the final dot in the check command for a launcher using `shen script FILE`.
Adjust the executable and arguments to match your launcher.
Composition alone does not switch the bundled kernel or certify the port.
