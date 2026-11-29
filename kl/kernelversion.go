package kl

import (
	"fmt"
	"os"
	"strings"
)

// SupportedKernels lists the ShenOSKernel versions this tree carries, one
// directory each under kernel/, newest first. A new kernel is added here, with
// its directory, its generated modules and its default (see README.md,
// "Kernels").
var SupportedKernels = []string{"43.7", "43.4"}

// KernelVersion is the selected kernel: $SHEN_KERNEL when set, otherwise the
// version this program was built for (43.7, or the one named by a
// -tags shen<version> build). Anything outside SupportedKernels is an error.
//
// It selects the KLambda that is loaded from source at boot. A kernel compiled
// into a binary (cmd/shen) is fixed by the build tag alone.
func KernelVersion() (string, error) {
	v := os.Getenv("SHEN_KERNEL")
	if v == "" {
		return BuildKernel, nil
	}
	for _, s := range SupportedKernels {
		if v == s {
			return v, nil
		}
	}
	return "", fmt.Errorf("unknown kernel SHEN_KERNEL=%q (supported: %s)", v, strings.Join(SupportedKernels, ", "))
}
