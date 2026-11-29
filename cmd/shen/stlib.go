package main

import (
	"crypto/sha256"
	"embed"
	"fmt"
	"os"
	"strings"

	"github.com/pyrex41/shen-go/cmd/shen/stlibcompiled"
	"github.com/pyrex41/shen-go/kl"
)

// The Shen standard library, vendored from Tarver's S42 refresh Lib/StLib
// (see stlib/PROVENANCE.md). The kernel itself ships none of these — filter,
// mapc, take/drop, fold*, the maths/strings/vectors/tuples helpers, etc. all
// live here. We embed the sources and load them at startup so a bare
// `(filter ...)` works out of the box, keeping the binary self-contained.
//
//go:embed stlib
var stlibFS embed.FS

// stlibInstallOrder mirrors Lib/StLib/install.shen. Order is load-bearing:
// each Maths/Strings/Vectors macros file and every .dtype must precede the
// sources that use them, and package-stlib.shen (which unions the sub-package
// externals into the `stlib` package) comes last.
var stlibInstallOrder = []string{
	"stlib/Data/data.shen",
	"stlib/Symbols/symbols1.shen",
	"stlib/Symbols/symbols2.shen",
	"stlib/Maths/macros.shen",
	"stlib/Maths/maths.shen",
	"stlib/Maths/rationals.dtype",
	"stlib/Maths/rationals.shen",
	"stlib/Maths/complex.dtype",
	"stlib/Maths/complex.shen",
	"stlib/Maths/numerals.dtype",
	"stlib/Maths/numerals.shen",
	"stlib/Lists/lists.shen",
	"stlib/Strings/macros.shen",
	"stlib/Strings/strings.shen",
	"stlib/Strings/smart.shen",
	"stlib/Vectors/macros.shen",
	"stlib/IO/prettyprint.shen",
	"stlib/IO/delete-file.shen",
	"stlib/IO/files.shen",
	"stlib/Tuples/tuples.shen",
	"stlib/package-stlib.shen",
}

// stlibSystemf registers every StLib export, functions and syntax tokens
// alike (to, done, ...), so that packages leave their spelling alone. It is the
// tail of ShenOSKernel 43.7's lib/stlib/install.shen.
const stlibSystemf = "(map (fn systemf) (external stlib))"

// loadStdlib installs the standard library into the running image. Normally it
// uses source-bound generated Go and replays the reader's arity, package, and
// macro effects. SHEN_STDLIB_INTERPRETED=1 selects the original load path for
// comparison; a stale generated source hash also falls back to that path.
// The interpreted path concatenates the sources and loads them with
// type-checking off.
// Loader chatter (one "(fn X)" per defun, plus the "run time:" line) is
// silenced by rebinding `pr` to a no-op for the duration, then restoring the
// real pr via fixPrHush. Errors are non-fatal — a broken stdlib must not stop
// the REPL from coming up — but are reported to stderr.
func loadStdlib(e *kl.ControlFlow) {
	var b strings.Builder
	for _, f := range stlibInstallOrder {
		data, err := stlibFS.ReadFile(f)
		if err != nil {
			fmt.Fprintf(os.Stderr, "shen: stdlib embed read %s: %v\n", f, err)
			return
		}
		b.Write(data)
		b.WriteByte('\n')
	}
	if os.Getenv("SHEN_STDLIB_INTERPRETED") == "" &&
		fmt.Sprintf("%x", sha256.Sum256([]byte(b.String()))) == stlibcompiled.SourceSHA256 {
		loadStdlibCompiled(e)
		return
	}

	tmp, err := os.CreateTemp("", "shen-stdlib-*.shen")
	if err != nil {
		fmt.Fprintf(os.Stderr, "shen: stdlib temp: %v\n", err)
		return
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(b.String()); err != nil {
		tmp.Close()
		fmt.Fprintf(os.Stderr, "shen: stdlib write: %v\n", err)
		return
	}
	tmp.Close()

	// Silence loader output: pr -> identity (returns its first arg unwritten).
	kl.BindSymbolFunc(kl.MakeSymbol("pr"), kl.MakeNative(func(e *kl.ControlFlow) {
		e.Return(e.Get(1))
	}, 2))
	// Whatever happens, put the real pr back.
	defer fixPrHush(e)

	evalStr := func(src string) kl.Obj {
		exp, err := kl.NewSexpReader(strings.NewReader(src), false).Read()
		if err != nil {
			return kl.MakeError(err.Error())
		}
		return kl.Eval(e, exp)
	}
	fail := func(what string, res kl.Obj) bool {
		if kl.IsError(res) {
			fmt.Fprintf(os.Stderr, "shen: stdlib %s: %s\n", what, kl.GetString(kl.PrimErrorToString(res)))
			return true
		}
		return false
	}

	if fail("tc-off", evalStr("(tc -)")) {
		return
	}
	loadForm := kl.Cons(kl.MakeSymbol("load"), kl.Cons(kl.MakeString(tmp.Name()), kl.Nil))
	if fail("load", kl.Eval(e, loadForm)) {
		return
	}
	// Declare every stlib external as a system function (mirrors the tail of
	// install.shen), then leave type-checking off for the REPL — the kernel's
	// default startup state.
	fail("systemf", evalStr(stlibSystemf))
}
