package main

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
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

func TestOpenFolderError(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	task := &Task{Dir: "/checkout", WS: &Workspace{Worktree: bin, Sub: "a folder"}}
	if err := os.Mkdir(task.WS.Dir(), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("WANT_DIR", task.WS.Dir())
	script := `#!/bin/sh
if [ "$1" = "-a" ]; then shift 2; fi
test "$#" -eq 1 && test "$1" = "$WANT_DIR" || exit 1
exit 23
`
	if err := os.WriteFile(filepath.Join(bin, "open"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	updates := make(chan func(), 1)
	b := &board{update: func(f func()) { updates <- f }}
	b.openFolder(task, launcher{Name: "Editor", bin: "open"})
	select {
	case update := <-updates:
		update()
	case <-time.After(5 * time.Second):
		t.Fatal("missing open error")
	}
	if len(task.Log) != 1 || task.Log[0] != "✗ opening it in Editor: exit status 23" {
		t.Fatalf("open error: %q", task.Log)
	}
}
