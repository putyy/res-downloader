package plugin

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func testLogoPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, width, height))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestOptionalPluginLogo(t *testing.T) {
	root := t.TempDir()
	if ReadLogo(root) != nil {
		t.Fatal("missing logo should be ignored")
	}
	path := filepath.Join(root, "logo.png")
	logo := testLogoPNG(t, 256, 256)
	if err := os.WriteFile(path, logo, 0600); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(ReadLogo(root), logo) || EncodeLogo(logo) != base64.StdEncoding.EncodeToString(logo) {
		t.Fatal("valid logo did not round-trip")
	}
	for name, raw := range map[string][]byte{
		"invalid":   []byte("not an image"),
		"truncated": logo[:len(logo)-1],
		"large":     append(bytes.Clone(logo), make([]byte, MaxLogoSize)...),
		"wide":      testLogoPNG(t, 257, 8),
		"tall":      testLogoPNG(t, 8, 257),
	} {
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
		if ReadLogo(root) != nil || EncodeLogo(raw) != "" {
			t.Errorf("%s logo should be ignored", name)
		}
	}
}

func TestReadLogoRejectsSymlinks(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "other.png"), testLogoPNG(t, 40, 40), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("other.png", filepath.Join(root, "logo.png")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if ReadLogo(root) != nil {
		t.Fatal("read logo through a symlink")
	}
}

func TestDecodeStoreDropsInvalidLogoOnly(t *testing.T) {
	index := validPluginStoreTestIndex()
	valid := EncodeLogo(testLogoPNG(t, 40, 40))
	for _, encoded := range []string{valid, "", "https://example.com/logo.png", base64.StdEncoding.EncodeToString(testLogoPNG(t, 257, 8))} {
		index.Extensions[0].Logo = encoded
		raw, err := json.Marshal(index)
		if err != nil {
			t.Fatal(err)
		}
		got, err := decodePluginStoreIndex(raw)
		if err != nil {
			t.Fatal(err)
		}
		want := index.Extensions[0]
		if encoded != valid {
			want.Logo = ""
		}
		if entry := got.Extensions[0]; entry.Logo != want.Logo || entry.ID != want.ID || entry.Status != want.Status {
			t.Fatalf("unexpected store entry: %+v", entry)
		}
	}
}
