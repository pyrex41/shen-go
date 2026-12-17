package kl

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestKernelVersionSelection(t *testing.T) {
	t.Setenv("SHEN_KERNEL", "")
	if v, err := KernelVersion(); err != nil || v != BuildKernel {
		t.Errorf("unset: %q, %v; want %q", v, err, BuildKernel)
	}
	for _, want := range SupportedKernels {
		t.Setenv("SHEN_KERNEL", want)
		dir, err := FindKernelDir(".")
		if err != nil {
			t.Fatalf("%s: %v", want, err)
		}
		if got := filepath.Base(filepath.Dir(dir)); got != want {
			t.Errorf("SHEN_KERNEL=%s found %s", want, dir)
		}
	}
	t.Setenv("SHEN_KERNEL", "41.1")
	_, err := FindKernelDir(".")
	if err == nil || !strings.Contains(err.Error(), "supported: "+strings.Join(SupportedKernels, ", ")) {
		t.Errorf("unknown version: error %v, want one listing the supported kernels", err)
	}
}
