package autostart

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFileSetToggles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "entry")
	for _, enabled := range []bool{true, true, false, false} {
		if err := fileSet(path, []byte("x"), enabled); err != nil {
			t.Fatal(err)
		}
		if got, err := fileEnabled(path); err != nil || got != enabled {
			t.Fatalf("enabled=%v err=%v, want %v", got, err, enabled)
		}
	}
}

func TestLaunchAgent(t *testing.T) {
	plist, err := launchAgent("/Applications/A & B.app/Contents/MacOS/quote0-link")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(plist), "<string>/usr/bin/open</string>\n    <string>/Applications/A &amp; B.app</string>\n    <string>--args</string>\n    <string>--autostart</string>") {
		t.Fatalf("unexpected plist:\n%s", plist)
	}
	if _, err := launchAgent("/private/var/folders/x/AppTranslocation/y/d/Quote0 Link.app/Contents/MacOS/quote0-link"); err == nil {
		t.Fatal("accepted a translocated app")
	}
}

func TestDesktopEntryQuotesExec(t *testing.T) {
	entry := string(desktopEntry(`/opt/q "1"/$HOME%/link`))
	if !strings.Contains(entry, `Exec="/opt/q \"1\"/\$HOME%%/link" --autostart`) {
		t.Fatalf("unexpected entry:\n%s", entry)
	}
}
