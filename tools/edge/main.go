// edge — one command for the Journey's Edge dotfiles: save, pull, sync to Windows,
// update everything, health checks, and keeping the atlas server in step.
package main

import (
	"fmt"
	"os"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

type command struct {
	name, desc string
	run        func([]string) int
}

func commands() []command {
	return []command{
		{"status", "what's changed, what's unpushed, what's out of date on Windows", cmdStatus},
		{"save", "pick changes, check for secrets, commit and push", cmdSave},
		{"pull", "get the latest, re-link, reload your shell, offer a Windows sync", cmdPull},
		{"sync", "copy Windows configs into place and apply them", cmdSync},
		{"update", "update packages, starship, spicetify, Windows apps", cmdUpdate},
		{"doctor", "check tools, links, Windows copies and risky settings", cmdDoctor},
		{"atlas", "pull the latest dotfiles on the server (`edge atlas ssh` to log in)", cmdAtlas},
		{"link", "create any missing symlinks from install.sh", cmdLink},
	}
}

func usage() {
	banner("journey's edge dotfiles")
	fmt.Println()
	for _, c := range commands() {
		fmt.Printf("   %s %s\n", sCyan.Render(fmt.Sprintf("%-7s", c.name)), dim(c.desc))
	}
	fmt.Println()
	fmt.Println("   " + dim("run with no command for the menu · ") + sLav.Render("edge save -a -m \"msg\"") +
		dim(" · ") + sLav.Render("edge sync -n") + dim(" (dry run)"))
	fmt.Println()
}

func menu() int {
	banner("journey's edge dotfiles")
	var pick string
	opts := []huh.Option[string]{}
	for _, c := range commands() {
		opts = append(opts, huh.NewOption(fmt.Sprintf("%-7s %s", c.name, dim(c.desc)), c.name))
	}
	if err := runForm(huh.NewSelect[string]().Title("what are we doing?").Options(opts...).Value(&pick)); err != nil {
		return 0
	}
	return dispatch(pick, nil)
}

func dispatch(name string, args []string) int {
	for _, c := range commands() {
		if c.name == name {
			return c.run(args)
		}
	}
	fail("unknown command: " + name)
	usage()
	return 2
}

func main() {
	// WSL doesn't pass COLORTERM through, so colour detection falls back to 256 colours and
	// the palette turns into dark blues. Windows Terminal does true colour — say so.
	if os.Getenv("COLORTERM") == "" && os.Getenv("NO_COLOR") == "" {
		lipgloss.SetColorProfile(termenv.TrueColor)
	}
	if _, err := os.Stat(repo(".git")); err != nil {
		fail("no dotfiles repo at " + dotfilesDir() + " (set EDGE_DOTFILES)")
		os.Exit(1)
	}
	if len(os.Args) < 2 {
		os.Exit(menu())
	}
	switch os.Args[1] {
	case "-h", "--help", "help":
		usage()
		return
	}
	os.Exit(dispatch(os.Args[1], os.Args[2:]))
}
