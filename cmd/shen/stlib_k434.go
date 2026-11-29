//go:build shen43.4

package main

// The StLib of the 43.4 build: the vendored S42 sources, unchanged.

// stlibInstallOrder mirrors Lib/StLib/install.shen. Order is load-bearing:
// each Maths/Strings/Vectors macros file and every .dtype must precede the
// sources that use them, and package-stlib.shen (which unions the sub-package
// externals into the `stlib` package) comes last.
var stlibInstallOrder = []string{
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

// stlibSystemf is the tail of S42's install.shen.
const stlibSystemf = "(let External (external stlib) ExternalF (filter (/. X (> (arity X) -1)) External) Systemf (map (fn systemf) ExternalF) ok)"

func stlibRead(name string) ([]byte, error) { return stlibFS.ReadFile(name) }
