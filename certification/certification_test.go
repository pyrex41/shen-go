// Package certification runs the CANONICAL Shen kernel test suite — the official
// ShenOSKernel acceptance tests shipped under kernel/<version>/tests (runme.shen ->
// harness.shen + kerneltests.shen). This is the external bar for "Certified" on
// shen-language.github.io; it is NOT part of our own test coverage.
//
// Keep this package isolated from our unit tests (which live in package kl and
// cmd/shen) so it is unambiguous that:
//
//   - this suite passes the canonical Shen language tests of each supported kernel, and
//   - our own Go unit tests are a separate, additional thing.
//
// Run just the certification:   make certify   (or: go test ./certification/)
// Run just our unit tests:       make test
// Plain `go test ./...` runs both.
package certification

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/pyrex41/shen-go/kl"
)

// Expected totals are reviewed independently of the candidate run.
func expectedCounts(t *testing.T) (string, string) {
	t.Helper()
	data, err := os.ReadFile("../kernel/pins.tsv")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 4 && fields[0] == kl.BuildKernel {
			return fields[2], fields[3]
		}
	}
	t.Fatalf("missing suite counts for %s", kl.BuildKernel)
	return "", ""
}

// TestKernelCertification builds the shen binary and runs the canonical kernel
// suite of the kernel under test, asserting a clean 100% pass rate (see expectedCounts).
//
// Loading in the suite is relative to the process working directory (the native
// reader ignores *home-directory*), so the binary runs with its CWD set to
// kernel/tests. It exits on stdin EOF (see cmd/shen repl), so no input draining
// or process kill is needed.
//
// This is an integration test (~10s: it builds and runs the binary). Skip it
// with `go test -short`.
func TestKernelCertification(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping canonical kernel certification suite in -short mode")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 240*time.Second)
	defer cancel()

	// Build the binary into a temp dir.
	bin := filepath.Join(t.TempDir(), "shen")
	build := exec.CommandContext(ctx, "go", "build", "-o", bin, "../cmd/shen")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("failed to build shen: %v\n%s", err, out)
	}

	testsDir := filepath.Join(suiteCopy(t), "tests")

	cmd := exec.CommandContext(ctx, bin)
	cmd.Dir = testsDir
	cmd.Stdin = strings.NewReader(`(load "runme.shen")` + "\n")

	output, err := cmd.CombinedOutput()
	out := string(output)
	if ctx.Err() == context.DeadlineExceeded {
		t.Fatalf("kernel suite did not finish before timeout; output tail:\n%s", tail(out, 40))
	}
	if err != nil {
		t.Fatalf("shen exited with error: %v\noutput tail:\n%s", err, tail(out, 40))
	}

	// Every report section ends with a cumulative "failed ... N". Any N>=1 is a
	// regression against the canonical suite.
	if m := regexp.MustCompile(`failed \.\.\. [1-9]`).FindString(out); m != "" {
		t.Fatalf("kernel suite reported failures (%q); output tail:\n%s", m, tail(out, 40))
	}
	if !strings.Contains(out, "pass rate ... 100%") {
		t.Fatalf("did not find a 100%% pass rate; output tail:\n%s", tail(out, 40))
	}
	kernelCount, _ := expectedCounts(t)
	if want := "passed ... " + kernelCount + "\n"; !strings.Contains(out, want) {
		t.Fatalf("did not find %q; output tail:\n%s", want, tail(out, 40))
	}
	if !strings.Contains(out, "failed ... 0") {
		t.Fatalf("did not find a clean 'failed ... 0' report; output tail:\n%s", tail(out, 40))
	}
}

// TestExtensionCertification runs the kernel's optional extension suite
// (kernel/<version>/tests/extensions). It reports through its own harness
// and its own "passed ... N / failed ... N" lines, and raises at the end when one
// fails, so all three are checked: a run that loads less, or stops early, must
// not pass by having failed nothing. Paths in the suite are relative to the kernel directory.
func TestExtensionCertification(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping kernel extension suite in -short mode")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 240*time.Second)
	defer cancel()

	bin := filepath.Join(t.TempDir(), "shen")
	build := exec.CommandContext(ctx, "go", "build", "-o", bin, "../cmd/shen")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("failed to build shen: %v\n%s", err, out)
	}

	kernelDir := suiteCopy(t)
	cmd := exec.CommandContext(ctx, bin, "script", "tests/extensions/runme.shen")
	cmd.Dir = kernelDir
	output, err := cmd.CombinedOutput()
	out := string(output)
	if ctx.Err() == context.DeadlineExceeded {
		t.Fatalf("extension suite did not finish before timeout; output tail:\n%s", tail(out, 40))
	}
	if err != nil {
		t.Fatalf("shen exited with error: %v\noutput tail:\n%s", err, tail(out, 40))
	}
	if strings.Contains(out, "not ok - ") {
		t.Fatalf("extension suite reported a failure; output tail:\n%s", tail(out, 40))
	}
	_, extensionCount := expectedCounts(t)
	want := "passed ... " + extensionCount + "\n"
	if !strings.Contains(out, want) || !strings.Contains(out, "failed ... 0\n") {
		t.Fatalf("did not find %q and 'failed ... 0'; output tail:\n%s", want, tail(out, 40))
	}
}

// tail returns the last n lines of s, for compact failure messages.
func tail(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// The extension suite writes warnings.tmp. Keep test output out of the
// vendored release so subsequent upgrades can verify it byte for byte.
func suiteCopy(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, name := range []string{"tests", "extensions"} {
		src := filepath.Join("..", "kernel", kl.BuildKernel, name)
		if err := os.CopyFS(filepath.Join(root, name), os.DirFS(src)); err != nil {
			t.Fatalf("copying %s: %v", src, err)
		}
	}
	return root
}
