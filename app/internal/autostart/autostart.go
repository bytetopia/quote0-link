// Package autostart registers the app to start when the user logs in, using
// per-user mechanisms that need no administrator rights: the HKCU Run key on
// Windows, a LaunchAgent on macOS and an XDG autostart entry elsewhere.
package autostart

import (
	"bytes"
	"encoding/xml"
	"errors"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/bytetopia/quote0-link/app/internal/plugin"
)

const (
	name  = "Quote0 Link"
	label = "io.github.bytetopia.quote0-link"
	// Flag is passed to the app when it is started at login, so it can stay
	// in the tray instead of opening the admin page.
	Flag = "--autostart"
)

func fileEnabled(path string) (bool, error) {
	_, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func fileSet(path string, content []byte, enabled bool) error {
	if !enabled {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	if current, err := os.ReadFile(path); err == nil && bytes.Equal(current, content) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return plugin.AtomicWrite(path, content)
}

// launchAgent builds a LaunchAgent that opens the .app bundle (so macOS treats
// it as a normal app launch) or runs a bare binary directly.
func launchAgent(executable string) ([]byte, error) {
	if strings.Contains(executable, "/AppTranslocation/") {
		return nil, errors.New("请先把 Quote0 Link.app 移到「应用程序」文件夹，从那里打开后再开启开机启动")
	}
	arguments := []string{executable, Flag}
	if bundle := path.Dir(path.Dir(path.Dir(executable))); strings.HasSuffix(bundle, ".app") {
		arguments = []string{"/usr/bin/open", bundle, "--args", Flag}
	}
	var plist bytes.Buffer
	plist.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>` + label + `</string>
  <key>ProgramArguments</key>
  <array>
`)
	for _, argument := range arguments {
		plist.WriteString("    <string>")
		if err := xml.EscapeText(&plist, []byte(argument)); err != nil {
			return nil, err
		}
		plist.WriteString("</string>\n")
	}
	plist.WriteString(`  </array>
  <key>RunAtLoad</key>
  <true/>
  <key>ProcessType</key>
  <string>Interactive</string>
</dict>
</plist>
`)
	return plist.Bytes(), nil
}

// desktopEntry builds an XDG autostart entry; Exec quoting follows the
// Desktop Entry Specification.
func desktopEntry(executable string) []byte {
	quoted := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", `$`, `\$`, `%`, `%%`).Replace(executable)
	return []byte("[Desktop Entry]\nType=Application\nName=" + name + "\nExec=\"" + quoted + "\" " + Flag + "\nX-GNOME-Autostart-enabled=true\n")
}
