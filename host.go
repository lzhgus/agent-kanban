package main

import (
	"context"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

// loginShell is the user's login shell.
func loginShell(ctx context.Context) string {
	if s := os.Getenv("SHELL"); s != "" {
		return s
	}
	if runtime.GOOS == "darwin" {
		return "/bin/zsh"
	}
	out, err := exec.CommandContext(ctx, "getent", "passwd", strconv.Itoa(os.Getuid())).Output()
	if err == nil {
		if f := strings.Split(strings.TrimSpace(string(out)), ":"); len(f) == 7 && f[6] != "" {
			return f[6]
		}
	}
	return "/bin/sh"
}

// openURL opens a URL, or a folder, in the user's default app.
func openURL(url string) error {
	if runtime.GOOS == "darwin" {
		return exec.Command("open", url).Run()
	}
	return launch(exec.Command("xdg-open", url))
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
		return exec.Command("open", "-a", l.Name, dir).Run()
	}
	if l.bin == "" {
		return openURL(dir)
	}
	args := []string{dir}
	if l.args != nil {
		args = l.args(dir)
	}
	cmd := exec.Command(l.bin, args...)
	cmd.Dir = dir
	return launch(cmd)
}

// Linux launchers may stay open until the user closes the app.
func launch(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() {
		if err := cmd.Wait(); err != nil {
			log.Printf("%s: %v", cmd.Path, err)
		}
	}()
	return nil
}

// macApp is the first of apps installed in an Applications folder.
func macApp(fallback string, apps ...string) launcher {
	home, _ := os.UserHomeDir()
	for _, app := range apps {
		for _, dir := range []string{"/Applications", filepath.Join(home, "Applications")} {
			if fileExists(filepath.Join(dir, app+".app")) {
				return launcher{Name: app}
			}
		}
	}
	return launcher{Name: fallback}
}

// firstOnPath is the first of ls whose program is installed, or fallback.
func firstOnPath(fallback launcher, ls ...launcher) launcher {
	for _, l := range ls {
		if _, err := exec.LookPath(l.bin); err == nil {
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
			return macApp("Finder", "Cursor", "Visual Studio Code", "Zed", "Windsurf")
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
			return macApp("Terminal", "iTerm")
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
