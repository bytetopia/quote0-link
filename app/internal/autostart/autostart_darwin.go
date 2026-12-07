package autostart

import (
	"os"
	"path/filepath"
)

func agentPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library", "LaunchAgents", label+".plist"), nil
}

func Enabled() (bool, error) {
	path, err := agentPath()
	if err != nil {
		return false, err
	}
	return fileEnabled(path)
}

func Set(executable string, enabled bool) error {
	path, err := agentPath()
	if err != nil {
		return err
	}
	var content []byte
	if enabled {
		if content, err = launchAgent(executable); err != nil {
			return err
		}
	}
	return fileSet(path, content, enabled)
}
