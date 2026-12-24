package setup

import (
	"os"
	"path/filepath"
	"testing"
)

func TestVerifyPersonalManifest(t *testing.T) {
	p := sandbox(t)
	must(t, p.Install([]byte("installed"), nil))
	must(t, p.VerifyLocalPlugin())
	for _, name := range []string{"manifest.json", "code.js", "ui.html", ".pair"} {
		path := filepath.Join(p.PluginDir(), name)
		previous := disk(t, path)
		must(t, os.WriteFile(path, []byte("changed"), 0600))
		if p.VerifyLocalPlugin() == nil {
			t.Fatal("changed", name)
		}
		must(t, os.WriteFile(path, previous, 0600))
	}
}
