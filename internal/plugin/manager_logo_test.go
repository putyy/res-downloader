package plugin

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

func TestPluginStatusRefreshesOptionalLogo(t *testing.T) {
	manager := newInstallTestPluginManager(t)
	logo := testLogoPNG(t, 16, 16)
	archive := pluginTestArchive(t, map[string]string{
		"plugin.json": `{"id":"test.logo","name":"Logo","version":"1.0.0","apiVersion":1,"runtime":"javascript",
			"entry":"main.js","permissions":{"domains":["example.com"],"capabilities":[]},"match":[]}`,
		"main.js":  "function onObservation() {}",
		"logo.png": string(logo),
	})
	manifest, err := manager.InstallArchive(archive)
	if err != nil {
		t.Fatal(err)
	}
	checkStatus := func(enabled bool, want string) {
		t.Helper()
		status, ok := manager.Status(manifest.ID)
		if !ok || status.Loaded != enabled || status.Error != "" || status.Logo != want {
			t.Fatalf("unexpected plugin status: %+v", status)
		}
	}
	encoded := base64.StdEncoding.EncodeToString(logo)
	checkStatus(true, encoded)
	if err := manager.SetEnabled(manifest.ID, false); err != nil {
		t.Fatal(err)
	}
	checkStatus(false, encoded)
	if err := os.WriteFile(filepath.Join(manager.pluginDir, manifest.ID, "logo.png"), []byte("invalid PNG"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := manager.SetEnabled(manifest.ID, true); err != nil {
		t.Fatal(err)
	}
	checkStatus(true, "")
}
