package download

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	shared "res-downloader/internal/model"
)

func restoredScheduler(t *testing.T, records ...shared.DownloadTaskRecord) *Scheduler {
	t.Helper()
	dir := t.TempDir()
	s := newSchedulerForTest(&schedulerResourceFake{}, schedulerPlanFake{}, dir)
	store, err := Open(filepath.Join(dir, "tasks.db"))
	if err != nil {
		t.Fatal(err)
	}
	s.store = store
	t.Cleanup(s.Close)
	if err := store.UpsertMany(records); err != nil {
		t.Fatal(err)
	}
	s.restore()
	return s
}

func TestTaskHistoryIndexedWithoutLoadingSnapshots(t *testing.T) {
	s := restoredScheduler(t,
		shared.DownloadTaskRecord{ID: "a", ResourceID: "video", CreatedAt: 3, State: shared.DownloadTaskCompleted, OutputPath: "movie.mp4"},
		shared.DownloadTaskRecord{ID: "b", ResourceID: "video", CreatedAt: 3, State: shared.DownloadTaskFailed, Error: "failed"},
		shared.DownloadTaskRecord{ID: "c", ResourceID: "video", CreatedAt: 1, State: shared.DownloadTaskPaused, Resumable: true},
		shared.DownloadTaskRecord{ID: "d", ResourceID: "other", CreatedAt: 2, State: shared.DownloadTaskInterrupted, Resumable: true},
	)
	if s.TaskCount() != 4 || len(s.tasks) != 1 || s.tasks["c"].State != shared.DownloadTaskPaused {
		t.Fatalf("expected only paused task in memory, got %v", s.tasks)
	}
	index := s.Index()
	if len(index) != 4 || index[0].ID != "a" || index[1].ID != "b" || index[2].ID != "d" || index[3].ID != "c" {
		t.Fatalf("index ordering: %+v", index)
	}
	if tasks := s.List(); len(tasks) != 4 || tasks[0].OutputPath != "movie.mp4" || tasks[3].ID != "c" {
		t.Fatalf("legacy list omitted stored details: %+v", tasks)
	}
	mixed, err := s.Lookup([]string{"d", "missing", "c", "a", "b"})
	if err != nil || len(mixed) != 4 || mixed[0].ID != "d" || mixed[1].ID != "c" || mixed[2].ID != "a" || mixed[3].Error != "failed" {
		t.Fatalf("lookup = %+v, err = %v", mixed, err)
	}
	if len(s.tasks) != 1 {
		t.Fatal("history reads unexpectedly promoted snapshots")
	}
	results, err := s.ForResources([]string{"video", "other", "video", "missing"})
	if err != nil || len(results) != 2 || results[0].ID != "c" || results[1].ID != "d" {
		t.Fatalf("active owner must win over newer history: %+v, %v", results, err)
	}
	all, err := s.AllForResources([]string{"video", "video"})
	if err != nil || len(all) != 3 || all[0].ID != "a" || all[1].ID != "b" || all[2].ID != "c" {
		t.Fatalf("operation history lookup = %+v, err = %v", all, err)
	}
	if _, err := s.Retry("b"); err == nil {
		t.Fatal("retry must not displace a paused owner")
	}
	if err := s.CancelTask("c"); err != nil {
		t.Fatal(err)
	}
	results, err = s.ForResources([]string{"video"})
	if err != nil || len(results) != 1 || results[0].ID != "a" {
		t.Fatalf("expected newest task, ID ascending on ties: %+v, %v", results, err)
	}
	if err := s.Delete("a"); err != nil {
		t.Fatal(err)
	}
	results, err = s.ForResources([]string{"video"})
	if err != nil || len(results) != 1 || results[0].ID != "b" {
		t.Fatalf("deleted task left a stale resource index: %+v, %v", results, err)
	}
	if task, err := s.Retry("b"); err != nil || task.State != shared.DownloadTaskPending {
		t.Fatalf("retry = %+v, err = %v", task, err)
	}
	if task, err := s.Resume("d"); err != nil || task.State != shared.DownloadTaskPending || task.Resumes != 1 {
		t.Fatalf("resume = %+v, err = %v", task, err)
	}
	if s.TaskCount() != 3 || len(s.history) != 0 || s.byResource["other"] != "d" || s.byResource["video"] != "b" {
		t.Fatal("retry or resume failed to transfer ownership from history")
	}
}

func TestClearFinishedCleansStoredWorkspacesAndRetainsOwners(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, taskWorkspaceDirectory, "old")
	if err := os.MkdirAll(path, 0755); err != nil {
		t.Fatal(err)
	}
	s := restoredScheduler(t,
		shared.DownloadTaskRecord{ID: "old", ResourceID: "r", State: shared.DownloadTaskFailed, SaveDirectory: dir, TempPath: path},
		shared.DownloadTaskRecord{ID: "new", ResourceID: "r", State: shared.DownloadTaskPausing},
		shared.DownloadTaskRecord{ID: "running", ResourceID: "other", State: shared.DownloadTaskDownloading},
		shared.DownloadTaskRecord{ID: "private", ResourceID: "private", State: shared.DownloadTaskPending, Resource: shared.ResourceCandidate{
			Tracks: []shared.ResourceTrack{{NonPersistentHeaders: []string{"Cookie"}}},
		}},
	)
	index, err := s.store.Index()
	if err != nil || len(index) != 4 {
		t.Fatalf("restored index = %+v, err = %v", index, err)
	}
	for _, item := range index {
		if item.State != s.history[item.ID].State && item.State != s.tasks[item.ID].State {
			t.Fatalf("restoration did not persist state for %s", item.ID)
		}
	}
	if len(s.restoredPending) != 0 || s.tasks["private"].State != shared.DownloadTaskInterrupted ||
		s.tasks["new"].State != shared.DownloadTaskPaused || s.tasks["running"].State != shared.DownloadTaskInterrupted {
		t.Fatal("incorrect task recovery")
	}
	if n, err := s.ClearFinished(); err != nil || n != 3 {
		t.Fatalf("clear = %d, err = %v", n, err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("old workspace retained: %v", err)
	}
	if s.TaskCount() != 1 || len(s.history) != 0 {
		t.Fatal("clear retained history")
	}
	tasks, err := s.AllForResources([]string{"r", "other", "private"})
	if err != nil || len(tasks) != 1 || tasks[0].ID != "new" {
		t.Fatalf("clear invalidated retained owner: %+v, %v", tasks, err)
	}
	if tasks, err = s.store.List(); err != nil || len(tasks) != 1 || tasks[0].ID != "new" {
		t.Fatalf("records on disk = %+v, err = %v", tasks, err)
	}
}

func TestRestoredQueueDoesNotBlockStartupOrShutdown(t *testing.T) {
	s := restoredScheduler(t,
		shared.DownloadTaskRecord{ID: "one", ResourceID: "r", State: shared.DownloadTaskPending},
		shared.DownloadTaskRecord{ID: "two", ResourceID: "s", State: shared.DownloadTaskPending},
		shared.DownloadTaskRecord{ID: "three", ResourceID: "t", State: shared.DownloadTaskPending},
	)
	if len(s.restoredPending) != 3 {
		t.Fatalf("pending tasks not restored: %v", s.restoredPending)
	}
	// Simulate workers busy throughout startup, with only one free queue slot.
	s.queue = make(chan string, 1)
	started := make(chan struct{})
	go func() { s.Start(); close(started) }()
	awaitSchedulerSignal(t, started)
	select {
	case <-s.queue:
	case <-time.After(3 * time.Second):
		t.Fatal("restored task not queued")
	}
	closed := make(chan struct{})
	go func() { s.Close(); close(closed) }()
	awaitSchedulerSignal(t, closed)
}
