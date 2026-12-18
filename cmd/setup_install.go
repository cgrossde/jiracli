package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/term"

	"github.com/cgrossde/jiracli/internal/install"
)

// setupInstall is the Windows-only first setup step: copy the running
// jiracli.exe into a stable folder and put that folder on the user PATH, so
// new terminals and AI agents find `jiracli`. macOS installs via Homebrew.
func setupInstall(ctx context.Context, out io.Writer, installDir string) error {
	dirs := install.DefaultDirs()
	confirm := func(dir string) bool {
		// Scripted runs never change PATH silently; they get the command to run.
		if !term.IsTerminal(int(os.Stdin.Fd())) {
			return false
		}
		return authPromptYesNoDefault("Install jiracli to "+dir+" and add it to your PATH? [Y/n]: ", true)
	}
	if installDir != "" {
		dir, err := filepath.Abs(installDir)
		if err != nil {
			return fmt.Errorf("--install-dir: %w — pass an absolute folder path", err)
		}
		dirs = []string{dir}
		confirm = func(string) bool { return true }
	}

	result, err := install.Run(ctx, install.Options{Dirs: dirs, Confirm: confirm, Log: out})
	if errors.Is(err, install.ErrBlocked) {
		return fmt.Errorf("%w — SAP endpoint protection blocks unsigned programs outside C:\\SAPDevelop unless your PC is in the Developers group: file an IT ticket for KB0659227 (assignment group \"SAPIT CS Advanced - Secure Services (Client Protection)\"), then run: jiracli setup (or skip this step: jiracli setup --no-install)", err)
	}
	if err != nil {
		return err
	}
	switch {
	case result.Declined:
		fmt.Fprintf(out, "Not installed — run: jiracli setup --install-dir %q\n", result.Dir)
	case result.PathAdded:
		fmt.Fprintf(out, "✓ installed at %s; added %s to your user PATH — open a new terminal and restart your AI agent, then run: jiracli\n", result.Path, result.Dir)
	default:
		fmt.Fprintf(out, "✓ installed at %s (already on PATH)\n", result.Path)
	}
	return nil
}
