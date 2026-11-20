package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
)

// Journey's Edge palette (same values as starship/fastfetch/btop)
var (
	cInk      = lipgloss.Color("#16161f")
	cSlate    = lipgloss.Color("#2a2a3c")
	cMist     = lipgloss.Color("#7c7a95")
	cSnow     = lipgloss.Color("#e4e1f2")
	cLavender = lipgloss.Color("#b9a7ef")
	cLantern  = lipgloss.Color("#f2b866")
	cPink     = lipgloss.Color("#ff6fae")
	cCyan     = lipgloss.Color("#5ee6f0")
	cMeadow   = lipgloss.Color("#9fd4a3")
	cEmber    = lipgloss.Color("#f2788c")
)

var (
	sTitle = lipgloss.NewStyle().Foreground(cLavender).Bold(true)
	sMist  = lipgloss.NewStyle().Foreground(cMist)
	sSnow  = lipgloss.NewStyle().Foreground(cSnow)
	sLav   = lipgloss.NewStyle().Foreground(cLavender)
	sCyan  = lipgloss.NewStyle().Foreground(cCyan)
	sPink  = lipgloss.NewStyle().Foreground(cPink)
	sAmber = lipgloss.NewStyle().Foreground(cLantern)
	sOK    = lipgloss.NewStyle().Foreground(cMeadow)
	sErr   = lipgloss.NewStyle().Foreground(cEmber)
)

func banner(sub string) {
	star := sPink.Render("✦")
	name := sTitle.Render("edge")
	line := sMist.Render(" // ")
	fmt.Println()
	fmt.Println(" " + star + " " + name + line + sMist.Render(sub))
	fmt.Println(" " + sMist.Render(strings.Repeat("─", 34)))
}

func step(msg string)     { fmt.Println(" " + sLav.Render("▸") + " " + sSnow.Render(msg)) }
func ok(msg string)       { fmt.Println(" " + sOK.Render("✓") + " " + msg) }
func warn(msg string)     { fmt.Println(" " + sAmber.Render("!") + " " + msg) }
func fail(msg string)     { fmt.Println(" " + sErr.Render("✗") + " " + msg) }
func note(msg string)     { fmt.Println("   " + sMist.Render(msg)) }
func blank()              { fmt.Println() }
func dim(s string) string { return sMist.Render(s) }

// huh theme in Journey's Edge colours
func edgeTheme() *huh.Theme {
	t := huh.ThemeBase()

	t.Focused.Base = t.Focused.Base.BorderForeground(cLavender)
	t.Focused.Title = t.Focused.Title.Foreground(cLavender).Bold(true)
	t.Focused.Description = t.Focused.Description.Foreground(cMist)
	t.Focused.ErrorIndicator = t.Focused.ErrorIndicator.Foreground(cEmber)
	t.Focused.ErrorMessage = t.Focused.ErrorMessage.Foreground(cEmber)
	t.Focused.SelectSelector = t.Focused.SelectSelector.Foreground(cPink).SetString("❯ ")
	t.Focused.Option = t.Focused.Option.Foreground(cSnow)
	t.Focused.SelectedOption = t.Focused.SelectedOption.Foreground(cCyan)
	t.Focused.SelectedPrefix = lipgloss.NewStyle().Foreground(cCyan).SetString("◆ ")
	t.Focused.UnselectedPrefix = lipgloss.NewStyle().Foreground(cMist).SetString("◇ ")
	t.Focused.MultiSelectSelector = t.Focused.MultiSelectSelector.Foreground(cPink).SetString("❯ ")
	t.Focused.UnselectedOption = t.Focused.UnselectedOption.Foreground(cSnow)
	t.Focused.FocusedButton = t.Focused.FocusedButton.Foreground(cInk).Background(cLavender)
	t.Focused.BlurredButton = t.Focused.BlurredButton.Foreground(cMist).Background(cSlate)
	t.Focused.TextInput.Cursor = t.Focused.TextInput.Cursor.Foreground(cPink)
	t.Focused.TextInput.Placeholder = t.Focused.TextInput.Placeholder.Foreground(cMist)
	t.Focused.TextInput.Prompt = t.Focused.TextInput.Prompt.Foreground(cLavender)
	t.Focused.Next = t.Focused.FocusedButton

	t.Blurred = t.Focused
	t.Blurred.Base = t.Blurred.Base.BorderStyle(lipgloss.HiddenBorder())
	t.Help.ShortKey = t.Help.ShortKey.Foreground(cLavender)
	t.Help.ShortDesc = t.Help.ShortDesc.Foreground(cMist)
	t.Help.ShortSeparator = t.Help.ShortSeparator.Foreground(cMist)
	t.Help.FullKey = t.Help.ShortKey
	t.Help.FullDesc = t.Help.ShortDesc
	t.Help.FullSeparator = t.Help.ShortSeparator
	return t
}

func runForm(fields ...huh.Field) error {
	return huh.NewForm(huh.NewGroup(fields...)).WithTheme(edgeTheme()).Run()
}

func confirm(q string, def bool) bool {
	v := def
	if err := runForm(huh.NewConfirm().Title(q).Affirmative("yes").Negative("no").Value(&v)); err != nil {
		return false
	}
	return v
}
