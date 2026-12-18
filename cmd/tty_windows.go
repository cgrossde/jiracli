//go:build windows

package cmd

import (
	"errors"
	"io"
	"os"

	"golang.org/x/term"
)

// openTTY opens the console input buffer for reading and uses stderr for the
// prompt. Processes spawned by agents or IDEs often have a hidden console:
// CONIN$ opens there but never receives input, so a read would block forever.
// Requiring stderr to be a console limits prompting to a console the user sees.
func openTTY() (in io.Reader, out io.Writer, closeTTY func(), err error) {
	if !term.IsTerminal(int(os.Stderr.Fd())) {
		return nil, nil, nil, errors.New("stderr is not a console")
	}
	conin, err := os.OpenFile("CONIN$", os.O_RDWR, 0)
	if err != nil {
		return nil, nil, nil, err
	}
	return conin, os.Stderr, func() { conin.Close() }, nil
}
