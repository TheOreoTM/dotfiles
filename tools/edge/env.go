package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// dotfilesDir is ~/dotfiles unless EDGE_DOTFILES says otherwise.
func dotfilesDir() string {
	if d := os.Getenv("EDGE_DOTFILES"); d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "dotfiles")
}

func repo(rel ...string) string { return filepath.Join(append([]string{dotfilesDir()}, rel...)...) }

func have(cmd string) bool { _, err := exec.LookPath(cmd); return err == nil }

// run a command attached to the terminal (for sudo prompts, git push output, etc.)
func runLive(dir, name string, args ...string) error {
	c := exec.Command(name, args...)
	c.Dir = dir
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	return c.Run()
}

// run a command and capture trimmed stdout
func out(dir, name string, args ...string) (string, error) {
	c := exec.Command(name, args...)
	c.Dir = dir
	var b, e bytes.Buffer
	c.Stdout, c.Stderr = &b, &e
	err := c.Run()
	if err != nil && e.Len() > 0 {
		return strings.TrimSpace(b.String() + e.String()), err
	}
	return strings.TrimSpace(b.String()), err
}

func git(args ...string) (string, error) { return out(dotfilesDir(), "git", args...) }

func isWSL() bool {
	if os.Getenv("WSL_DISTRO_NAME") != "" {
		return true
	}
	b, _ := os.ReadFile("/proc/version")
	return bytes.Contains(bytes.ToLower(b), []byte("microsoft"))
}

// ---- Windows paths (only meaningful under WSL) ----

type winPaths struct{ Home, AppData, LocalAppData string }

var cachedWin *winPaths

func windows() (*winPaths, error) {
	if cachedWin != nil {
		return cachedWin, nil
	}
	// cmd.exe complains when started from a WSL path, so run it from C:\
	raw, err := out("/mnt/c", "cmd.exe", "/c", "echo %USERPROFILE%;%APPDATA%;%LOCALAPPDATA%")
	if err != nil {
		return nil, err
	}
	parts := strings.Split(strings.TrimSpace(strings.ReplaceAll(raw, "\r", "")), ";")
	if len(parts) != 3 {
		return nil, os.ErrNotExist
	}
	conv := func(p string) string {
		u, err := out("", "wslpath", "-u", strings.TrimSpace(p))
		if err != nil {
			return ""
		}
		return u
	}
	cachedWin = &winPaths{Home: conv(parts[0]), AppData: conv(parts[1]), LocalAppData: conv(parts[2])}
	return cachedWin, nil
}

// winCmd runs a Windows command through cmd.exe from C:\ (so the Windows PATH applies).
// Pass each argument separately: WSL interop quotes them for Windows, whereas quotes
// embedded in one long string reach cmd.exe as \" and break the command.
func winCmd(live bool, args ...string) (string, error) {
	full := append([]string{"/c"}, args...)
	if live {
		return "", runLive("/mnt/c", "cmd.exe", full...)
	}
	o, err := out("/mnt/c", "cmd.exe", full...)
	if err != nil && o != "" {
		return o, fmt.Errorf("%v: %s", err, lastLine(o))
	}
	return o, err
}

func lastLine(s string) string {
	ls := strings.Split(strings.TrimSpace(strings.ReplaceAll(s, "\r", "")), "\n")
	return strings.TrimSpace(ls[len(ls)-1])
}

func toWinPath(p string) string {
	w, err := out("", "wslpath", "-w", p)
	if err != nil {
		return p
	}
	return w
}

// ---- links, read straight from install.sh so there is one source of truth ----

type link struct{ Src, Dst string }

var linkLine = regexp.MustCompile(`^\s*"([^"|]+)\|([^"]+)"\s*$`)

func links() ([]link, error) {
	f, err := os.Open(repo("install.sh"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	home, _ := os.UserHomeDir()
	var ls []link
	in := false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(strings.TrimSpace(line), "LINKS=(") {
			in = true
			continue
		}
		if in && strings.TrimSpace(line) == ")" {
			break
		}
		if m := linkLine.FindStringSubmatch(line); in && m != nil {
			dst := strings.ReplaceAll(m[2], "$HOME", home)
			ls = append(ls, link{Src: repo(m[1]), Dst: dst})
		}
	}
	return ls, sc.Err()
}

// reload marker: the zsh wrapper sources ~/.zshrc when edge leaves this behind
func markReload() {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".cache", "edge")
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(filepath.Join(dir, "reload"), nil, 0o644)
}
