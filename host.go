package main

// Running commands on the user's machine, from macOS, Linux, or a Flatpak
// sandbox. In a Flatpak the agents' CLIs, git and gh live on the host, so
// every such command goes out through flatpak-spawn --host.

import (
	"cmp"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
)

// inFlatpak reports whether the app runs in a Flatpak sandbox.
var inFlatpak = os.Getenv("FLATPAK_ID") != "" || fileExists("/.flatpak-info")

const (
	hostShimArg = "__agent-kanban-host"
	baseEnvVar  = "AGENT_KANBAN_BASE_ENV"
	hostPathVar = "AGENT_KANBAN_HOST_PATH"
)

func init() {
	if len(os.Args) > 2 && os.Args[1] == hostShimArg {
		hostShim(os.Args[2:])
	}
}

// setupFlatpak, at start in a sandbox, points the XDG folders back at the
// user's own, so the board and the agents' sign-ins are those the CLIs use
// outside it, and records the environment the shim leaves out.
func setupFlatpak() {
	if !inFlatpak {
		return
	}
	home, _ := os.UserHomeDir()
	for k, def := range map[string]string{
		"XDG_CONFIG_HOME": ".config",
		"XDG_DATA_HOME":   ".local/share",
		"XDG_CACHE_HOME":  ".cache",
		"XDG_STATE_HOME":  ".local/state",
	} {
		os.Setenv(k, cmp.Or(os.Getenv("HOST_"+k), filepath.Join(home, def)))
	}
	base, _ := json.Marshal(os.Environ())
	os.Setenv(baseEnvVar, string(base))
}

// hostShim runs args on the host with the environment the board gave this
// process: what it added to the sandbox's own, and the host's PATH. It
// replaces this process with flatpak-spawn, which passes on stdio and
// signals, and ends the host command if the board goes away.
func hostShim(args []string) {
	var base []string
	json.Unmarshal([]byte(os.Getenv(baseEnvVar)), &base)
	skip := map[string]bool{}
	for _, kv := range base {
		skip[kv] = true
	}
	spawn := []string{"flatpak-spawn", "--host", "--watch-bus"}
	if dir, err := os.Getwd(); err == nil {
		spawn = append(spawn, "--directory="+dir)
	}
	if p := os.Getenv(hostPathVar); p != "" {
		spawn = append(spawn, "--env=PATH="+p)
	}
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		if skip[kv] || k == baseEnvVar || k == hostPathVar || k == "PATH" {
			continue
		}
		spawn = append(spawn, "--env="+kv)
	}
	spawn = append(spawn, args...)
	bin, err := exec.LookPath("flatpak-spawn")
	if err == nil {
		err = syscall.Exec(bin, spawn, os.Environ())
	}
	os.Stderr.WriteString("agent-kanban: flatpak-spawn: " + err.Error() + "\n")
	os.Exit(127)
}

// hostCommand is exec.CommandContext for a program of the user's machine.
// A nil ctx means no context.
func hostCommand(ctx context.Context, name string, args ...string) *exec.Cmd {
	if inFlatpak {
		self, err := os.Executable()
		if err == nil {
			args = append([]string{hostShimArg, name}, args...)
			name = self
		}
	}
	if ctx == nil {
		return exec.Command(name, args...)
	}
	return exec.CommandContext(ctx, name, args...)
}

var hostPaths sync.Map // bin → path found

// lookPath is exec.LookPath on the user's machine.
func lookPath(bin string) (string, error) {
	if !inFlatpak {
		return exec.LookPath(bin)
	}
	if p, ok := hostPaths.Load(bin); ok {
		return p.(string), nil
	}
	out, err := hostCommand(nil, "sh", "-c", `command -v -- "$1"`, "sh", bin).Output()
	p := strings.TrimSpace(string(out))
	if err != nil || p == "" {
		return "", &exec.Error{Name: bin, Err: exec.ErrNotFound}
	}
	hostPaths.Store(bin, p)
	return p, nil
}

// loginShell is the user's login shell.
func loginShell() string {
	if !inFlatpak {
		if s := os.Getenv("SHELL"); s != "" {
			return s
		}
	}
	if u, err := user.Current(); err == nil {
		out, _ := hostCommand(nil, "getent", "passwd", u.Username).Output()
		if f := strings.Split(strings.TrimSpace(string(out)), ":"); len(f) == 7 && f[6] != "" {
			return f[6]
		}
	}
	if runtime.GOOS == "darwin" {
		return "/bin/zsh"
	}
	return "/bin/sh"
}

// openURL opens a URL, or a folder, in the user's default app.
func openURL(url string) error {
	name := "xdg-open"
	if runtime.GOOS == "darwin" {
		name = "open"
	}
	cmd := hostCommand(nil, name, url)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

// launcher is an app that opens a folder for you, as an editor or a
// terminal.
type launcher struct {
	Name string
	bin  string                    // on Linux
	args func(dir string) []string // on Linux; nil: the folder last
}

func (l launcher) open(dir string) error {
	if runtime.GOOS == "darwin" {
		if l.bin == "" {
			return exec.Command("open", dir).Run()
		}
		return exec.Command("open", "-a", l.bin, dir).Run()
	}
	if l.bin == "" {
		return openURL(dir)
	}
	args := []string{dir}
	if l.args != nil {
		args = l.args(dir)
	}
	cmd := hostCommand(nil, l.bin, args...)
	cmd.Dir = dir
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

// macApp is the first of apps installed in an Applications folder.
func macApp(apps ...string) (string, bool) {
	home, _ := os.UserHomeDir()
	for _, app := range apps {
		for _, dir := range []string{"/Applications", filepath.Join(home, "Applications")} {
			if fileExists(filepath.Join(dir, app+".app")) {
				return app, true
			}
		}
	}
	return "", false
}

// firstOnPath is the first of ls whose program is installed, or fallback.
func firstOnPath(fallback launcher, ls ...launcher) launcher {
	for _, l := range ls {
		if _, err := lookPath(l.bin); err == nil {
			return l
		}
	}
	return fallback
}

func flag(f string) func(string) []string { return func(d string) []string { return []string{f + d} } }
func flag2(f string) func(string) []string {
	return func(d string) []string { return []string{f, d} }
}

var (
	editorApp = sync.OnceValue(func() launcher {
		if runtime.GOOS == "darwin" {
			app, ok := macApp("Cursor", "Visual Studio Code", "Zed", "Windsurf")
			if !ok {
				return launcher{Name: "Finder"}
			}
			return launcher{Name: app, bin: app}
		}
		return firstOnPath(launcher{Name: "Files"},
			launcher{Name: "Cursor", bin: "cursor"},
			launcher{Name: "VS Code", bin: "code"},
			launcher{Name: "VSCodium", bin: "codium"},
			launcher{Name: "Zed", bin: "zed"},
			launcher{Name: "Zed", bin: "zeditor"},
			launcher{Name: "Windsurf", bin: "windsurf"},
		)
	})
	terminalApp = sync.OnceValue(func() launcher {
		if runtime.GOOS == "darwin" {
			app, _ := macApp("iTerm")
			return launcher{Name: cmp.Or(app, "Terminal"), bin: cmp.Or(app, "Terminal")}
		}
		return firstOnPath(launcher{Name: "Files"},
			launcher{Name: "Ghostty", bin: "ghostty", args: flag("--working-directory=")},
			launcher{Name: "kitty", bin: "kitty", args: flag2("--directory")},
			launcher{Name: "WezTerm", bin: "wezterm", args: func(d string) []string { return []string{"start", "--cwd", d} }},
			launcher{Name: "Alacritty", bin: "alacritty", args: flag2("--working-directory")},
			launcher{Name: "foot", bin: "foot", args: flag("--working-directory=")},
			launcher{Name: "Konsole", bin: "konsole", args: flag2("--workdir")},
			launcher{Name: "Ptyxis", bin: "ptyxis", args: func(d string) []string { return []string{"--new-window", "--working-directory=" + d} }},
			launcher{Name: "Console", bin: "kgx", args: flag("--working-directory=")},
			launcher{Name: "Terminal", bin: "gnome-terminal", args: flag("--working-directory=")},
			launcher{Name: "Terminal", bin: "xfce4-terminal", args: flag("--working-directory=")},
			launcher{Name: "Tilix", bin: "tilix", args: flag2("-w")},
			launcher{Name: "Terminal", bin: "x-terminal-emulator", args: func(string) []string { return nil }},
		)
	})
)
