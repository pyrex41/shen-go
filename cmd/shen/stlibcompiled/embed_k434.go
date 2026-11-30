//go:build shen43.4

package stlibcompiled

import _ "embed"

// Macros is the 43.4 build's counterpart of the declaration in embed.go.
//
//go:embed macros_k434.shen
var Macros string
