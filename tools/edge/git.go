package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"

	"github.com/charmbracelet/huh"
)

func branch() string {
	b, err := git("rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "?"
	}
	return b
}

func branchTag() string { return dim("// ") + sCyan.Render("▸ "+branch()) }

// changed files from `git status --porcelain`
func changedFiles() []string {
	s, _ := git("status", "--porcelain")
	var files []string
	for _, l := range strings.Split(s, "\n") {
		if len(l) < 4 {
			continue
		}
		f := l[3:]
		if i := strings.Index(f, " -> "); i >= 0 {
			f = f[i+4:]
		}
		files = append(files, strings.Trim(f, `"`))
	}
	return files
}

// ---------- edge status ----------

func cmdStatus([]string) int {
	banner("status")
	fmt.Println(" " + sLav.Render("dotfiles") + " " + branchTag())

	if ab, err := git("rev-list", "--left-right", "--count", "@{u}...HEAD"); err == nil {
		var behind, ahead int
		fmt.Sscanf(ab, "%d %d", &behind, &ahead)
		switch {
		case ahead > 0 && behind > 0:
			warn(fmt.Sprintf("%d to push, %d to pull", ahead, behind))
		case ahead > 0:
			warn(fmt.Sprintf("%d commit(s) not pushed yet", ahead))
		case behind > 0:
			warn(fmt.Sprintf("%d new commit(s) on GitHub — run edge pull", behind))
		default:
			ok("in step with GitHub " + dim("(as of the last fetch)"))
		}
	}

	files := changedFiles()
	if len(files) == 0 {
		ok("no unsaved changes")
	} else {
		warn(fmt.Sprintf("%d unsaved change(s) — run edge save", len(files)))
		s, _ := git("-c", "color.status=always", "status", "--short")
		for _, l := range strings.Split(s, "\n") {
			fmt.Println("     " + l)
		}
	}

	if isWSL() {
		blank()
		fmt.Println(" " + sLav.Render("windows copies"))
		if w, err := windows(); err != nil {
			warn("couldn't read Windows paths")
		} else if d := drift(w); len(d) == 0 {
			ok("all in sync")
		} else {
			for _, p := range d {
				warn(p.Item.Name + dim(fmt.Sprintf(" — %d file(s) out of date", len(p.Pairs))))
			}
			note("run edge sync")
		}
	}
	blank()
	return 0
}

// ---------- edge save ----------

var secretRe = regexp.MustCompile(`(?i)(gh[pousr]_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|sk-[A-Za-z0-9_-]{20,}|AKIA[0-9A-Z]{16}|xox[baprs]-[A-Za-z0-9-]{10,}|-----BEGIN [A-Z ]*PRIVATE KEY-----|(password|passwd|secret|api[_-]?key|token)\s*[:=]\s*["']?[^\s"']{8,})`)

func cmdSave(args []string) int {
	all, push, msg := false, true, ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-a", "--all":
			all = true
		case "-n", "--no-push":
			push = false
		case "-m", "--message":
			if i+1 < len(args) {
				msg = args[i+1]
				i++
			}
		}
	}

	banner("save")
	files := changedFiles()
	if len(files) == 0 {
		ok("nothing to save " + branchTag())
		return 0
	}

	chosen := files
	if !all {
		opts := make([]huh.Option[string], 0, len(files))
		stat, _ := git("diff", "--numstat", "HEAD")
		counts := map[string]string{}
		for _, l := range strings.Split(stat, "\n") {
			f := strings.Fields(l)
			if len(f) == 3 {
				counts[f[2]] = sOK.Render("+"+f[0]) + " " + sErr.Render("-"+f[1])
			}
		}
		for _, f := range files {
			label := f
			if c, okk := counts[f]; okk {
				label += "  " + c
			} else {
				label += "  " + sCyan.Render("new")
			}
			opts = append(opts, huh.NewOption(label, f).Selected(true))
		}
		chosen = nil
		if err := runForm(huh.NewMultiSelect[string]().
			Title("what goes in this save?").
			Description("space to toggle · enter to confirm · everything starts ticked").
			Options(opts...).Value(&chosen)); err != nil || len(chosen) == 0 {
			warn("cancelled, nothing saved")
			return 0
		}
	}

	if _, err := git(append([]string{"add", "--"}, chosen...)...); err != nil {
		fail("git add failed")
		return 1
	}

	// secret scan on the staged additions
	diff, _ := git(append([]string{"diff", "--cached", "-U0", "--"}, chosen...)...)
	var hits []string
	for _, l := range strings.Split(diff, "\n") {
		if strings.HasPrefix(l, "+") && !strings.HasPrefix(l, "+++") && secretRe.MatchString(l) {
			if len(l) > 120 {
				l = l[:120] + "…"
			}
			hits = append(hits, l)
		}
	}
	if len(hits) > 0 {
		blank()
		warn(sPink.Render("this looks like it might contain secrets:"))
		for _, h := range hits {
			note(h)
		}
		if !confirm("commit anyway?", false) {
			git(append([]string{"reset", "-q", "--"}, chosen...)...)
			warn("cancelled, nothing committed")
			return 1
		}
	}

	if msg == "" {
		def := "Update " + strings.Join(chosen, ", ")
		if len(def) > 72 {
			def = fmt.Sprintf("Update %d files", len(chosen))
		}
		if err := runForm(huh.NewInput().Title("message").Placeholder(def).Value(&msg)); err != nil {
			git(append([]string{"reset", "-q", "--"}, chosen...)...)
			warn("cancelled, nothing committed")
			return 0
		}
		if strings.TrimSpace(msg) == "" {
			msg = def
		}
	}

	if o, err := git("commit", "-q", "-m", msg); err != nil {
		fail("commit failed: " + o)
		return 1
	}
	ok("saved " + branchTag())
	if push {
		if err := runLive(dotfilesDir(), "git", "push", "-q"); err != nil {
			fail("push failed — your save is committed locally; try edge save again later")
			return 1
		}
		ok("pushed to GitHub")
	}
	if isWSL() {
		if w, err := windows(); err == nil && len(drift(w)) > 0 {
			note("windows copies are out of date — run edge sync")
		}
	}
	blank()
	return 0
}

// ---------- edge link ----------

func cmdLink([]string) int {
	banner("link")
	ls, err := links()
	if err != nil {
		fail("couldn't read install.sh: " + err.Error())
		return 1
	}
	home, _ := os.UserHomeDir()
	backup := filepath.Join(home, ".dotfiles-backup")
	made := 0
	for _, l := range ls {
		if cur, err := os.Readlink(l.Dst); err == nil && cur == l.Src {
			continue
		}
		if _, err := os.Stat(l.Src); err != nil {
			continue // file not in this checkout
		}
		_ = os.MkdirAll(filepath.Dir(l.Dst), 0o755)
		if _, err := os.Lstat(l.Dst); err == nil {
			rel := strings.TrimPrefix(l.Dst, home+"/")
			b := filepath.Join(backup, rel)
			_ = os.MkdirAll(filepath.Dir(b), 0o755)
			_ = os.Rename(l.Dst, b)
			note("backed up " + rel)
		}
		if err := os.Symlink(l.Src, l.Dst); err != nil {
			fail(l.Dst + ": " + err.Error())
			continue
		}
		ok("linked " + strings.Replace(l.Dst, home, "~", 1))
		made++
	}
	if made == 0 {
		ok("all links already in place")
	}
	blank()
	return 0
}

// ---------- edge pull ----------

func cmdPull([]string) int {
	banner("pull")
	before, _ := git("rev-parse", "HEAD")
	if len(changedFiles()) > 0 {
		warn("you have unsaved changes — git will refuse if they clash; edge save first if it does")
	}
	if err := runLive(dotfilesDir(), "git", "pull", "--ff-only", "-q"); err != nil {
		fail("pull failed")
		return 1
	}
	after, _ := git("rev-parse", "HEAD")
	if before == after {
		ok("already up to date " + branchTag())
		blank()
		return 0
	}
	log, _ := git("log", "--format=%s", before+".."+after)
	ok("pulled " + branchTag())
	for _, l := range strings.Split(log, "\n") {
		note("· " + l)
	}
	changed, _ := git("diff", "--name-only", before, after)

	cmdLinkQuiet()

	if strings.Contains(changed, "zsh/zshrc") {
		markReload()
		note("zshrc changed — reloading your shell")
	}
	rebuilt := false
	if strings.Contains(changed, "tools/edge/") {
		rebuilt = rebuildSelf()
	}
	if isWSL() {
		if w, err := windows(); err == nil {
			if d := drift(w); len(d) > 0 {
				blank()
				names := []string{}
				for _, p := range d {
					names = append(names, p.Item.Name)
				}
				if confirm("update windows copies too? ("+strings.Join(names, ", ")+")", true) {
					if rebuilt {
						// this process is still the old edge; let the fresh build do the sync
						execSelf("sync")
					}
					return cmdSync(nil)
				}
			}
		}
	}
	blank()
	return 0
}

func cmdLinkQuiet() {
	ls, err := links()
	if err != nil {
		return
	}
	for _, l := range ls {
		if cur, err := os.Readlink(l.Dst); err == nil && cur == l.Src {
			continue
		}
		cmdLink(nil)
		return
	}
}

func selfPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "bin", "edge")
}

func rebuildSelf() bool {
	if !have("go") {
		warn("edge itself changed but Go isn't installed here — not rebuilt")
		return false
	}
	step("edge itself changed — rebuilding")
	if err := runLive(repo("tools", "edge"), "go", "build", "-o", selfPath(), "."); err != nil {
		fail("rebuild failed")
		return false
	}
	ok("rebuilt")
	return true
}

// execSelf replaces this process with the freshly built edge (only returns if that fails)
func execSelf(args ...string) {
	bin := selfPath()
	_ = syscall.Exec(bin, append([]string{bin}, args...), os.Environ())
}
