package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/huh"
)

// ---------- edge update ----------

type updater struct {
	key, label string
	windows    bool // only offered under WSL
	run        func() error
}

func updaters() []updater {
	sh := func(line string) func() error {
		return func() error { return runLive("", "sh", "-c", line) }
	}
	return []updater{
		{"apt", "ubuntu packages " + dim("(apt — includes fastfetch, btop, chafa)"), false,
			sh("sudo apt update && sudo apt upgrade -y")},
		{"starship", "starship prompt", false,
			sh("curl -sS https://starship.rs/install.sh | sh -s -- -y >/dev/null && starship --version | head -1")},
		{"edge", "edge itself " + dim("(rebuild from the repo)"), false,
			func() error { rebuildSelf(); return nil }},
		{"spicetify", "spicetify + re-apply the spotify theme", true,
			func() error {
				if _, err := winCmd(true, "spicetify", "upgrade"); err != nil {
					return err
				}
				_, err := winCmd(true, "spicetify", "backup", "apply")
				return err
			}},
		{"winget", "windows apps " + dim("(winget upgrade --all)"), true,
			func() error {
				_, err := winCmd(true, "winget", "upgrade", "--all", "--accept-source-agreements", "--accept-package-agreements")
				return err
			}},
	}
}

func cmdUpdate(args []string) int {
	banner("update")
	all := updaters()
	var avail []updater
	for _, u := range all {
		if !u.windows || isWSL() {
			avail = append(avail, u)
		}
	}

	var picked []string
	if len(args) > 0 && args[0] != "-a" && args[0] != "--all" {
		picked = args
	} else if len(args) > 0 {
		for _, u := range avail {
			picked = append(picked, u.key)
		}
	} else {
		opts := []huh.Option[string]{}
		for _, u := range avail {
			opts = append(opts, huh.NewOption(u.label, u.key).Selected(u.key != "winget"))
		}
		if err := runForm(huh.NewMultiSelect[string]().Title("what should be updated?").
			Description("space to toggle · enter to start").Options(opts...).Value(&picked)); err != nil || len(picked) == 0 {
			warn("cancelled")
			return 0
		}
	}

	failed := 0
	for _, key := range picked {
		var u *updater
		for i := range avail {
			if avail[i].key == key {
				u = &avail[i]
			}
		}
		if u == nil {
			warn("unknown update target: " + key)
			continue
		}
		blank()
		step(u.label)
		if err := u.run(); err != nil {
			fail(u.key + " failed: " + err.Error())
			failed++
		} else {
			ok(u.key + " done")
		}
	}
	blank()
	if failed > 0 {
		return 1
	}
	ok("all updated")
	return 0
}

// ---------- edge doctor ----------

func cmdDoctor([]string) int {
	banner("doctor")
	problems := 0
	bad := func(msg, fix string) {
		fail(msg)
		if fix != "" {
			note("fix: " + fix)
		}
		problems++
	}

	fmt.Println(" " + sLav.Render("tools"))
	for _, t := range []struct{ cmd, why string }{
		{"git", ""}, {"zsh", ""}, {"starship", "prompt"}, {"fastfetch", "system info"},
		{"chafa", "wallpaper logo in fastfetch"}, {"magick", "imagemagick"}, {"btop", ""}, {"fzf", ""},
	} {
		if have(t.cmd) {
			ok(t.cmd)
		} else {
			bad(t.cmd+" missing "+dim(t.why), "see packages.txt")
		}
	}

	blank()
	fmt.Println(" " + sLav.Render("links"))
	if ls, err := links(); err != nil {
		bad("couldn't read install.sh", "")
	} else {
		broken := 0
		for _, l := range ls {
			if _, err := os.Stat(l.Src); err != nil {
				continue
			}
			if cur, err := os.Readlink(l.Dst); err != nil || cur != l.Src {
				home, _ := os.UserHomeDir()
				bad(strings.Replace(l.Dst, home, "~", 1)+" isn't linked to the repo", "edge link")
				broken++
			}
		}
		if broken == 0 {
			ok(fmt.Sprintf("all %d links in place", len(ls)))
		}
	}

	home, _ := os.UserHomeDir()
	if b, err := os.ReadFile(filepath.Join(home, ".zshrc")); err == nil && !strings.Contains(string(b), "edge()") {
		bad("zsh wrapper for edge is missing (needed to reload your shell)", "edge pull")
	}

	if isWSL() {
		blank()
		fmt.Println(" " + sLav.Render("windows"))
		w, err := windows()
		if err != nil {
			bad("couldn't read Windows paths", "")
		} else {
			if d := drift(w); len(d) > 0 {
				for _, p := range d {
					bad(p.Item.Name+" is out of date on Windows", "edge sync")
				}
			} else {
				ok("windows copies match the repo")
			}
			walls := filepath.Join(w.Home, "Pictures", "Wallpapers")
			missing := []string{}
			for _, f := range []string{"1-morning.jpg", "2-afternoon.jpg", "3-evening.jpg", "4-night.jpg", "side-monitor.jpg"} {
				if _, err := os.Stat(filepath.Join(walls, f)); err != nil {
					missing = append(missing, f)
				}
			}
			if len(missing) > 0 {
				bad("wallpapers missing: "+strings.Join(missing, ", "), "put them back in Pictures\\Wallpapers")
			} else {
				ok("wallpapers all present")
			}
		}
	}

	blank()
	fmt.Println(" " + sLav.Render("windhawk"))
	if b, err := os.ReadFile(repo("windows", "windhawk", "taskbar-styler.json")); err == nil {
		s := string(b)
		if strings.Contains(s, "SystemTrayFrameGrid") || strings.Contains(s, `"Taskbar.TaskbarFrame"`) {
			bad("taskbar-styler.json hides the tray/taskbar frame — that crash-loops Explorer at boot",
				"keep only the background + border rules (see windows/windhawk/README.md)")
		} else {
			ok("taskbar styler settings are boot-safe")
		}
	}

	blank()
	if problems == 0 {
		ok(sOK.Render("all good ✦"))
		blank()
		return 0
	}
	fail(fmt.Sprintf("%d thing(s) to fix", problems))
	blank()
	return 1
}

// ---------- edge atlas ----------

func atlasHost() string {
	if h := os.Getenv("EDGE_ATLAS"); h != "" {
		return h
	}
	return "atlas"
}

func cmdAtlas(args []string) int {
	host := atlasHost()
	if len(args) > 0 && args[0] == "ssh" {
		return exitCode(runLive("", "ssh", host))
	}
	banner("atlas")
	step("pulling dotfiles on " + sAmber.Render(host))
	err := runLive("", "ssh", host, "cd ~/dotfiles && git pull --ff-only -q && git log -1 --format='   latest: %s'")
	if err != nil {
		fail("couldn't update atlas")
		note("is `" + host + "` in ~/.ssh/config? (or set EDGE_ATLAS=user@host)")
		return 1
	}
	ok("atlas is up to date " + dim("— new SSH sessions pick it up"))
	blank()
	return 0
}

func exitCode(err error) int {
	if err != nil {
		return 1
	}
	return 0
}
