package main

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestLoginShell(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	if err := os.WriteFile(filepath.Join(bin, "getent"), []byte("#!/bin/sh\necho 'user:x:1:1::/home/user:/bin/fish'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SHELL", "/bin/bash")
	if got := loginShell(t.Context()); got != "/bin/bash" {
		t.Fatalf("SHELL: %q", got)
	}
	t.Setenv("SHELL", "")
	if runtime.GOOS == "darwin" {
		if got := loginShell(t.Context()); got != "/bin/zsh" {
			t.Fatalf("macOS fallback: %q", got)
		}
		return
	}
	if got := loginShell(t.Context()); got != "/bin/fish" {
		t.Fatalf("getent: %q", got)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if got := loginShell(ctx); got != "/bin/sh" {
		t.Fatalf("canceled lookup: %q", got)
	}
}

func TestFinderFallback(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS only")
	}
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	script := `#!/bin/sh
test "$#" -eq 3 && test "$1" = -a && test "$2" = Finder && test "$3" = "/a folder"
`
	if err := os.WriteFile(filepath.Join(bin, "open"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := macApp("Finder").open("/a folder"); err != nil {
		t.Fatal(err)
	}
}
