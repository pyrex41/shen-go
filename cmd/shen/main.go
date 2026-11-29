package main

import (
	"flag"
	"fmt"
	"net/http"
	_ "net/http/pprof"
	"os"
	"runtime"
	runtimepprof "runtime/pprof"
	"strings"

	"github.com/pyrex41/shen-go/kl"
)

var pprof bool
var precompiled precompiledFlag
var cpuprofile string
var memprofile string
var autoNativeFlag bool

func init() {
	flag.BoolVar(&pprof, "pprof", false, "enable pprof")
	flag.Var(&precompiled, "precompiled", "path to a precompiled .so (repeatable or comma-separated); functions in it run as compiled Go instead of the VM")
	flag.BoolVar(&autoNativeFlag, "auto-native", true, "after (load FILE), re-engage any loaded plugin compiled from exactly that file (content-hash checked); -auto-native=false or SHEN_NO_AUTO_NATIVE=1 disables")
	flag.StringVar(&cpuprofile, "cpuprofile", "", "write a CPU profile (runtime/pprof) covering the whole run to FILE")
	flag.StringVar(&memprofile, "memprofile", "", "write a heap profile to FILE at exit")
}

func regist(e *kl.ControlFlow) {
	call := func(m kl.Obj) {
		if kl.IsError(kl.Call(e, m)) {
			fmt.Println("load ...fail")
		}
	}
	// Community-lineage ShenOSKernel (kernel/<version>): every module is a plain list of
	// (defun ...) forms, so the order the Mains run in does not matter. All
	// top-level state -- globals, the arity table, lambda forms, datatype
	// declarations -- is set up by shen.initialise (init.kl), called below.
	for _, m := range []kl.Obj{
		SysMain,
		WriterMain,
		CoreMain,
		ReaderMain,
		DeclarationsMain,
		TopLevelMain,
		MacrosMain,
		LoadMain,
		PrologMain,
		SequentMain,
		TrackMain,
		TStarMain,
		YaccMain,
		TypesMain,
		DictMain,
		InitMain,
		LauncherMain,
	} {
		call(m)
	}
	// Swap the interpreted `hash` (sys.kl) for the native FNV-1a hash before
	// shen.initialise builds *property-vector* (a shen.dict): every dict must
	// be built AND read with the same hash for the life of the process.
	kl.BindSymbolFunc(kl.MakeSymbol("hash"), kl.MakePrimitive("hash", 2, kl.PrimHash))
	// Swap the interpreted kernel hot paths (get/put/unput on the
	// *property-vector* dict, arity, fn, ...) for natives that read and write
	// the same structures. Installed before shen.initialise, so the arity
	// table and lambda forms are built by the same code that later reads
	// them; nothing in shen.initialise redefines a rebound name.
	kl.InstallKernelFast()
	if kl.IsError(kl.Eval(e, kl.Cons(kl.MakeSymbol("shen.initialise"), kl.Nil))) {
		fmt.Println("shen.initialise ...fail")
	}
	// The kernel's own integer? (sys.kl, via shen.magless) never terminates on
	// +-Inf or NaN. Wrap it with a native non-finite guard now that the defun
	// above has installed the interpreted version -- before that, the wrapper
	// would just be overwritten.
	kl.InstallIntegerGuard()
	// The kernel reader computes a literal's value with its own (expt 10 N),
	// which is N float64 multiplies and drifts past 10^22 / 10^-5 -- 1e300 read
	// as 1.0000000000000002e300. Answer base-10 integer powers exactly instead.
	// Must come after ReaderMain (which defines shen.expt) and before any read.
	kl.InstallExactPow10()
	// Optional shen.x host extensions (SHA-256 via crypto/sha256).
	// See pyrex41/shen-extensions. SHEN_X_SHA256=pure disables.
	kl.InstallShenX()
}

var ns2_1set kl.Obj
var try_1catch kl.Obj

// repl runs the Shen top-level loop in Go, following Shen/JIT's design for
// stdin EOF: only the REPL's own read checks for EOF, on the first byte of a
// line. At EOF it prints a newline and returns; the program being evaluated
// sees what any program sees (read-byte gives -1; read and lineread raise
// "error: empty stream"). The kernel's own shen.loop tail-calls itself
// forever, so the loop stays here. It mirrors shen.repl/shen.loop (credits,
// initialise_environment, prompt, read-evaluate-print under
// shen.toplevel-display-exception), with shen.read-evaluate-print's lineread
// split into that first-byte check plus the kernel's shen.read-loop.
func repl(e *kl.ControlFlow) {
	kl.Call(e, kl.PrimFunc(symshen_4credits))
	for {
		kl.Call(e, kl.PrimFunc(symshen_4initialise__environment))
		kl.Call(e, kl.PrimFunc(symshen_4prompt))

		eof := false
		body := kl.MakeNative(func(e *kl.ControlFlow) {
			stream := kl.PrimValue(kl.MakeSymbol("*stinput*"))
			first := kl.Call(e, kl.PrimFunc(symshen_4my_1read_1byte), stream)
			if kl.GetInteger(first) == -1 {
				eof = true
				e.Return(kl.Nil)
				return
			}
			isReturn := kl.MakeNative(func(e *kl.ControlFlow) {
				e.TailApply(kl.PrimFunc(symshen_4return_2), e.Get(1))
			}, 1)
			lineread := kl.Call(e, kl.PrimFunc(symshen_4read_1loop), stream, first, kl.Nil, isReturn)
			lineread = kl.Call(e, kl.PrimFunc(symshen_4package_1user_1input), kl.PrimValue(kl.MakeSymbol("shen.*package*")), lineread)
			history := kl.Call(e, kl.PrimFunc(symshen_4update_1history))
			e.TailApply(kl.PrimFunc(symshen_4evaluate_1lineread), lineread, history, kl.PrimValue(kl.MakeSymbol("shen.*tc*")))
		}, 0)
		handler := kl.MakeNative(func(e *kl.ControlFlow) {
			// Same handler as the kernel's shen.loop (toplevel.kl).
			e.TailApply(kl.PrimFunc(symshen_4toplevel_1display_1exception), e.Get(1))
		}, 1)

		kl.Try(e, body).Catch(handler)
		if eof {
			kl.Call(e, kl.PrimFunc(kl.MakeSymbol("nl")), kl.MakeInteger(1))
			return
		}
	}
}

// splitArgs separates the leading Go-level flags (-pprof, -auto-native,
// -precompiled, -cpuprofile, -memprofile) from the launcher command line.
// Everything from the first argument that isn't one of our Go flags onward is
// handed verbatim to the kernel launcher, so launcher-protocol arguments like
// `--version`, `--help` or `eval -e ...` never reach Go's flag parser (which
// would reject them as unknown flags).
func splitArgs(args []string) (goFlags, launcherArgs []string) {
	// Flags whose value is the following argument (when not given as -f=v).
	valueFlags := map[string]bool{"precompiled": true, "cpuprofile": true, "memprofile": true}
	// Boolean flags, which stand alone or take an =value.
	boolFlags := map[string]bool{"pprof": true, "auto-native": true}
	isGoFlag := func(name string) bool {
		if boolFlags[name] || valueFlags[name] {
			return true
		}
		for f := range valueFlags {
			if strings.HasPrefix(name, f+"=") {
				return true
			}
		}
		for f := range boolFlags {
			if strings.HasPrefix(name, f+"=") {
				return true
			}
		}
		return false
	}
	i := 0
	for i < len(args) {
		arg := args[i]
		name := strings.TrimLeft(arg, "-")
		switch {
		case len(arg) > len(name) && isGoFlag(name):
			goFlags = append(goFlags, arg)
			if valueFlags[name] && i+1 < len(args) {
				i++
				goFlags = append(goFlags, args[i])
			}
			i++
		default:
			return goFlags, args[i:]
		}
	}
	return goFlags, nil
}

// stopProfiles flushes any active -cpuprofile / -memprofile output. Called via
// defer from main and explicitly before the os.Exit paths in runLauncher (which
// would otherwise skip the defer and truncate the profile).
func stopProfiles() {
	if cpuprofile != "" {
		runtimepprof.StopCPUProfile()
		cpuprofile = "" // idempotent: defer + explicit call before os.Exit
	}
	if memprofile != "" {
		f, err := os.Create(memprofile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "could not create memory profile: %v\n", err)
			return
		}
		defer f.Close()
		runtime.GC() // get up-to-date statistics
		if err := runtimepprof.WriteHeapProfile(f); err != nil {
			fmt.Fprintf(os.Stderr, "could not write memory profile: %v\n", err)
		}
		memprofile = ""
	}
}

// gcBallast sets a floor under the GC's heap goal. A Shen process's live
// heap is often small (~10 MB for the kernel test suite) while it
// allocates at a high rate (conses, Prolog bindings, closures), so with
// GOGC=100 it would collect every few MB: 155 cycles on
// kernel/tests/runme.shen, against 24 with the ballast. The ballast holds
// no pointers, so the GC never scans it, and nothing writes to it, so its
// pages are never made resident: it costs address space, not memory.
// Unlike a higher GOGC it adds a constant, rather than multiplying the
// goal of a program whose live heap is large. Setting GOGC (or
// GOMEMLIMIT) in the environment turns it off, leaving tuning to the user.
var gcBallast []byte

const gcBallastSize = 64 << 20

func main() {
	if os.Getenv("GOGC") == "" && os.Getenv("GOMEMLIMIT") == "" {
		gcBallast = make([]byte, gcBallastSize)
	}
	goFlags, launcherArgs := splitArgs(os.Args[1:])
	flag.CommandLine.Parse(goFlags)

	if cpuprofile != "" {
		f, err := os.Create(cpuprofile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "could not create CPU profile: %v\n", err)
			os.Exit(1)
		}
		if err := runtimepprof.StartCPUProfile(f); err != nil {
			fmt.Fprintf(os.Stderr, "could not start CPU profile: %v\n", err)
			os.Exit(1)
		}
	}
	defer stopProfiles()

	if pprof {
		go http.ListenAndServe(":8080", nil)
	}

	ns2_1set = kl.PrimFunc(kl.MakeSymbol("defun"))
	try_1catch = kl.PrimFunc(kl.MakeSymbol("try-catch"))

	kl.BindSymbolFunc(kl.MakeSymbol("load-native"), loadNative)

	var e kl.ControlFlow
	regist(&e)
	// Replace read-file's interpreted tokenize/parse stage with a Go-native
	// reader (kl.ShenReadSExprs), keeping the interpreted process-sexprs. Speeds
	// up the FIRST (cold) load and one-shot file workloads. Must come after
	// regist (which binds the interpreted read-file we capture as fallback) and
	// before installLoadCache so the cache wraps this native read-file.
	installNativeReader()
	// Memoize read-file (tokenize/parse/lower) per unchanged .shen file, so a
	// repeated (load ...) in the same process skips re-parsing. Must come after
	// regist (which binds the kernel read-file we wrap) and before any load.
	installLoadCache()
	// Make the native path the default for hot loaded modules: after a
	// (load "hot.shen") — which re-defines those functions onto the VM and
	// would otherwise throw the compiled ones away — re-engage any plugin
	// that was compiled from exactly that file. Must come after regist
	// (which binds the kernel `load` we wrap) and before any load.
	// See autonative.go.
	autoNative = autoNativeFlag && os.Getenv("SHEN_NO_AUTO_NATIVE") == ""
	installAutoNative()
	// NB: shen.initialise (and the native `hash` swap that must precede it)
	// already ran inside regist.
	fixPrHush(&e)
	// Make `load-native` reachable from Shen source. The KL-level binding above
	// is not enough on its own: the Shen reader resolves an application through
	// the symbol's *registered arity*, so without this `(load-native "x.so")`
	// from a script or the REPL failed with `fn: load-native is undefined` —
	// the same trap registerArities already works around for the functions a
	// plugin installs. Must come after regist, which binds shen.store-arity.
	registerLoadNativeArity(&e)
	// Load the embedded Shen standard library (filter/mapc/fold*/…) unless
	// SHEN_NO_STDLIB is set. The kernel ships none of these; loading here makes
	// a bare (filter ...) work in the REPL, launcher, and scripts.
	if os.Getenv("SHEN_NO_STDLIB") == "" {
		loadStdlib(&e)
		if os.Getenv("SHEN_NO_STLIB_NATIVE") == "" {
			installStlibMath()
		}
	}
	loadPrecompiled(&e, precompiled)
	if len(launcherArgs) > 0 {
		runLauncher(&e, launcherArgs)
		return
	}
	repl(&e)
}

// fixPrHush rebinds the kernel's `pr` so the *hush* check only applies to the
// char-stream fast path. The stock definition (writer.kl) returns without
// writing whenever *hush* is true — for EVERY stream, so quiet mode
// (`shen eval -q ...`, which sets *hush*) silently truncates all file output
// written via pr/open (e.g. yggdrasil stage-1 emits its shaken kernel.kl that
// way). Since shen-go's PrimCharStOutput is stubbed to false, pr here
// effectively ignores *hush* altogether — the same behavior as shen-cl, whose
// native pr writes unconditionally. With *hush* false (the default: REPL and
// certification) behavior is identical to stock. Only the byte-stream loop is
// native: keep this wrapper (including write-string) for character streams.
func fixPrHush(e *kl.ControlFlow) {
	kl.InstallPr()
	const def = `(defun pr (V S)
	(if (char-stream? S)
		(if (value *hush*) V (write-string V S))
		(shen.native-pr V S)))`
	exp, err := kl.NewSexpReader(strings.NewReader(def), false).Read()
	if err != nil {
		panic(err)
	}
	kl.Eval(e, exp)
}

// runLauncher drives the kernel's launcher extension
// (kernel/klambda/extension-launcher.kl, compiled into launcher.go) so the CLI
// speaks the standard Shen launcher protocol shared with shen-cl and
// ShenScript: `shen repl`, `shen script FILE ARGS...`, and
// `shen eval [-e EXPR] [-l FILE] [-q] [-s KEY VALUE] [-r]`, plus --help and
// --version. It is only entered when non-flag arguments remain after Go flag
// parsing, so bare `shen` (and `shen -pprof`/`-precompiled ...`) still goes
// straight to the REPL.
//
// Result handling mirrors shen.x.launcher.default-handle-result, with one
// substitution: a launch-repl result runs the Go repl loop above (which exits
// cleanly on stdin EOF) instead of the kernel's shen.repl, which spins forever
// on a closed stdin.
func runLauncher(e *kl.ControlFlow, args []string) {
	argv := kl.Nil
	for i := len(args) - 1; i >= 0; i-- {
		argv = kl.Cons(kl.MakeString(args[i]), argv)
	}
	argv = kl.Cons(kl.MakeString(os.Args[0]), argv)

	// An uncaught Shen exception (e.g. `-l` on a missing file) panics through
	// kl.Call, so run the launcher under kl.Try and turn any exception into the
	// launcher protocol's own (error Msg) result.
	body := kl.MakeNative(func(e *kl.ControlFlow) {
		e.TailApply(kl.PrimFunc(kl.MakeSymbol("shen.x.launcher.launch-shen")), argv)
	}, 0)
	handler := kl.MakeNative(func(e *kl.ControlFlow) {
		err := e.Get(1)
		e.Return(kl.Cons(kl.MakeSymbol("error"), kl.Cons(kl.PrimErrorToString(err), kl.Nil)))
	}, 1)
	res := kl.Try(e, body).Catch(handler)
	tag := kl.Car(res)
	switch tag {
	case kl.MakeSymbol("success"):
		if rest := kl.Cdr(res); rest != kl.Nil {
			fmt.Println(kl.GetString(kl.Car(rest)))
		}
	case kl.MakeSymbol("launch-repl"):
		repl(e)
	case kl.MakeSymbol("show-help"):
		fmt.Println(kl.GetString(kl.Car(kl.Cdr(res))))
	case kl.MakeSymbol("error"):
		fmt.Fprintf(os.Stderr, "ERROR: %s\n", kl.GetString(kl.Car(kl.Cdr(res))))
		stopProfiles()
		os.Exit(1)
	case kl.MakeSymbol("unknown-arguments"):
		prog := kl.GetString(kl.Car(kl.Cdr(res)))
		bad := kl.GetString(kl.Car(kl.Cdr(kl.Cdr(res))))
		fmt.Fprintf(os.Stderr, "ERROR: Invalid argument: %s\nTry `%s --help' for more information.\n", bad, prog)
		stopProfiles()
		os.Exit(1)
	default:
		fmt.Fprintf(os.Stderr, "ERROR: unexpected launcher result: %s\n", kl.ObjString(res))
		stopProfiles()
		os.Exit(1)
	}
}
