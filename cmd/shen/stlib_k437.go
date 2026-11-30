//go:build !shen43.4

package main

import (
	"embed"
	"errors"
	"io/fs"
	"strings"
)

// The StLib of the 43.7 build: the vendored S42 sources with the files under
// stlib43.7 in place of their namesakes (see stlib/PROVENANCE.md).
//
//go:embed stlib43.7
var stlibOverlayFS embed.FS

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

func stlibRead(name string) ([]byte, error) {
	data, err := stlibOverlayFS.ReadFile("stlib43.7" + strings.TrimPrefix(name, "stlib"))
	if errors.Is(err, fs.ErrNotExist) {
		return stlibFS.ReadFile(name)
	}
	return data, err
}
