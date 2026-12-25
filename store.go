package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"time"

	"github.com/egoist/mygo"
)

const boardVersion = 1

var errNewerBoard = errors.New("this board needs a newer version of Agent Kanban")

func boardFrom(path string, data []byte) *board {
	b := &board{path: path, runs: map[int]context.CancelFunc{}, inboxes: map[int]chan string{}, agent: agentNames[0], rounds: roundChoices[0], repeat: once, at: "09:00", quotaKick: make(chan struct{}, 1),
		worktrees: filepath.Join(filepath.Dir(path), "worktrees"), now: time.Now, DoneWindow: "7d", more: make(map[Status]int)}
	if path == "" {
		b.worktrees = filepath.Join(os.TempDir(), "agent-kanban-worktrees")
	}
	if data != nil {
		if err := b.decode(data); err != nil {
			return &board{path: path, loadErr: err}
		}
		b.diskData = data
	}
	b.Version = boardVersion
	if b.Placed == nil {
		b.Placed = map[string]placement{}
	}
	for _, t := range b.Tasks {
		t.stamped = t.Status
		switch t.Status {
		case Running: // the app quit under it
			b.quitUnder(t)
		case Queued: // the turn waiting is gone with the app
			t.Status = t.QueuedFrom
			t.addLog("── the queued turn was dropped: the app quit")
		}
	}
	b.stamp() // a dropped queue or interrupted turn changed status on load
	b.dir = b.LastDir
	if b.dir == "" {
		b.dir, _ = os.UserHomeDir()
	}
	return b
}

// Lock a separate file: each save replaces the board's inode.
func lockBoard(path string) (*os.File, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, "board.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return f, nil
		}
		if err != syscall.EWOULDBLOCK || time.Now().After(deadline) {
			f.Close()
			return nil, err
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func newBoard(path string) *board {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return boardFrom(path, nil)
	}
	if err != nil {
		return &board{path: path, loadErr: err}
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return &board{path: path, loadErr: err}
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return &board{path: path, loadErr: err}
	}
	b := boardFrom(path, data)
	if b.loadErr == nil {
		b.diskInfo = info
		if err := b.writeBoardFile(data, true); err != nil {
			log.Printf("backing up the board: %v", err)
		}
	}
	return b
}

// Read the version alone first: even the types of the other fields may change.
func checkVersion(data []byte) error {
	var header *struct{ Version int }
	if err := json.Unmarshal(data, &header); err != nil {
		return err
	}
	if header == nil {
		return errors.New("expected a board, got null")
	}
	if header.Version > boardVersion {
		return errNewerBoard
	}
	return nil
}

func (b *board) decode(data []byte) error {
	if err := checkVersion(data); err != nil {
		return err
	}
	if err := json.Unmarshal(data, b); err != nil {
		return err
	}
	if slices.Contains(b.Tasks, nil) || slices.Contains(b.Schedules, nil) {
		return errors.New("null task or schedule")
	}
	return nil
}

func openBoard(path string) *board {
	b := newBoard(path)
	if b.loadErr == nil {
		return b
	}
	log.Printf("reading %s: %v", path, b.loadErr)
	opts, next := b.recovery()
	result, err := mygo.Dialog.Message(opts)
	if err != nil {
		log.Printf("showing the board error: %v", err)
		return nil
	}
	if result.Button == opts.CancelButton-1 {
		mygo.Shell.ShowItemInFolder(path)
		return nil
	}
	if result.Button != 0 || next == nil {
		return nil
	}
	if err := next.replaceBroken(); err != nil {
		log.Printf("recovering the board: %v", err)
		mygo.Dialog.Message(mygo.MessageOptions{Type: mygo.MessageError, Message: "Couldn’t recover the board.", Detail: err.Error(), Buttons: []string{"Quit"}})
		return nil
	}
	return next
}

func (b *board) recovery() (mygo.MessageOptions, *board) {
	opts := mygo.MessageOptions{
		Type: mygo.MessageError, Title: "Agent Kanban", Message: "Agent Kanban couldn’t read board.json.",
		Buttons: []string{"Show in File Manager", "Quit"}, CancelButton: 1,
	}
	if errors.Is(b.loadErr, errNewerBoard) {
		opts.Message = "Update Agent Kanban to open this board."
		opts.Detail = "This board was saved by a newer version. Your file will stay unchanged."
		return opts, nil
	}
	opts.Detail = "The original file will be kept in the same folder with a timestamp in its name."
	opts.Buttons = append([]string{"Start with an Empty Board"}, opts.Buttons...)
	opts.CancelButton = 2
	if data, err := os.ReadFile(b.path + ".bak"); err == nil {
		if backup := boardFrom(b.path, data); backup.loadErr == nil {
			opts.Buttons[0] = "Restore Last Backup"
			return opts, backup
		}
	}
	return opts, boardFrom(b.path, nil)
}

func datedFile(path, kind string) (*os.File, error) {
	return os.CreateTemp(filepath.Dir(path), filepath.Base(path)+"."+kind+"-"+time.Now().Format("20060102-150405")+"-*")
}

// Reserve a unique name before moving the original, even for two recoveries in one second.
func (b *board) replaceBroken() error {
	f, err := datedFile(b.path, "broken")
	if err != nil {
		return err
	}
	if err = f.Close(); err == nil {
		err = os.Rename(b.path, f.Name())
	}
	if err != nil {
		os.Remove(f.Name())
		return err
	}
	if err := b.writeBoard(); err != nil {
		// Put it back: with no file there, the next launch would open an empty board.
		return errors.Join(err, os.Rename(f.Name(), b.path))
	}
	log.Printf("kept the original board at %s", f.Name())
	return nil
}

// save writes the whole board. It runs on the main thread.
// ponytail: whole-file rewrite per change; fine for hundreds of cards.
func (b *board) save() {
	if b.loadErr != nil {
		return
	}
	b.stamp()
	b.refreshTray()
	if b.path == "" {
		return
	}
	write := func() {
		if err := b.writeBoard(); err != nil {
			log.Printf("saving the board: %v", err)
		}
	}
	if b.inView && b.update != nil {
		b.update(write)
	} else {
		write()
	}
}

func (b *board) writeBoard() error {
	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(b.path), 0o755); err != nil {
		return err
	}
	return b.writeBoardFile(data, false)
}

func (b *board) keepExternal() error {
	info, err := os.Stat(b.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if prev := b.diskInfo; prev != nil && prev.Size() == info.Size() && prev.ModTime().Equal(info.ModTime()) {
		return nil
	}
	data, err := os.ReadFile(b.path)
	if err != nil {
		return err
	}
	if b.diskData != nil && bytes.Equal(data, b.diskData) {
		return nil
	}
	if errors.Is(checkVersion(data), errNewerBoard) {
		return errNewerBoard
	}
	f, err := datedFile(b.path, "external")
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(f.Name())
		return err
	}
	log.Printf("the board changed outside Agent Kanban; kept a copy at %s", f.Name())
	return nil
}

func (b *board) writeBoardFile(data []byte, backup bool) error {
	f, err := os.CreateTemp(filepath.Dir(b.path), ".board-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	// Frequent saves run on the main thread; only the startup backup pays for fsync.
	if _, err = f.Write(data); err == nil && backup {
		err = f.Sync()
	}
	info, statErr := f.Stat()
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if backup {
		return os.Rename(f.Name(), b.path+".bak")
	}
	if statErr != nil {
		return statErr
	}
	if err := b.keepExternal(); err != nil {
		return err
	}
	if err := os.Rename(f.Name(), b.path); err != nil {
		return err
	}
	b.diskInfo, b.diskData = info, data
	return nil
}
