package kl

import "strconv"

// Native fast paths for hot kernel functions.
//
// The portable Shen kernel (sys.kl and friends) implements many frequently
// called functions in KLambda so a new port only has to provide the small
// primitive set. Those implementations are correct, but they are also the
// ones that show up in every profile: `empty?` is a VM `cond` around `=`,
// `integer?` is a recursive doubling loop (`shen.magless`) that does not even
// terminate on infinities, `get`/`put` wrap every bucket access in
// trap-error, `shen.pvar?`/`tuple?`/`vector?` do the same, and `symbol?` /
// `variable?` explode the name and walk it character by character.
//
// A Shen-specific tripwire: `(fail)` returns the interned symbol `shen.fail!`,
// as the kernel text does (sys.kl's (defun fail () shen.fail!), (define fail
// -> fail!) in sys.shen) and as shen-cl and shen-scheme do. `...` is only how
// the Shen printer (shen.arg->str) shows the fail value; as a symbol it is an
// ordinary value. The natives here fill vector slots with shen.fail! and
// `<-vector` compares against it, so a vector built by any world (native,
// interpreted KL, the compiled kernel) reads the same everywhere. The
// compiled kernel once returned `...` because compile-file serialized the IR
// through ~R, which printed the constant shen.fail! as `...` (issue #54);
// src/compiler.shen's pr-ir now prints symbols with str, and cmd/shen's
// TestCompiledKernelHasNoFailDots guards a regeneration through ~R.
//
// Shen/Scheme's approach (src/overrides.shen, src/compiler.shen) is to leave
// the kernel sources alone and rebind those functions to natives after load,
// taking advantage of KLambda's uniform calling convention. The same idea
// applies here: BindSymbolFunc after the module Mains have run, matching
// kernel semantics, including error messages on the paths that raise.
//
// Restoring `not` and `integer?` to their original primitive objects has a
// second payoff unique to this port: the AOT kernel is compiled with
// `HasCanonicalPrimitiveBinding` guards, which currently fail because the
// kernel `defun` overwrote those bindings. Putting the canonical primitive
// back turns those guards into inlined typed paths (~62 `not` sites, ~7
// `integer?` sites) instead of trampolined Calls.
//
// New natives (`empty?`, `boolean?`, …) are registered as canonical
// primitives so subsequently compiled VM code can use OP_GUARDED_PRIM.
//
// Every rebinding is unconditional: it is installed whether or not the kernel
// defined the name (issue #49). kl/equiv.json is a table of replacements, and
// Yggdrasil's `lower` pass relies on that by deleting the KL (defun NAME …) of
// each declared native_override; a native that was only installed once its
// defun had run would leave such a slice with "variable vector not bound". On
// a sparse (eval-free) kernel a native that is called behaves at least as
// well as the unbound symbol it replaces: every native is self-contained
// except the two error paths that call shen.app (nativeFn's "fn: X is
// undefined" and nativeGetRaise's get failures), which fall back to a plain
// message when shen.app is unbound; TestNativeFnUndefinedWithoutShenApp
// pins the former.
// TestInstallHelpersToleratesSparseKernel pins only that nothing panics on an
// empty symbol table; TestInstallKernelFastBindsEveryOverride pins that every
// row is bound afterwards.

var (
	symArity          Obj
	symPropertyVector Obj
	symShenLambdaForm Obj
	symShenDictionary Obj
	symShenDictIndex  Obj
	symShenApp        Obj
	symShenA          Obj
	symShenFailBang   Obj // "shen.fail!" — what (fail) returns; fills never-written vector slots
	symShenTuple      Obj
	symShenPvar       Obj
	symShenS          Obj
	fixnumZero        Obj
	fixnumMinusOne    Obj
	fixnumFortyEight  Obj
	shenAlpha         [128]bool
	shenMisc          [128]bool
)

func init() {
	symArity = MakeSymbol("arity")
	symPropertyVector = MakeSymbol("*property-vector*")
	symShenLambdaForm = MakeSymbol("shen.lambda-form")
	symShenDictionary = MakeSymbol("shen.dictionary")
	symShenDictIndex = MakeSymbol("shen.dict-index")
	symShenApp = MakeSymbol("shen.app")
	symShenA = MakeSymbol("shen.a")
	symShenFailBang = MakeSymbol("shen.fail!")
	symShenTuple = MakeSymbol("shen.tuple")
	symShenPvar = MakeSymbol("shen.pvar")
	symShenS = MakeSymbol("shen.s")
	fixnumZero = MakeInteger(0)
	fixnumMinusOne = MakeInteger(-1)
	fixnumFortyEight = MakeInteger(48)
	BindSymbolFunc(MakeSymbol("_kl.value/or"), MakeNative(nativeValueOr, 2))
	BindSymbolFunc(MakeSymbol("_kl.<-vector/or"), MakeNative(nativeVectorRefOr, 3))

	for c := byte('A'); c <= 'Z'; c++ {
		shenAlpha[c] = true
	}
	for c := byte('a'); c <= 'z'; c++ {
		shenAlpha[c] = true
	}
	// shen.misc? in reader.kl — the non-letter characters that count as
	// "alpha" for analyse-symbol? / analyse-variable?.
	for _, c := range []byte{'=', '-', '*', '/', '+', '_', '?', '$', '!', '@', '~', '.', '>', '<', '&', '%', '\'', '#', '`'} {
		shenAlpha[c] = true
		shenMisc[c] = true
	}
}

// kernelArity replicates (trap-error (get F arity (value *property-vector*))
// (lambda _ -1)): any failure along the way -- unbound *property-vector*, a
// value that is not a shen.dict, no entry for F, no arity attribute -- is
// what the kernel's trap-error would turn into -1. On success it returns the
// stored attribute value unchanged (normally an integer, but `put` accepts
// anything, so no conversion is applied).
func kernelArity(f Obj) Obj {
	if v, ok := propertyLookup(f, symArity); ok {
		return v
	}
	return fixnumMinusOne
}

// propertyLookup is (get Key Attr (value *property-vector*)) with every
// failure folded into ok=false.
func propertyLookup(key, attr Obj) (Obj, bool) {
	pv := mustSymbol(symPropertyVector)
	if pv.value == nil {
		return nil, false
	}
	slots, ok := dictSlots(pv.value)
	if !ok {
		return nil, false
	}
	_, entry := dictEntry(slots, key)
	if entry == nil {
		return nil, false
	}
	a := primAssoc(attr, entry.cdr)
	ok2, p := isPair(a)
	if !ok2 {
		return nil, false
	}
	return p.cdr, true
}

// primArityFast is the native binding for `arity`.
func primArityFast(f Obj) Obj {
	return kernelArity(f)
}

// nativeFn is the native binding for `fn`. The 42.x kernel (reader.kl):
//
//	(cond ((= (arity F) 0) (F))
//	      (true (trap-error (get F shen.lambda-form (value *property-vector*))
//	                        (lambda _ (simple-error (cn "fn: " (shen.app F " is undefined\n" shen.a)))))))
//
// The lambda form is read from the property dict on every call, with no
// cache, so a redefinition through update-lambda-table -- including the
// community 42.0 removal of a stale lambda-form when F is redefined with zero
// or unknown arity -- is observed immediately by (fn F), partial
// application and dynamic application.
func nativeFn(e *ControlFlow) {
	f := e.Get(1)
	if equal(kernelArity(f), fixnumZero) == True {
		// Kernel: ((= (arity F) 0) (F)) -- apply F itself with no arguments.
		e.TailApply(f)
		return
	}
	if v, ok := propertyLookup(f, symShenLambdaForm); ok {
		e.Return(v)
		return
	}
	// (simple-error (cn "fn: " (shen.app F " is undefined\n" shen.a)))
	app := kernelBound("shen.app")
	if app == nil {
		// Sparse kernel (issue #49): fn is installed even when shen.app was
		// lowered away, so fall back to a plain message as nativeGetRaise does.
		panic(MakeError("fn: " + ObjString(f) + " is undefined\n"))
	}
	msg := Call(e, app, f, MakeString(" is undefined\n"), symShenA)
	panic(MakeError("fn: " + mustString(msg)))
}

func kernelBound(name string) Obj {
	return mustSymbol(MakeSymbol(name)).function
}

// restoreCanonicalPrimitive puts the init-registered primitive object back
// on a name the kernel's defun overwrote (or never defined), so the AOT
// HasCanonicalPrimitiveBinding guards see the canonical object again.
func restoreCanonicalPrimitive(name string) {
	primitiveRegistry.mu.RLock()
	canonical, ok := primitiveRegistry.canonical[name]
	primitiveRegistry.mu.RUnlock()
	if ok {
		BindSymbolFunc(MakeSymbol(name), canonical)
	}
}

func canonicalOrMake(name string, arity int, fn interface{}) Obj {
	primitiveRegistry.mu.RLock()
	existing, ok := primitiveRegistry.canonical[name]
	primitiveRegistry.mu.RUnlock()
	if ok {
		return existing
	}
	return MakePrimitive(name, arity, fn)
}

// overridePrimitive rebinds a kernel function to a native primitive whether
// or not the kernel defined the name, so a kernel slice whose KL body was
// dropped (Yggdrasil lower) still gets the binding. Reuses the canonical
// primitive object so InstallKernelFast is idempotent under
// HasCanonicalPrimitiveBinding.
func overridePrimitive(name string, arity int, fn interface{}) {
	BindSymbolFunc(MakeSymbol(name), canonicalOrMake(name, arity, fn))
}

// overrideNative is overridePrimitive for natives that need the ControlFlow
// (symbol?, variable?, thaw, fail, put, get, unput, map). A fresh MakeNative
// object never satisfies HasCanonicalPrimitiveBinding, which is deliberate
// for symbol?/variable?: the canonical PrimIsSymbol/PrimIsVariable are weaker
// type-tag checks than the kernel's analyse-symbol?/analyse-variable?.
func overrideNative(name string, arity int, fn func(*ControlFlow)) {
	BindSymbolFunc(MakeSymbol(name), MakeNative(fn, arity))
}

// ---- predicates ----------------------------------------------------------

func primEmptyp(x Obj) Obj {
	if x == Nil {
		return True
	}
	return False
}

func primBooleanp(x Obj) Obj {
	if x == True || x == False {
		return True
	}
	return False
}

func primVectorp(x Obj) Obj {
	if PrimIsVector(x) != True {
		return False
	}
	slots := mustVector(x)
	if len(slots) == 0 || slots[0] == nil || !IsNumber(slots[0]) {
		return False
	}
	if GetNumber(slots[0]) >= 0 {
		return True
	}
	return False
}

func primTuplep(x Obj) Obj {
	if PrimIsVector(x) != True {
		return False
	}
	slots := mustVector(x)
	if len(slots) == 0 || slots[0] == nil {
		return False
	}
	if slots[0] == symShenTuple {
		return True
	}
	return False
}

func primPvarp(x Obj) Obj {
	if PrimIsVector(x) != True {
		return False
	}
	slots := mustVector(x)
	if len(slots) == 0 || slots[0] == nil {
		return False
	}
	if slots[0] == symShenPvar {
		return True
	}
	return False
}

func shenAlphaRune(r rune) bool {
	if r >= 0 && r < 128 {
		return shenAlpha[r]
	}
	return false
}

func shenDigitRune(r rune) bool {
	return r >= '0' && r <= '9'
}

func analyseSymbolName(s string) bool {
	if s == "" {
		return false
	}
	first := true
	for _, r := range s {
		if first {
			if !shenAlphaRune(r) {
				return false
			}
			first = false
			continue
		}
		if !shenAlphaRune(r) && !shenDigitRune(r) {
			return false
		}
	}
	return !first
}

func analyseVariableName(s string) bool {
	if s == "" {
		return false
	}
	first := true
	for _, r := range s {
		if first {
			if r < 'A' || r > 'Z' {
				return false
			}
			first = false
			continue
		}
		if !shenAlphaRune(r) && !shenDigitRune(r) {
			return false
		}
	}
	return !first
}

func primAnalysSymbolp(s Obj) Obj {
	if !IsString(s) || !analyseSymbolName(mustString(s)) {
		// Kernel raises on a non-+string? argument. A non-string is not a
		// +string, so match that with the same implementation-error text.
		if !IsString(s) || mustString(s) == "" {
			panic(MakeError("implementation error in shen.analyse-symbol?"))
		}
		return False
	}
	return True
}

func primSymbolp(x Obj) Obj {
	switch {
	case x == True || x == False, IsNumber(x), IsString(x), x == Nil:
		return False
	}
	if ok, _ := isPair(x); ok {
		return False
	}
	if PrimIsVector(x) == True {
		return False
	}
	if x == MakeSymbol("{") || x == MakeSymbol("}") || x == MakeSymbol(":") || x == MakeSymbol(";") || x == MakeSymbol(",") {
		return True
	}
	// Kernel then does (trap-error (analyse-symbol? (str V)) false). For a
	// real symbol `str` is the name; anything else stringifies to a form
	// analyse-symbol? rejects (#procedure, #vector, …), so a type-tag check
	// is equivalent and does not need trap-error.
	if IsSymbol(x) && analyseSymbolName(GetSymbol(x)) {
		return True
	}
	return False
}

func numberInRange(n Obj, lo, hi float64) Obj {
	f := mustNumber(n)
	if f >= lo && f <= hi {
		return True
	}
	return False
}

func primDigitp(n Obj) Obj     { return numberInRange(n, 48, 57) }
func primLowercasep(n Obj) Obj { return numberInRange(n, 97, 122) }
func primUppercasep(n Obj) Obj { return numberInRange(n, 65, 90) }

func primMiscp(n Obj) Obj {
	// (element? X <codes>): a non-number is simply not in the list.
	if !IsNumber(n) {
		return False
	}
	f := mustNumber(n)
	if f >= 0 && f < 128 && shenMisc[byte(f)] && float64(byte(f)) == f {
		return True
	}
	return False
}

func primAlphap(n Obj) Obj {
	if primLowercasep(n) == True || primUppercasep(n) == True || primMiscp(n) == True {
		return True
	}
	return False
}

func primPlusStringp(s Obj) Obj {
	if !IsString(s) || mustString(s) == "" {
		return False
	}
	return True
}

func primAlphanumsp(s Obj) Obj {
	if !IsString(s) {
		panic(MakeError("implementation error in shen.alphanums?"))
	}
	str := mustString(s)
	if str == "" {
		return True
	}
	for _, r := range str {
		if !shenAlphaRune(r) && !shenDigitRune(r) {
			return False
		}
	}
	return True
}

func primAnalyseVariablep(s Obj) Obj {
	if !IsString(s) || mustString(s) == "" {
		panic(MakeError("implementation error in shen.analyse-variable?"))
	}
	if analyseVariableName(mustString(s)) {
		return True
	}
	return False
}

func primHdseq(l, x Obj) Obj {
	ok, p := isPair(l)
	if !ok {
		return False
	}
	if equal(p.car, x) == True {
		return True
	}
	return False
}

func primVariablep(x Obj) Obj {
	if x == True || x == False || IsNumber(x) || IsString(x) {
		return False
	}
	if IsSymbol(x) && analyseVariableName(GetSymbol(x)) {
		return True
	}
	return False
}

// ---- constructors / accessors --------------------------------------------

func primAtp(x, y Obj) Obj {
	v := MakeVector(3)
	slots := mustVector(v)
	slots[0] = symShenTuple
	slots[1] = x
	slots[2] = y
	return v
}

func primShenVector(n Obj) Obj {
	// Mirror the kernel body step for step, so that a bad N raises the same
	// primitive error the KL raises:
	//   (let V (absvector (+ N 1))
	//     (address-> V 0 N)
	//     (if (= N 0) V (shen.fillvector V 1 N (fail))))
	f := mustNumber(n)
	v := PrimAbsvector(MakeNumber(f + 1))
	// Kernel stores the original N at slot 0 (the limit); (vector -1) makes a
	// 0-slot absvector and fails here.
	PrimVectorSet(v, fixnumZero, n)
	if f == 0 {
		return v
	}
	slots := mustVector(v)
	// shen.fillvector writes slots 1..N and stops when its counter equals N.
	// A fractional N is never reached, so the counter walks off the end and
	// address-> raises, exactly as the KL does.
	// The kernel's (fail) is the symbol shen.fail!; `...` is only how the
	// printer shows it.
	i := 1
	for float64(i) != f {
		if i >= len(slots) {
			panic(MakeError("index " + strconv.Itoa(i) + " out of range " + strconv.Itoa(len(slots))))
		}
		slots[i] = symShenFailBang
		i++
	}
	slots[i] = symShenFailBang
	return v
}

func primShenVectorRef(v, n Obj) Obj {
	// (if (= N 0) (simple-error ...) (<-address V N)): only an exact 0 is the
	// 0th-element error; anything else, including a fractional or non-number
	// index, is <-address's own error.
	if IsNumber(n) && GetNumber(n) == 0 {
		panic(MakeError("cannot access 0th element of a vector\n"))
	}
	ret := PrimVectorGet(v, n)
	// Kernel: (if (= W (fail)) (simple-error "vector element not found\n") W)
	if ret == symShenFailBang {
		panic(MakeError("vector element not found\n"))
	}
	return ret
}

func primShenVectorSet(v, n, x Obj) Obj {
	if IsNumber(n) && GetNumber(n) == 0 {
		panic(MakeError("cannot access 0th element of a vector\n"))
	}
	return PrimVectorSet(v, n, x)
}

func primLimit(v Obj) Obj {
	return PrimVectorGet(v, fixnumZero)
}

func nativeFail(e *ControlFlow) {
	e.Return(symShenFailBang)
}

func primFst(v Obj) Obj {
	return PrimVectorGet(v, MakeInteger(1))
}

func primSnd(v Obj) Obj {
	return PrimVectorGet(v, MakeInteger(2))
}

func primHdstr(s Obj) Obj {
	return PrimPos(s, fixnumZero)
}

func primByteToDigit(n Obj) Obj {
	return PrimNumberSubtract(n, fixnumFortyEight)
}

func nativeThaw(e *ControlFlow) {
	e.TailApply(e.Get(1))
}

func nativeValueOr(e *ControlFlow) {
	sym := e.Get(1)
	if IsSymbol(sym) {
		if v := mustSymbol(sym).value; v != nil {
			e.Return(v)
			return
		}
	}
	e.TailApply(e.Get(2))
}

func nativeVectorRefOr(e *ControlFlow) {
	v, n, thunk := e.Get(1), e.Get(2), e.Get(3)
	if PrimIsVector(v) != True || !IsNumber(n) {
		e.TailApply(thunk)
		return
	}
	f := GetNumber(n)
	if !isPreciseInteger(f) || !fitsInt(f) {
		e.TailApply(thunk)
		return
	}
	off := int(f)
	slots := mustVector(v)
	if off == 0 || off < 0 || off >= len(slots) {
		e.TailApply(thunk)
		return
	}
	ret := slots[off]
	if ret == nil {
		ret = undefined
	}
	// An unassigned slot holds what (fail) returned when the vector was
	// built, and that is shen.fail! in every world: the native vector, the
	// kernel's own KL vector (cmd/kl and the equivalence harness boot the KL
	// kernel without the natives) and the compiled kernel. Before the native
	// filler agreed with the kernel's, a KL-built property vector handed
	// shen.fail! back as a present value here and the kernel's put died in
	// shen.change-pointer-value (issue #46); the two-filler tolerance that
	// patched that went with issue #54, since it misread the ordinary symbol
	// `...` as absent.
	if ret == symShenFailBang {
		e.TailApply(thunk)
		return
	}
	e.Return(ret)
}

// ---- lists ---------------------------------------------------------------

func primLength(x Obj) Obj {
	n := 0
	for x != Nil {
		ok, p := isPair(x)
		if !ok {
			// Kernel length-h does (tl V) which is mustPair.
			panic(MakeError("mustPair"))
		}
		x = p.cdr
		n++
	}
	return MakeInteger(n)
}

func primReverse(x Obj) Obj {
	acc := Nil
	for x != Nil {
		ok, p := isPair(x)
		if !ok {
			panic(MakeError("attempt to reverse a non-list\n"))
		}
		acc = cons(p.car, acc)
		x = p.cdr
	}
	return acc
}

func primAppend(x, y Obj) Obj {
	if x == Nil {
		return y
	}
	var elems []Obj
	for x != Nil {
		ok, p := isPair(x)
		if !ok {
			panic(MakeError("attempt to append a non-list"))
		}
		elems = append(elems, p.car)
		x = p.cdr
	}
	acc := y
	for i := len(elems) - 1; i >= 0; i-- {
		acc = cons(elems[i], acc)
	}
	return acc
}

func primElementp(x, l Obj) Obj {
	for l != Nil {
		ok, p := isPair(l)
		if !ok {
			panic(MakeError("attempt to find an element in a non-list\n"))
		}
		if equal(x, p.car) == True {
			return True
		}
		l = p.cdr
	}
	return False
}

func primAssoc(x, l Obj) Obj {
	for l != Nil {
		ok, p := isPair(l)
		if !ok {
			panic(MakeError("attempt to search a non-list with assoc\n"))
		}
		entry := p.car
		if ok, ep := isPair(entry); ok && equal(x, ep.car) == True {
			return entry
		}
		l = p.cdr
	}
	return Nil
}

// ---- property dict get/put ----------------------------------------------
//
// The 42.x kernel keeps properties in a shen.dict (dict.kl): an absvector
//
//	slot 0: shen.dictionary   slot 1: capacity   slot 2: count
//	slot 3+i: a bucket, an alist of (Key . Attrs); dictBucketIndex picks i
//
// where Attrs is itself an alist of (Attr . Value). put/get/unput (sys.kl)
// are thin wrappers over shen.<-dict / shen.dict-> and shen.assoc-set /
// shen.assoc-rm; the natives below do the same steps without the per-call
// trap-error closures, keeping the count in slot 2 exactly as
// shen.dict-update-count does.

func isAbsvector(o Obj) bool {
	return o != nil && !isFixnum(o) && *o == scmHeadVector
}

// dictSlots returns the slots of D when it is a well-formed shen.dict.
func dictSlots(d Obj) ([]Obj, bool) {
	if !isAbsvector(d) {
		return nil, false
	}
	slots := mustVector(d)
	if len(slots) < 4 || slots[0] != symShenDictionary || slots[1] == nil || !IsNumber(slots[1]) {
		return nil, false
	}
	return slots, true
}

// mustDict is dictSlots for the raising paths. A non-dict argument is a bug
// in the caller (the kernel only ever passes *property-vector*); the kernel
// would fail somewhere inside <-address, so any error will do.
func mustDict(d Obj) []Obj {
	slots, ok := dictSlots(d)
	if !ok {
		panic(MakeError("not a dictionary"))
	}
	return slots
}

// dictBucketIndex is the slot the loaded kernel's dict.kl would use for key.
// A kernel with shen.dict-index (43.5 on) puts it in (+ 3 (shen.dict-index D
// Key)): the hash is taken with a limit one past the capacity, buckets count
// from 0, and a hash outside (0, capacity] selects bucket 0. Without it (a
// slice shaken from an earlier kernel, such as 43.4) the slot is
// (+ 3 (hash Key (shen.dict-capacity D))). A shaken 43.5+ slice that dropped
// shen.dict-index also dropped every KL dictionary operation, which calls it,
// so only the natives index its dictionaries and either rule serves.
func dictBucketIndex(slots []Obj, key Obj) int {
	capacity := GetInteger(slots[1])
	i := 3
	if mustSymbol(symShenDictIndex).function == nil {
		i += GetInteger(PrimHash(key, slots[1]))
	} else if h := GetInteger(PrimHash(key, MakeInteger(capacity+1))); h > 0 && h <= capacity {
		i += h - 1
	}
	if i >= len(slots) {
		panic(MakeError("dict bucket out of range"))
	}
	return i
}

// dictEntry finds Key's (Key . Attrs) entry; nil when absent (shen.<-dict
// raises there).
func dictEntry(slots []Obj, key Obj) (int, *scmPair) {
	i := dictBucketIndex(slots, key)
	b := slots[i]
	for b != nil {
		ok, p := isPair(b)
		if !ok {
			break
		}
		if eok, ep := isPair(p.car); eok && equal(key, ep.car) == True {
			return i, ep
		}
		b = p.cdr
	}
	return i, nil
}

// assocSet is shen.assoc-set: replace the value of K in an alist, keeping its
// position, or append (K . V) at the end.
func assocSet(k, v, l Obj) Obj {
	if l == Nil {
		return cons(cons(k, v), Nil)
	}
	ok, p := isPair(l)
	if !ok {
		panic(MakeError("partial function shen.assoc-set"))
	}
	if eok, ep := isPair(p.car); eok && equal(k, ep.car) == True {
		return cons(cons(ep.car, v), p.cdr)
	}
	return cons(p.car, assocSet(k, v, p.cdr))
}

// assocRm is shen.assoc-rm: drop the first entry for K.
func assocRm(k, l Obj) Obj {
	if l == Nil {
		return Nil
	}
	ok, p := isPair(l)
	if !ok {
		panic(MakeError("partial function shen.assoc-rm"))
	}
	if eok, ep := isPair(p.car); eok && equal(k, ep.car) == True {
		return p.cdr
	}
	return cons(p.car, assocRm(k, p.cdr))
}

func listLen(l Obj) int {
	n := 0
	for {
		ok, p := isPair(l)
		if !ok {
			return n
		}
		n++
		l = p.cdr
	}
}

// dictStore is shen.dict-> D Key Attrs: assoc-set the bucket, store it and
// adjust the count by the change in bucket length.
func dictStore(slots []Obj, key, attrs Obj) {
	i := dictBucketIndex(slots, key)
	old := slots[i]
	if old == nil {
		old = Nil
	}
	nb := assocSet(key, attrs, old)
	slots[i] = nb
	if d := listLen(nb) - listLen(old); d != 0 {
		slots[2] = PrimNumberAdd(MakeInteger(d), slots[2])
	}
}

func dictAttrs(slots []Obj, key Obj) Obj {
	_, entry := dictEntry(slots, key)
	if entry == nil {
		return Nil
	}
	return entry.cdr
}

func nativePut(e *ControlFlow) {
	key, attr, val, d := e.Get(1), e.Get(2), e.Get(3), e.Get(4)
	slots := mustDict(d)
	dictStore(slots, key, assocSet(attr, val, dictAttrs(slots, key)))
	e.Return(val)
}

func nativeUnput(e *ControlFlow) {
	key, attr, d := e.Get(1), e.Get(2), e.Get(3)
	slots := mustDict(d)
	dictStore(slots, key, assocRm(attr, dictAttrs(slots, key)))
	e.Return(key)
}

func nativeGet(e *ControlFlow) {
	key, attr, d := e.Get(1), e.Get(2), e.Get(3)
	slots, ok := dictSlots(d)
	if !ok {
		nativeGetRaise(e, key, attr, true)
		return
	}
	_, entry := dictEntry(slots, key)
	if entry == nil {
		nativeGetRaise(e, key, attr, true)
		return
	}
	a := primAssoc(attr, entry.cdr)
	ok, p := isPair(a)
	if !ok {
		nativeGetRaise(e, key, attr, false)
		return
	}
	e.Return(p.cdr)
}

func primHeadShen(x Obj) Obj {
	ok, p := isPair(x)
	if !ok {
		panic(MakeError("head expects a non-empty list\n"))
	}
	return p.car
}

func primTailShen(x Obj) Obj {
	ok, p := isPair(x)
	if !ok {
		panic(MakeError("tail expects a non-empty list\n"))
	}
	return p.cdr
}

// nativeNth mirrors the kernel's nth including its error: the kernel counts N
// down and drops heads until the list runs out, so the message names what is
// left, formatted by shen.app in shen.a mode:
//
//	(cond ((and (= 1 N) (cons? L)) (hd L))
//	      ((cons? L) (nth (- N 1) (tl L)))
//	      (true (simple-error (cn "nth applied to " (shen.app N (cn ", " (shen.app L "\n" shen.a)) shen.a)))))
//
// The error path calls back into KL, so nth is a ControlFlow native like
// nativeGetRaise; a kernel without shen.app gets a Go-formatted fallback.
func nativeNth(e *ControlFlow) {
	n, l := e.Get(1), e.Get(2)
	one := MakeInteger(1)
	for {
		ok, p := isPair(l)
		if !ok {
			break
		}
		if equal(one, n) == True {
			e.Return(p.car)
			return
		}
		n = PrimNumberSubtract(n, one)
		l = p.cdr
	}
	app := kernelBound("shen.app")
	if app == nil {
		panic(MakeError("nth applied to " + ObjString(n) + ", " + ObjString(l) + "\n"))
	}
	inner := Call(e, app, l, MakeString("\n"), symShenA)
	msg := Call(e, app, n, PrimStringConcat(MakeString(", "), inner), symShenA)
	panic(MakeError("nth applied to " + mustString(msg)))
}

func primBoundp(x Obj) Obj {
	if primSymbolp(x) != True {
		return False
	}
	v := mustSymbol(x).value
	if v == nil || v == MakeSymbol("shen.this-symbol-is-unbound") {
		return False
	}
	return True
}

func primConcat(x, y Obj) Obj {
	return PrimIntern(PrimStringConcat(PrimStr(x), PrimStr(y)))
}

func primAbs(x Obj) Obj {
	f := mustNumber(x)
	if f > 0 {
		return x
	}
	return MakeNumber(-f)
}

func primPosint(x Obj) Obj {
	if PrimIsInteger(x) == True && GetNumber(x) >= 0 {
		return True
	}
	return False
}

func primSum(l Obj) Obj {
	if l == Nil {
		return MakeInteger(0)
	}
	total := 0.0
	for l != Nil {
		ok, p := isPair(l)
		if !ok {
			panic(MakeError("attempt to sum a non-list\n"))
		}
		total += mustNumber(p.car)
		l = p.cdr
	}
	return MakeNumber(total)
}

func primAdjoin(x, l Obj) Obj {
	if primElementp(x, l) == True {
		return l
	}
	return cons(x, l)
}

func primRemove(x, l Obj) Obj {
	acc := Nil
	for l != Nil {
		ok, p := isPair(l)
		if !ok {
			panic(MakeError("implementation error in shen.remove-h"))
		}
		if equal(x, p.car) != True {
			acc = cons(p.car, acc)
		}
		l = p.cdr
	}
	return primReverse(acc)
}

func primStringToSymbol(s Obj) Obj {
	w := PrimIntern(s)
	if primSymbolp(w) == True {
		return w
	}
	// (shen.app S " to a symbol" shen.s) prints the string quoted.
	panic(MakeError("cannot intern \"" + mustString(s) + "\" to a symbol"))
}

func primStringToBytes(s Obj) Obj {
	str := mustString(s)
	if str == "" {
		return Nil
	}
	runes := []rune(str)
	acc := Nil
	for i := len(runes) - 1; i >= 0; i-- {
		acc = cons(MakeInteger(int(runes[i])), acc)
	}
	return acc
}

func primProtect(x Obj) Obj { return x }

func nativeMap(e *ControlFlow) {
	f, l := e.Get(1), e.Get(2)
	var out []Obj
	for l != Nil {
		ok, p := isPair(l)
		if !ok {
			// 42.x: (true (shen.f-error shen.map-h)), which prints the
			// partial-function report (and the track prompt) before
			// raising. The elements already mapped were applied, as in the
			// kernel's accumulator loop.
			if fe := kernelBound("shen.f-error"); fe != nil {
				e.TailApply(fe, MakeSymbol("shen.map-h"))
				return
			}
			panic(MakeError("partial function shen.map-h"))
		}
		out = append(out, Call(e, f, p.car))
		l = p.cdr
	}
	acc := Nil
	for i := len(out) - 1; i >= 0; i-- {
		acc = cons(out[i], acc)
	}
	e.Return(acc)
}

func primUnion(a, b Obj) Obj {
	var extra []Obj
	for a != Nil {
		ok, p := isPair(a)
		if !ok {
			panic(MakeError("attempt to find the union with a non-list\n"))
		}
		if primElementp(p.car, b) != True {
			extra = append(extra, p.car)
		}
		a = p.cdr
	}
	acc := b
	for i := len(extra) - 1; i >= 0; i-- {
		acc = cons(extra[i], acc)
	}
	return acc
}

func primIntersection(a, b Obj) Obj {
	acc := Nil
	for a != Nil {
		ok, p := isPair(a)
		if !ok {
			panic(MakeError("attempt to find the intersection with a non-list\n"))
		}
		if primElementp(p.car, b) == True {
			acc = cons(p.car, acc)
		}
		a = p.cdr
	}
	return primReverse(acc)
}

func primDifference(a, b Obj) Obj {
	acc := Nil
	for a != Nil {
		ok, p := isPair(a)
		if !ok {
			panic(MakeError("attempt to find the difference with a non-list\n"))
		}
		if primElementp(p.car, b) != True {
			acc = cons(p.car, acc)
		}
		a = p.cdr
	}
	return primReverse(acc)
}

func nativeGetRaise(e *ControlFlow, key, attr Obj, noAttrs bool) {
	app := kernelBound("shen.app")
	if app == nil {
		if noAttrs {
			panic(MakeError("has no attributes"))
		}
		panic(MakeError("attribute not found"))
	}
	if noAttrs {
		inner := Call(e, app, attr, MakeString("\n"), symShenS)
		msg := Call(e, app, key, PrimStringConcat(MakeString(" has no attributes: "), inner), symShenA)
		panic(MakeError(mustString(msg)))
	}
	inner := Call(e, app, key, MakeString("\n"), symShenS)
	mid := Call(e, app, attr, PrimStringConcat(MakeString(" not found for "), inner), symShenS)
	panic(MakeError("attribute " + mustString(mid)))
}

// InstallKernelFast rebinds hot kernel functions to the natives above. Every
// rebinding happens on any kernel, including one whose defuns were lowered
// away (issue #49) and an empty symbol table. kl.BootKernel and cmd/shen call
// it once every module is loaded, before shen.initialise; cmd/yggdrasil-build
// calls it after each kernel chunk, because a later chunk's own (defun …) of
// a rebound name overwrites the native until the next call restores it. The
// natives read *property-vector* at call time, not at install time.
//
// Every rebinding here is audited against the kernel's KL definition by
// TestEquivTable (equiv_test.go), which parses this function's body and writes
// the verdicts to kl/equiv.json; adding or removing a rebinding fails that test
// until the table is regenerated.
func InstallKernelFast() {
	// Its own rebindings (thaw, the Prolog group, ...) are boot, not a user
	// rebinding a factoriser dependency: a second call must not turn
	// factorising off. armPrologNatives arms it again at the end. A rebinding
	// that already stopped factorising stays in force (factorBroken).
	lowerMu.Lock()
	factorArmed = false
	lowerMu.Unlock()
	BindSymbolFunc(symArity, canonicalOrMake("arity", 1, primArityFast))
	BindSymbolFunc(MakeSymbol("fn"), MakeNative(nativeFn, 1))

	// Re-enable AOT HasCanonicalPrimitiveBinding fast paths. PrimIsInteger
	// also terminates on +-Inf/NaN, which the kernel magless loop does not.
	restoreCanonicalPrimitive("not")
	restoreCanonicalPrimitive("integer?")

	overridePrimitive("empty?", 1, primEmptyp)
	overridePrimitive("boolean?", 1, primBooleanp)
	overridePrimitive("vector?", 1, primVectorp)
	overridePrimitive("tuple?", 1, primTuplep)
	overridePrimitive("shen.pvar?", 1, primPvarp)
	// symbol? and variable? already have canonical primitives (PrimIsSymbol /
	// PrimIsVariable) registered at init. Those are type-tag checks and do
	// not match the kernel (analyse-symbol?/analyse-variable?). Bind a new
	// native rather than restoreCanonical / overridePrimitive, which would
	// reinstall the weaker primitive and trip HasCanonicalPrimitiveBinding.
	overrideDirect("symbol?", 1, func(_ *ControlFlow, x Obj) Obj { return primSymbolp(x) })
	overrideDirect("variable?", 1, func(_ *ControlFlow, x Obj) Obj { return primVariablep(x) })
	overridePrimitive("shen.analyse-symbol?", 1, primAnalysSymbolp)
	overridePrimitive("shen.analyse-variable?", 1, primAnalyseVariablep)
	overridePrimitive("shen.digit?", 1, primDigitp)
	overridePrimitive("shen.lowercase?", 1, primLowercasep)
	overridePrimitive("shen.uppercase?", 1, primUppercasep)
	overridePrimitive("shen.misc?", 1, primMiscp)
	overridePrimitive("shen.alpha?", 1, primAlphap)
	overridePrimitive("shen.alphanums?", 1, primAlphanumsp)
	overridePrimitive("shen.+string?", 1, primPlusStringp)
	overridePrimitive("shen.hds=?", 2, primHdseq)

	overridePrimitive("@p", 2, primAtp)
	overridePrimitive("vector", 1, primShenVector)
	overridePrimitive("<-vector", 2, primShenVectorRef)
	overridePrimitive("vector->", 3, primShenVectorSet)
	overridePrimitive("limit", 1, primLimit)
	overridePrimitive("fst", 1, primFst)
	overridePrimitive("snd", 1, primSnd)
	overridePrimitive("hdstr", 1, primHdstr)
	overridePrimitive("shen.byte->digit", 1, primByteToDigit)

	overrideDirect("thaw", 1, nativeThawDirect)
	stdThaw = mustSymbol(MakeSymbol("thaw")).function
	stdFactor = mustSymbol(MakeSymbol("shen.factor")).function
	overrideDirect("fail", 0, nativeFailDirect)

	overridePrimitive("length", 1, primLength)
	overridePrimitive("reverse", 1, primReverse)
	overridePrimitive("append", 2, primAppend)
	overridePrimitive("element?", 2, primElementp)
	overridePrimitive("assoc", 2, primAssoc)

	overrideNative("put", 4, nativePut)
	overrideNative("get", 3, nativeGet)
	overrideNative("unput", 3, nativeUnput)

	overridePrimitive("head", 1, primHeadShen)
	overridePrimitive("tail", 1, primTailShen)
	overrideNative("nth", 2, nativeNth)
	overridePrimitive("bound?", 1, primBoundp)
	overridePrimitive("concat", 2, primConcat)
	overridePrimitive("==", 2, PrimEqual)
	overridePrimitive("shen.abs", 1, primAbs)
	overridePrimitive("shen.posint?", 1, primPosint)
	overridePrimitive("sum", 1, primSum)
	overridePrimitive("adjoin", 2, primAdjoin)
	overridePrimitive("remove", 2, primRemove)
	overridePrimitive("string->symbol", 1, primStringToSymbol)
	overridePrimitive("shen.string->bytes", 1, primStringToBytes)
	overridePrimitive("protect", 1, primProtect)
	overridePrimitive("union", 2, primUnion)
	overridePrimitive("intersection", 2, primIntersection)
	overridePrimitive("difference", 2, primDifference)
	overrideNative("map", 2, nativeMap)

	overrideProlog("shen.lazyderef", 2, nativeLazyderef)
	overrideProlog("shen.deref", 2, nativeDeref)
	overrideProlog("shen.bindv", 3, nativeBindv)
	overrideProlog("shen.unwind", 3, nativeUnwind)
	overrideProlog("shen.bind!", 4, nativeBindBang)
	overrideProlog("shen.make-prolog-variable", 1, nativeMakePvar)
	overrideProlog("shen.nextticket", 2, nativeNextticket)
	overrideProlog("shen.newpv", 1, nativeNewpv)
	overrideProlog("shen.gc", 2, nativeGc)
	overrideProlog("shen.ticket-number", 1, nativeTicketNumber)
	overrideProlog("shen.decrement-ticket", 2, nativeDecrementTicket)
	overrideProlog("shen.unlocked?", 1, nativeUnlockedp)
	overrideProlog("shen.incinfs", 0, nativeIncinfs)
	overrideProlog("shen.occurs-check?", 2, nativeOccursCheck)
	overrideProlog("shen.lzy=", 4, nativeLzyEq)
	overrideProlog("shen.lzy=!", 4, nativeLzyEqBang)
	overrideProlog("is", 6, nativeIs)
	overrideProlog("is!", 6, nativeIsBang)
	armPrologNatives()
}
