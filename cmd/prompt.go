package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/mattn/go-isatty"
	"golang.org/x/term"
)

// checkHiddenInput refuses an interactive PAT prompt in Git Bash's mintty
// window: its stdin is a pipe, not a console, so the PAT would be echoed as
// it is pasted. It prints a runnable winpty command instead.
func checkHiddenInput() error {
	if !isatty.IsCygwinTerminal(os.Stdin.Fd()) {
		return nil
	}
	retry := append([]string{"winpty"}, os.Args...)
	for i, arg := range retry {
		if arg == "" || strings.ContainsAny(arg, " \t'\"\\$`!*?;&|<>()") {
			retry[i] = "'" + strings.ReplaceAll(arg, "'", `'\''`) + "'"
		}
	}
	return fmt.Errorf("this Git Bash window (mintty) cannot hide the PAT as you paste it — run: %s (or use PowerShell or Windows Terminal, or pass --pat-file <path>)", strings.Join(retry, " "))
}

// authPrompt prints label to stderr and reads a line from stdin.
func authPrompt(label string) string {
	fmt.Fprint(os.Stderr, label)
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		return strings.TrimSpace(scanner.Text())
	}
	return ""
}

// authPromptSecret prints label to stderr and reads input with echo disabled.
// Falls back to plain readline when stdin is not a terminal (e.g. pipe).
func authPromptSecret(label string) string {
	fmt.Fprint(os.Stderr, label)
	fd := int(os.Stdin.Fd())
	if term.IsTerminal(fd) {
		b, err := term.ReadPassword(fd)
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return ""
		}
		return string(b)
	}
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		return strings.TrimSpace(scanner.Text())
	}
	return ""
}

// authPromptYesNo defaults to N on empty input.
func authPromptYesNo(label string) bool {
	return authPromptYesNoDefault(label, false)
}

// authPromptYesNoDefault is authPromptYesNo with configurable default.
func authPromptYesNoDefault(label string, defaultYes bool) bool {
	fmt.Fprint(os.Stderr, label)
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			return defaultYes
		}
		return strings.EqualFold(text, "y") || strings.EqualFold(text, "yes")
	}
	return defaultYes
}

// promptApply reads a y/n decision from the controlling terminal so it survives
// stdin redirection. Returns (decision, ttyAvailable). If no terminal is
// available (CI, container, agent subprocess), returns (false, false) — caller
// treats as non-interactive.
func promptApply() (apply bool, ttyAvailable bool) {
	in, out, closeTTY, err := openTTY()
	if err != nil {
		return false, false
	}
	defer closeTTY()
	fmt.Fprint(out, "Apply? [y/N]: ")
	scanner := bufio.NewScanner(in)
	if scanner.Scan() {
		text := strings.TrimSpace(scanner.Text())
		return strings.EqualFold(text, "y") || strings.EqualFold(text, "yes"), true
	}
	return false, true
}
