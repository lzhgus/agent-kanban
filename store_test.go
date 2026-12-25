package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

func putBoard(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func checkBytes(t *testing.T, path, want string) {
	t.Helper()
	if data, err := os.ReadFile(path); err != nil || string(data) != want {
		t.Fatalf("%s: got %q, %v, want %q", path, data, err, want)
	}
}

func TestBadBoardCannotSave(t *testing.T) {
	for name, data := range map[string]string{
		"truncated":     `{"Tasks":[`,
		"null":          "null",
		"null task":     `{"Tasks":[null]}`,
		"null schedule": `{"Schedules":[null]}`,
		"empty":         "",
		"type":          `{"Tasks":[{"ID":1}],"NextID":"two"}`,
		"unreadable":    `{"NextID":3}`,
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "board.json")
			putBoard(t, path, data)
			putBoard(t, path+".bak", "previous")
			if name == "unreadable" {
				if os.Geteuid() == 0 {
					t.Skip("root can read mode 000")
				}
				if err := os.Chmod(path, 0); err != nil {
					t.Fatal(err)
				}
			}
			b := newBoard(path)
			if b.loadErr == nil {
				t.Error("load succeeded")
			}
			b.save()
			if err := os.Chmod(path, 0o600); err != nil {
				t.Fatal(err)
			}
			checkBytes(t, path, data)
			checkBytes(t, path+".bak", "previous")
		})
	}
}

func checkPrivate(t *testing.T, path string) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Errorf("%s: mode %o", path, mode)
	}
}

func copies(t *testing.T, pattern string, count int) []string {
	t.Helper()
	names, err := filepath.Glob(pattern)
	if err != nil || len(names) != count {
		t.Fatalf("%s: got %v, %v, want %d copies", pattern, names, err, count)
	}
	return names
}

const legacyBoard = "  " + `{"Tasks":[{"ID":7,"Title":"keep me","Status":"Done"}],"NextID":7,"OutsideToken":"secret"}` + "\n"

func TestLegacyBoardBackupAndVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.json")
	putBoard(t, path+".bak", "previous")
	if err := newBoard(path).loadErr; err != nil {
		t.Fatal(err)
	}
	checkBytes(t, path+".bak", "previous")
	putBoard(t, path, legacyBoard)
	b := newBoard(path)
	if b.loadErr != nil || len(b.Tasks) != 1 || b.Tasks[0].Title != "keep me" || b.NextID != 7 || b.OutsideToken != "secret" {
		t.Fatalf("lost legacy data: %v", b.loadErr)
	}
	checkBytes(t, path, legacyBoard)
	checkBytes(t, path+".bak", legacyBoard)
	checkPrivate(t, path+".bak")
	b.save()
	checkBytes(t, path+".bak", legacyBoard)
	data, err := os.ReadFile(path)
	var saved board
	if err != nil || json.Unmarshal(data, &saved) != nil || saved.Version != 1 || len(saved.Tasks) != 1 || saved.Tasks[0].ID != 7 || saved.OutsideToken != "secret" {
		t.Fatalf("saved board: %s, %v", data, err)
	}
}

func TestNewerBoard(t *testing.T) {
	for _, data := range []string{`{"Version":2}`, `{"Tasks":"new format","Version":3}`} {
		path := filepath.Join(t.TempDir(), "board.json")
		putBoard(t, path, data)
		putBoard(t, path+".bak", legacyBoard)
		b := newBoard(path)
		opts, next := b.recovery()
		if !errors.Is(b.loadErr, errNewerBoard) || next != nil || !slices.Equal(opts.Buttons, []string{"Show in File Manager", "Quit"}) || opts.CancelButton != 1 {
			t.Fatalf("newer board: %v, %+v", b.loadErr, opts)
		}
		b.save()
		checkBytes(t, path, data)
		checkBytes(t, path+".bak", legacyBoard)
	}
}

func TestBoardRecovery(t *testing.T) {
	for _, tc := range []struct {
		name, backup string
	}{
		{"restore", legacyBoard}, {"missing", ""}, {"broken", "{"}, {"newer", `{"Version":2}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "board.json")
			bad := `{"Tasks":[{"ID":92}],"NextID":"bad"}`
			putBoard(t, path, bad)
			if tc.backup != "" {
				putBoard(t, path+".bak", tc.backup)
			}
			opts, next := newBoard(path).recovery()
			action, tasks := "Start with an Empty Board", 0
			if tc.name == "restore" {
				action, tasks = "Restore Last Backup", 1
			}
			if !slices.Equal(opts.Buttons, []string{action, "Show in File Manager", "Quit"}) || opts.CancelButton != 2 || next == nil {
				t.Fatalf("recovery options: %+v", opts)
			}
			checkBytes(t, path, bad)
			if err := next.replaceBroken(); err != nil {
				t.Fatal(err)
			}
			original := copies(t, path+".broken-*", 1)[0]
			checkBytes(t, original, bad)
			if tc.backup != "" {
				checkBytes(t, path+".bak", tc.backup)
			}
			if next.loadErr != nil || len(next.Tasks) != tasks || tasks == 1 && next.Tasks[0].Title != "keep me" {
				t.Fatalf("recovered %d tasks, %v", len(next.Tasks), next.loadErr)
			}
			next.LastDir = "changed"
			next.save()
			again := newBoard(path)
			if again.loadErr != nil || again.LastDir != "changed" || len(again.Tasks) != tasks {
				t.Fatalf("saving after recovery: %v", again.loadErr)
			}
			checkBytes(t, original, bad)
			copies(t, path+".external-*", 0)
		})
	}
}

func TestBoardRecoveryFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.json")
	putBoard(t, path, "{")
	putBoard(t, path+".bak", legacyBoard)
	_, next := newBoard(path).recovery()
	next.Tasks[0].Since = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC) // JSON can't hold it
	if next.replaceBroken() == nil {
		t.Fatal("recovery succeeded")
	}
	checkBytes(t, path, "{")
	copies(t, path+".broken-*", 0)
}

func TestBoardExternalChanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.json")
	putBoard(t, path, legacyBoard)
	b := newBoard(path)
	for i := range 3 {
		b.NextID = 10 + i
		b.save()
	}
	pattern := path + ".external-*"
	copies(t, pattern, 0)
	future := time.Now().Add(time.Hour)
	if err := os.Chtimes(path, future, future); err != nil {
		t.Fatal(err)
	}
	b.save()
	copies(t, pattern, 0)
	for i, data := range []string{`{"NextID":21}`, "truncated"} {
		putBoard(t, path, data)
		b.NextID++
		b.save()
		found := false
		for _, name := range copies(t, pattern, i+1) {
			checkPrivate(t, name)
			if got, err := os.ReadFile(name); err == nil && string(got) == data {
				found = true
			}
		}
		if !found || newBoard(path).NextID != b.NextID {
			t.Fatal("lost an external or local change")
		}
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	b.save()
	if newBoard(path).NextID != b.NextID {
		t.Fatal("did not recreate the board")
	}
	copies(t, pattern, 2)
}

func TestBoardLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.json")
	first, err := lockBoard(path)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	second, err := lockBoard(path)
	first.Close()
	if second != nil {
		second.Close()
		t.Fatal("two holders of the same lock")
	}
	if !errors.Is(err, syscall.EWOULDBLOCK) || time.Since(start) < 1900*time.Millisecond {
		t.Fatalf("lock contention: %v after %v", err, time.Since(start))
	}
	third, err := lockBoard(path)
	if err != nil {
		t.Fatal(err)
	}
	third.Close()
}

func TestBoardCopyFailure(t *testing.T) {
	// The board and the temporary file fit, but a dated copy exceeds NAME_MAX.
	path := filepath.Join(t.TempDir(), strings.Repeat("b", 250))
	b := newBoard(path)
	putBoard(t, path, "external")
	b.save()
	checkBytes(t, path, "external")
	copies(t, filepath.Join(filepath.Dir(path), ".board-*"), 0)
}

func TestBoardBackupFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.json")
	putBoard(t, path, legacyBoard)
	if err := os.Mkdir(path+".bak", 0o700); err != nil {
		t.Fatal(err)
	}
	b := newBoard(path)
	if b.loadErr != nil || b.NextID != 7 {
		t.Fatalf("backup failure blocked the load: %v", b.loadErr)
	}
	b.NextID++
	b.save()
	if newBoard(path).NextID != 8 {
		t.Fatal("backup failure blocked the save")
	}
}

func TestBoardSaveAfterFrame(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.json")
	b := newBoard(path)
	var pending func()
	b.update = func(f func()) { pending = f }
	b.inView = true
	b.save()
	b.inView = false
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) || pending == nil {
		t.Fatal("expected the write to wait for the frame")
	}
	pending()
	checkPrivate(t, path)
}
