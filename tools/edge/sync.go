package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// A Windows-side config that is copied (Windows apps can't follow WSL symlinks).
type syncItem struct {
	Name  string
	Files []string                   // repo-relative source files (globs allowed)
	Dests func(w *winPaths) []string // destination directories on Windows
	After func(w *winPaths) error    // optional: reload/apply once files changed
	Hint  string                     // shown after a change when there is no After
	// UndoOnFail: the copy doubles as an "applied" marker, so remove it when applying
	// fails, otherwise the next sync would think it's done
	UndoOnFail bool
}

func syncItems() []syncItem {
	return []syncItem{
		{
			Name:  "yasb",
			Files: []string{"windows/yasb/config.yaml", "windows/yasb/styles.css"},
			Dests: func(w *winPaths) []string { return []string{filepath.Join(w.Home, ".config", "yasb")} },
			After: func(*winPaths) error { _, err := winCmd(false, "yasbc", "reload"); return err },
		},
		{
			Name:  "flow launcher theme",
			Files: []string{"windows/flow-launcher/*.xaml"},
			Dests: func(w *winPaths) []string { return []string{filepath.Join(w.AppData, "FlowLauncher", "Themes")} },
			Hint:  "re-pick the theme in Flow settings (or restart Flow) to see it",
		},
		{
			Name:  "starship (powershell)",
			Files: []string{"starship/starship.toml"},
			Dests: func(w *winPaths) []string { return []string{filepath.Join(w.Home, ".config")} },
			Hint:  "open a new PowerShell tab",
		},
		{
			Name:  "zen userChrome.css",
			Files: []string{"windows/zen/userChrome.css"},
			Dests: func(w *winPaths) []string {
				m, _ := filepath.Glob(filepath.Join(w.AppData, "zen", "Profiles", "*", "chrome"))
				return m
			},
			Hint: "restart Zen to load it",
		},
		{
			Name:  "spotify theme",
			Files: []string{"windows/spicetify/JourneysEdge/*"},
			Dests: func(w *winPaths) []string {
				return []string{filepath.Join(w.AppData, "spicetify", "Themes", "JourneysEdge")}
			},
			After: func(*winPaths) error { _, err := winCmd(false, "spicetify", "apply"); return err },
		},
		{
			Name:  "vs code theme",
			Files: []string{"windows/vscode-theme/journeys-edge-theme.vsix"},
			// keep a copy on the Windows side: `code` refuses \\wsl paths, and it doubles as the "installed" marker
			Dests:      func(w *winPaths) []string { return []string{filepath.Join(w.LocalAppData, "edge")} },
			UndoOnFail: true,
			After: func(w *winPaths) error {
				vsix := toWinPath(filepath.Join(w.LocalAppData, "edge", "journeys-edge-theme.vsix"))
				_, err := winCmd(false, "code", "--install-extension", vsix, "--force")
				return err
			},
		},
	}
}

type pending struct {
	Item  syncItem
	Pairs [][2]string // src, dst file
	Notes []string
}

func hashFile(p string) []byte {
	f, err := os.Open(p)
	if err != nil {
		return nil
	}
	defer f.Close()
	h := sha256.New()
	_, _ = io.Copy(h, f)
	return h.Sum(nil)
}

// drift works out which Windows copies differ from the repo.
func drift(w *winPaths) []pending {
	var res []pending
	for _, it := range syncItems() {
		p := pending{Item: it}
		dests := it.Dests(w)
		if len(dests) == 0 {
			continue // app not installed (e.g. no Zen profile) — nothing to sync
		}
		for _, pat := range it.Files {
			srcs, _ := filepath.Glob(repo(pat))
			for _, src := range srcs {
				for _, d := range dests {
					dst := filepath.Join(d, filepath.Base(src))
					if !bytes.Equal(hashFile(src), hashFile(dst)) {
						p.Pairs = append(p.Pairs, [2]string{src, dst})
					}
				}
			}
		}
		if len(p.Pairs) > 0 {
			res = append(res, p)
		}
	}
	return res
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o644)
}

func cmdSync(args []string) int {
	banner("sync windows configs")
	if !isWSL() {
		warn("not running in WSL — nothing to copy to Windows here")
		return 0
	}
	w, err := windows()
	if err != nil {
		fail("couldn't find the Windows user folders: " + err.Error())
		return 1
	}
	todo := drift(w)
	if len(todo) == 0 {
		ok("everything on Windows already matches the repo")
		return 0
	}
	dryRun := len(args) > 0 && (args[0] == "-n" || args[0] == "--dry-run")
	failed := 0
	for _, p := range todo {
		step(p.Item.Name)
		for _, pr := range p.Pairs {
			rel := strings.TrimPrefix(pr[0], dotfilesDir()+"/")
			if dryRun {
				note("would copy " + rel)
				continue
			}
			if err := copyFile(pr[0], pr[1]); err != nil {
				fail(rel + ": " + err.Error())
				failed++
				continue
			}
			note("copied " + rel)
		}
		if dryRun {
			continue
		}
		if p.Item.After != nil {
			if err := p.Item.After(w); err != nil {
				warn("copied, but applying it failed: " + err.Error())
				if p.Item.UndoOnFail {
					for _, pr := range p.Pairs {
						_ = os.Remove(pr[1])
					}
					note("will retry on the next edge sync")
				}
				failed++
			} else {
				ok("applied")
			}
		} else if p.Item.Hint != "" {
			note("→ " + p.Item.Hint)
		}
	}
	blank()
	if failed > 0 {
		fail(fmt.Sprintf("%d step(s) failed", failed))
		return 1
	}
	if dryRun {
		ok("dry run — nothing changed")
	} else {
		ok("windows is in sync")
	}
	return 0
}
