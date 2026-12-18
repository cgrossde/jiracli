//go:build !windows

package install

import "errors"

// Supported reports that jiracli installs itself on this OS. macOS uses Homebrew.
const Supported = false

func DefaultDirs() []string { return nil }

func AddToUserPath(string) (bool, error) {
	return false, errors.New("PATH changes are only automated on Windows")
}
