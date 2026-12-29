package download

import (
	"bytes"
	"path/filepath"
	"testing"

	shared "res-downloader/internal/model"

	bolt "go.etcd.io/bbolt"
)

func TestDownloadTaskStorePersistsPlanWithoutSelectedHeaders(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "tasks.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	task := shared.DownloadTaskRecord{
		ID: "task", ResourceID: "resource", State: shared.DownloadTaskPending,
		SaveDirectory: filepath.Join("downloads", "target"),
		TempPath:      filepath.Join("downloads", "target", taskWorkspaceDirectory, "task"),
		Resource:      shared.ResourceCandidate{ID: "resource", Tracks: []shared.ResourceTrack{{ID: "video", Headers: map[string]string{"Cookie": "secret", "Referer": "kept"}, NonPersistentHeaders: []string{"cookie"}}}},
		Plan:          shared.DownloadPlan{Inputs: []shared.DownloadInput{{ID: "video", Headers: map[string]string{"Cookie": "secret", "Referer": "kept"}}}},
	}
	if err := store.Upsert(task); err != nil {
		t.Fatal(err)
	}
	tasks, err := store.List()
	if err != nil || len(tasks) != 1 {
		t.Fatalf("tasks=%#v err=%v", tasks, err)
	}
	if _, exists := tasks[0].Plan.Inputs[0].Headers["Cookie"]; exists {
		t.Fatal("task plan persisted Cookie")
	}
	if tasks[0].Plan.Inputs[0].Headers["Referer"] != "kept" {
		t.Fatal("task plan removed an unmarked header")
	}
	if tasks[0].SaveDirectory != task.SaveDirectory || tasks[0].TempPath != task.TempPath {
		t.Fatalf("task paths were not persisted: %#v", tasks[0])
	}
	if task.Plan.Inputs[0].Headers["Cookie"] != "secret" {
		t.Fatal("in-memory task was mutated")
	}
}

func TestDownloadTaskStoreScrubsCollectionItemHeaders(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "tasks.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	task := shared.DownloadTaskRecord{
		ID: "collection", ResourceID: "parent", State: shared.DownloadTaskPending,
		Items: []shared.DownloadTaskItem{{
			Resource: shared.ResourceCandidate{ID: "child", Tracks: []shared.ResourceTrack{{
				ID: "video", Headers: map[string]string{"Authorization": "secret", "Referer": "kept"},
				NonPersistentHeaders: []string{"authorization"},
			}}},
			Plan: shared.DownloadPlan{Inputs: []shared.DownloadInput{{
				ID: "video", Headers: map[string]string{"Authorization": "secret", "Referer": "kept"},
			}}},
		}},
	}
	if err := store.Upsert(task); err != nil {
		t.Fatal(err)
	}
	tasks, err := store.List()
	if err != nil || len(tasks) != 1 {
		t.Fatalf("tasks=%#v err=%v", tasks, err)
	}
	item := tasks[0].Items[0]
	if _, exists := item.Resource.Tracks[0].Headers["Authorization"]; exists {
		t.Fatal("collection resource persisted Authorization")
	}
	if _, exists := item.Plan.Inputs[0].Headers["Authorization"]; exists {
		t.Fatal("collection plan persisted Authorization")
	}
	if item.Plan.Inputs[0].Headers["Referer"] != "kept" {
		t.Fatal("collection plan removed an unmarked header")
	}
}

func TestTaskIndexRebuildsLegacyAndDowngradedDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.db")
	legacyWrite := func(raw string) {
		t.Helper()
		db, err := bolt.Open(path, 0600, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		if err := db.Update(func(tx *bolt.Tx) error {
			b, err := tx.CreateBucketIfNotExists(bucketName)
			if err != nil {
				return err
			}
			return b.Put([]byte("t"), []byte(raw))
		}); err != nil {
			t.Fatal(err)
		}
	}
	check := func(raw, state string) {
		t.Helper()
		s, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		items, err := s.Index()
		if err != nil || len(items) != 1 || items[0].State != state || items[0].ResourceID != "r" {
			t.Fatalf("index = %+v, err = %v", items, err)
		}
		if err := s.db.View(func(tx *bolt.Tx) error {
			if !bytes.Equal(tx.Bucket(bucketName).Get([]byte("t")), []byte(raw)) {
				t.Error("rebuilding the index rewrote the legacy task")
			}
			if bytes.Contains(tx.Bucket(taskIndexBucket).Get([]byte("t")), []byte("details")) {
				t.Error("resource details leaked into the startup index")
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	first := `{"id":"t","resourceId":"r","state":"pending","resource":{"title":"details"}}`
	legacyWrite(first)
	check(first, "pending")
	// The old application updates the same key without touching the index.
	second := `{"id":"t","resourceId":"r","state":"completed","resource":{"title":"details"}}`
	legacyWrite(second)
	check(second, "completed")
}

func TestTaskIndexBatchLookupAndCleanup(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "tasks.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a := shared.DownloadTaskRecord{
		ID: "a", ResourceID: "r", State: shared.DownloadTaskInterrupted, CreatedAt: 10, UpdatedAt: 20,
		Resumable: true, SaveDirectory: "downloads", TempPath: "workspace",
	}
	b := shared.DownloadTaskRecord{ID: "b", ResourceID: "r2", State: shared.DownloadTaskPending, Recording: true}
	if err := s.UpsertMany([]shared.DownloadTaskRecord{a, b}); err != nil {
		t.Fatal(err)
	}
	items, err := s.Index()
	if err != nil || len(items) != 2 || items[0] != taskIndex(a) || items[1] != taskIndex(b) {
		t.Fatalf("index = %+v, err = %v", items, err)
	}
	// A failed second write must roll back the first task and its index entry.
	changed := a
	changed.State = shared.DownloadTaskCompleted
	if err := s.UpsertMany([]shared.DownloadTaskRecord{changed, {}}); err == nil {
		t.Fatal("expected an empty key to abort the batch")
	}
	tasks, err := s.Lookup([]string{"b", "missing", "a"})
	if err != nil || len(tasks) != 2 || tasks[0].ID != "b" || tasks[1].State != a.State {
		t.Fatalf("lookup = %+v, err = %v", tasks, err)
	}
	if items, err := s.Index(); err != nil || len(items) != 2 || items[0] != taskIndex(a) {
		t.Fatalf("index after rollback = %+v, err = %v", items, err)
	}
	workspaces, err := s.DeleteWithWorkspaces([]string{"a", "missing"})
	want := taskWorkspace{ID: a.ID, SaveDirectory: a.SaveDirectory, TempPath: a.TempPath}
	if err != nil || len(workspaces) != 1 || workspaces[0] != want {
		t.Fatalf("workspaces = %+v, err = %v", workspaces, err)
	}
	if items, err := s.Index(); err != nil || len(items) != 1 || items[0] != taskIndex(b) {
		t.Fatalf("index after delete = %+v, err = %v", items, err)
	}
	if err := s.Delete([]string{"b"}); err != nil {
		t.Fatal(err)
	}
	if items, err := s.Index(); err != nil || len(items) != 0 {
		t.Fatalf("expected empty index, got %+v, err = %v", items, err)
	}
	if tasks, err := s.List(); err != nil || len(tasks) != 0 {
		t.Fatalf("expected empty legacy list, got %+v, err = %v", tasks, err)
	}
}

func TestTaskIndexMigrationRollsBackAndSkipsUnchangedReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Upsert(shared.DownloadTaskRecord{ID: "a", State: shared.DownloadTaskPending}); err != nil {
		t.Fatal(err)
	}
	if err := s.db.Update(func(tx *bolt.Tx) error {
		return tx.Bucket(bucketName).Put([]byte("b"), []byte("{"))
	}); err != nil {
		t.Fatal(err)
	}
	if err := ensureTaskIndex(s.db); err == nil {
		t.Fatal("expected invalid legacy task to abort migration")
	}
	if err := s.db.Update(func(tx *bolt.Tx) error {
		original, index := tx.Bucket(bucketName), tx.Bucket(taskIndexBucket)
		if string(original.Get([]byte("b"))) != "{" || index == nil || index.Get([]byte("a")) == nil {
			t.Error("failed migration changed legacy records or removed the prior index")
		}
		return original.Delete([]byte("b"))
	}); err != nil {
		t.Fatal(err)
	}
	if err := ensureTaskIndex(s.db); err != nil {
		t.Fatal(err)
	}
	txID := func() int {
		t.Helper()
		var id int
		if err := s.db.View(func(tx *bolt.Tx) error {
			id = tx.ID()
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		return id
	}
	previous := txID()
	if err := ensureTaskIndex(s.db); err != nil {
		t.Fatal(err)
	}
	if txID() != previous {
		t.Fatal("current index should not be rebuilt on open")
	}
}
