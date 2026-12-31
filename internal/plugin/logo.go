package plugin

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"io"
	"os"
	"path/filepath"
)

// MaxLogoSize bounds the optional logo.png before base64 encoding.
const MaxLogoSize = 32 << 10

// ReadLogo ignores missing or invalid artwork without affecting plugin loading.
func ReadLogo(directory string) []byte {
	const name = "logo.png"
	info, err := os.Lstat(filepath.Join(directory, name))
	if err != nil || !info.Mode().IsRegular() || info.Size() > MaxLogoSize {
		return nil
	}
	file, err := os.OpenInRoot(directory, name)
	if err != nil {
		return nil
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, MaxLogoSize+1))
	if err != nil || !validLogo(raw) {
		return nil
	}
	return raw
}

// EncodeLogo validates artwork from the tagged plugin repository for the store.
func EncodeLogo(raw []byte) string {
	if !validLogo(raw) {
		return ""
	}
	return base64.StdEncoding.EncodeToString(raw)
}

func validLogo(raw []byte) bool {
	if !validLogoHeader(raw) {
		return false
	}
	_, err := png.Decode(bytes.NewReader(raw))
	return err == nil
}

func validLogoHeader(raw []byte) bool {
	// The PNG decoder ignores APNG's animation control chunk. WebViews play it.
	if len(raw) > MaxLogoSize || bytes.Contains(raw, []byte("\x00\x00\x00\x08acTL")) {
		return false
	}
	config, err := png.DecodeConfig(bytes.NewReader(raw))
	return err == nil && config.Width <= 256 && config.Height <= 256
}

// Check the size and format without decompressing every image on each cache
// read. The WebView falls back to initials if the image data cannot be decoded.
func validStoreLogo(encoded string) bool {
	if len(encoded) > base64.StdEncoding.EncodedLen(MaxLogoSize) {
		return false
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	return err == nil && validLogoHeader(raw)
}
