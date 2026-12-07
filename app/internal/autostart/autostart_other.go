//go:build !windows && !darwin

package autostart

import (
	"os"
	"path/filepath"
)

func entryPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "autostart", "quote0-link.desktop"), nil
}

func Enabled() (bool, error) {
	path, err := entryPath()
	if err != nil {
		return false, err
	}
	return fileEnabled(path)
}

func Set(executable string, enabled bool) error {
	path, err := entryPath()
	if err != nil {
		return err
	}
	return fileSet(path, desktopEntry(executable), enabled)
}
