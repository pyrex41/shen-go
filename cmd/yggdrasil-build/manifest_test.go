package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// parseWithStderr runs parseManifest on a manifest with the given extra lines
// and returns what it wrote to stderr.
func parseWithStderr(t *testing.T, lines string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "yggdrasil.manifest.txt"), []byte(lines+"kernel=kernel.kl\n"), 0644); err != nil {
		t.Fatal(err)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = w
	_, parseErr := parseManifest(dir)
	os.Stderr = old
	w.Close()
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(out), parseErr
}

func TestManifestVersion(t *testing.T) {
	for _, lines := range []string{"", "manifest-version=1\n", "manifest-version=2\n", "manifest-version=3\n", "manifest-version=4\n"} {
		if _, err := parseWithStderr(t, lines); err != nil {
			t.Errorf("%q: %v", lines, err)
		}
	}
	for _, v := range []string{"0", "5", "", "four"} {
		_, err := parseWithStderr(t, "manifest-version="+v+"\n")
		if err == nil || !strings.Contains(err.Error(), "unknown manifest-version") {
			t.Errorf("manifest-version=%q: got error %v, want unknown manifest-version", v, err)
		}
	}
}

func TestKernelVersionOnlyWarns(t *testing.T) {
	for version, warns := range map[string]bool{"43.7": false, "43.4": false, "43.2": true, "44.0": true} {
		out, err := parseWithStderr(t, "kernel-version="+version+"\n")
		if err != nil {
			t.Errorf("kernel-version=%s: %v", version, err)
		}
		if got := strings.Contains(out, "warning: kernel-version "+version); got != warns {
			t.Errorf("kernel-version=%s: warned %v, want %v (stderr %q)", version, got, warns, out)
		}
	}
}
