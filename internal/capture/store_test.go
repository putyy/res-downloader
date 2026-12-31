package capture

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStreamCaptureCompletesForCaptureFile(t *testing.T) {
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	if err := store.StartStream("plugin\x00video"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.AppendStream("plugin\x00video", []byte("video-")); err != nil {
		t.Fatal(err)
	}
	if _, err := store.AppendStream("plugin\x00video", []byte("bytes")); err != nil {
		t.Fatal(err)
	}
	if err := store.CompleteStream("plugin\x00video"); err != nil {
		t.Fatal(err)
	}

	destination := filepath.Join(t.TempDir(), "capture.bin")
	if err := store.CopyComplete(context.Background(), "plugin\x00video", destination, nil); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(destination)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "video-bytes" {
		t.Fatalf("capture is %q", raw)
	}
}

func TestStartupSweepPrunesExpiredDirectoriesInBatches(t *testing.T) {
	root := t.TempDir()
	old := time.Now().Add(-captureCacheTTL - time.Hour)
	for i := 0; i < pruneBatchSize+1; i++ {
		dir := filepath.Join(root, fmt.Sprintf("%064x", i))
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(dir, old, old); err != nil {
			t.Fatal(err)
		}
	}
	fresh := fmt.Sprintf("%064x", pruneBatchSize+1)
	if err := os.Mkdir(filepath.Join(root, fresh), 0700); err != nil {
		t.Fatal(err)
	}
	store, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	store.pruneWG.Wait()
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != fresh {
		t.Fatalf("unexpected entries after sweep: %v", entries)
	}
}

func TestFirstAccessBeforeStartupSweepDiscardsExpiredCapture(t *testing.T) {
	root := t.TempDir()
	const key = "expired"
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(key)))
	dir := filepath.Join(root, digest)
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "data.bin")
	if err := os.WriteFile(path, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "metadata.json"), []byte(`{"mode":"stream-file","total":3,"complete":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-captureCacheTTL - time.Hour)
	if err := os.Chtimes(dir, old, old); err != nil {
		t.Fatal(err)
	}

	// Simulate the interval after the sweep's stat but before it reserves
	// this digest. The first lookup has to enforce expiry on its own.
	store := &Store{root: root, entries: make(map[string]*entry), cutoff: time.Now().Add(-captureCacheTTL)}
	defer store.Close()
	if _, _, err := store.OpenComplete(key); !errors.Is(err, ErrIncomplete) {
		t.Fatalf("expired capture was available: %v", err)
	}
	if err := store.StartStream(key); err != nil {
		t.Fatal(err)
	}
	if _, err := store.AppendStream(key, []byte("new")); err != nil {
		t.Fatal(err)
	}
	store.removeExpired(digest)
	if data, err := os.ReadFile(path); err != nil || string(data) != "new" {
		t.Fatalf("sweep removed a reused capture: %q, %v", data, err)
	}
}
