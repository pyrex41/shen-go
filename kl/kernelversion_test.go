package kl

import (
	"os"
	"path/filepath"
	"slices"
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

func TestKernelInventory(t *testing.T) {
	data, err := os.ReadFile("../kernel/pins.tsv")
	if err != nil {
		t.Fatal(err)
	}
	var pinned []string
	for _, row := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		fields := strings.Fields(row)
		if len(fields) != 4 || slices.Contains(pinned, fields[0]) {
			t.Fatalf("invalid kernel pin %q", row)
		}
		pinned = append(pinned, fields[0])
	}
	if !slices.Equal(pinned, SupportedKernels) {
		t.Fatalf("Go selectors %v disagree with pins %v", SupportedKernels, pinned)
	}
	if selected := os.Getenv("SHEN_KERNEL"); selected != "" && selected != BuildKernel {
		t.Fatalf("selected %s but compiled %s", selected, BuildKernel)
	}
}
