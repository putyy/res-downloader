package download

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	shared "res-downloader/internal/model"

	bolt "go.etcd.io/bbolt"
)

var (
	bucketName         = []byte("tasks")
	taskIndexBucket    = []byte("task-index-v1")
	errTaskKeyMismatch = errors.New("download task ID does not match its key")
)

// TaskIndex contains only the fields needed for startup, filtering and selection.
// Plans, resource snapshots and collection items stay in the original bucket.
type TaskIndex struct {
	ID         string `json:"id"`
	ResourceID string `json:"resourceId"`
	State      string `json:"state"`
	CreatedAt  int64  `json:"createdAt"`
	UpdatedAt  int64  `json:"updatedAt"`
	Resumable  bool   `json:"resumable,omitempty"`
	Recording  bool   `json:"recording,omitempty"`
}

func taskIndex(task shared.DownloadTaskRecord) TaskIndex {
	return TaskIndex{
		ID: task.ID, ResourceID: task.ResourceID, State: task.State,
		CreatedAt: task.CreatedAt, UpdatedAt: task.UpdatedAt,
		Resumable: task.Resumable, Recording: task.Recording,
	}
}

type taskWorkspace struct {
	ID            string `json:"id"`
	SaveDirectory string `json:"saveDirectory"`
	TempPath      string `json:"tempPath,omitempty"`
}

type Store struct {
	db        *bolt.DB
	closeOnce sync.Once
	closeErr  error
}

func Open(fileName string) (*Store, error) {
	db, err := bolt.Open(fileName, 0600, &bolt.Options{Timeout: time.Second})
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(fileName, 0600); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := ensureTaskIndex(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

// Each write stamps the index with its transaction ID. A downgrade can change
// tasks without updating the index, even when the number of tasks is unchanged.
// Rebuild atomically in that case, or on the first open of a legacy database.
func ensureTaskIndex(db *bolt.DB) error {
	var current bool
	if err := db.View(func(tx *bolt.Tx) error {
		index := tx.Bucket(taskIndexBucket)
		current = index != nil && tx.Bucket(bucketName) != nil && index.Sequence() == uint64(tx.ID())
		return nil
	}); err != nil || current {
		return err
	}
	return db.Update(func(tx *bolt.Tx) error {
		tasks, err := tx.CreateBucketIfNotExists(bucketName)
		if err != nil {
			return err
		}
		if tx.Bucket(taskIndexBucket) != nil {
			if err := tx.DeleteBucket(taskIndexBucket); err != nil {
				return err
			}
		}
		index, err := tx.CreateBucket(taskIndexBucket)
		if err != nil {
			return err
		}
		// Only the separate index bucket is modified during iteration. The
		// original tasks stay untouched even when rebuilding is interrupted.
		if err := tasks.ForEach(func(key, raw []byte) error {
			var item TaskIndex
			if err := json.Unmarshal(raw, &item); err != nil {
				return fmt.Errorf("read task summary: %w", err)
			}
			if item.ID != string(key) {
				return errTaskKeyMismatch
			}
			data, err := json.Marshal(item)
			if err != nil {
				return err
			}
			return index.Put(key, data)
		}); err != nil {
			return err
		}
		return index.SetSequence(uint64(tx.ID()))
	})
}

func (s *Store) Upsert(task shared.DownloadTaskRecord) error {
	return s.UpsertMany([]shared.DownloadTaskRecord{task})
}

func (s *Store) UpsertMany(tasks []shared.DownloadTaskRecord) error {
	if s == nil || s.db == nil {
		return errors.New("download task database is not open")
	}
	if len(tasks) == 0 {
		return nil
	}
	return s.db.Update(func(tx *bolt.Tx) error {
		bucket, index := tx.Bucket(bucketName), tx.Bucket(taskIndexBucket)
		for _, task := range tasks {
			persisted, err := persistentTask(task)
			if err != nil {
				return err
			}
			raw, err := json.Marshal(persisted)
			if err != nil {
				return err
			}
			key := []byte(task.ID)
			if err := bucket.Put(key, raw); err != nil {
				return err
			}
			summary, err := json.Marshal(taskIndex(task))
			if err != nil {
				return err
			}
			if err := index.Put(key, summary); err != nil {
				return err
			}
		}
		return index.SetSequence(uint64(tx.ID()))
	})
}

func (s *Store) Delete(ids []string) error {
	_, err := s.deleteTasks(ids, false)
	return err
}

func (s *Store) DeleteWithWorkspaces(ids []string) ([]taskWorkspace, error) {
	return s.deleteTasks(ids, true)
}

func (s *Store) deleteTasks(ids []string, includeWorkspaces bool) ([]taskWorkspace, error) {
	if s == nil || s.db == nil || len(ids) == 0 {
		return nil, nil
	}
	var workspaces []taskWorkspace
	err := s.db.Update(func(tx *bolt.Tx) error {
		bucket, index := tx.Bucket(bucketName), tx.Bucket(taskIndexBucket)
		for _, id := range ids {
			key := []byte(id)
			if includeWorkspaces {
				if raw := bucket.Get(key); raw != nil {
					var item taskWorkspace
					if err := json.Unmarshal(raw, &item); err != nil {
						return err
					}
					if item.ID != id {
						return errTaskKeyMismatch
					}
					workspaces = append(workspaces, item)
				}
			}
			if err := bucket.Delete(key); err != nil {
				return err
			}
			if err := index.Delete(key); err != nil {
				return err
			}
		}
		return index.SetSequence(uint64(tx.ID()))
	})
	if err != nil {
		return nil, err
	}
	return workspaces, nil
}

func (s *Store) Index() ([]TaskIndex, error) {
	if s == nil || s.db == nil {
		return nil, nil
	}
	var items []TaskIndex
	err := s.db.View(func(tx *bolt.Tx) error {
		index := tx.Bucket(taskIndexBucket)
		if index == nil || index.Sequence() != uint64(tx.ID()) {
			return errors.New("download task index is missing or stale")
		}
		return index.ForEach(func(key, raw []byte) error {
			var item TaskIndex
			if err := json.Unmarshal(raw, &item); err != nil {
				return err
			}
			if item.ID != string(key) {
				return errors.New("download task index ID does not match its key")
			}
			items = append(items, item)
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	return items, nil
}

// Lookup preserves the caller's order, skipping IDs removed since selection.
func (s *Store) Lookup(ids []string) ([]shared.DownloadTaskRecord, error) {
	if s == nil || s.db == nil || len(ids) == 0 {
		return nil, nil
	}
	tasks := make([]shared.DownloadTaskRecord, 0, len(ids))
	err := s.db.View(func(tx *bolt.Tx) error {
		bucket := tx.Bucket(bucketName)
		for _, id := range ids {
			raw := bucket.Get([]byte(id))
			if raw == nil {
				continue
			}
			var task shared.DownloadTaskRecord
			if err := json.Unmarshal(raw, &task); err != nil {
				return err
			}
			if task.ID != id {
				return errTaskKeyMismatch
			}
			tasks = append(tasks, task)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

func persistentTask(task shared.DownloadTaskRecord) (shared.DownloadTaskRecord, error) {
	persisted, err := shared.CloneJSON(task)
	if err != nil {
		return shared.DownloadTaskRecord{}, err
	}
	persisted.Resource, err = shared.PersistentResourceCandidate(task.Resource)
	if err != nil {
		return shared.DownloadTaskRecord{}, err
	}
	scrubPlanHeaders(&persisted.Plan, task.Resource.Tracks)
	for index := range task.Items {
		persisted.Items[index].Resource, err = shared.PersistentResourceCandidate(task.Items[index].Resource)
		if err != nil {
			return shared.DownloadTaskRecord{}, err
		}
		scrubPlanHeaders(&persisted.Items[index].Plan, task.Items[index].Resource.Tracks)
	}
	return persisted, nil
}

func scrubPlanHeaders(plan *shared.DownloadPlan, tracks []shared.ResourceTrack) {
	for _, track := range tracks {
		if len(track.NonPersistentHeaders) == 0 {
			continue
		}
		for inputIndex := range plan.Inputs {
			if plan.Inputs[inputIndex].ID != track.ID {
				continue
			}
			for header := range plan.Inputs[inputIndex].Headers {
				for _, excluded := range track.NonPersistentHeaders {
					if strings.EqualFold(header, excluded) {
						delete(plan.Inputs[inputIndex].Headers, header)
					}
				}
			}
		}
	}
}

func (s *Store) List() ([]shared.DownloadTaskRecord, error) {
	if s == nil || s.db == nil {
		return nil, nil
	}
	tasks := make([]shared.DownloadTaskRecord, 0)
	err := s.db.View(func(tx *bolt.Tx) error {
		return tx.Bucket(bucketName).ForEach(func(_, value []byte) error {
			var task shared.DownloadTaskRecord
			if err := json.Unmarshal(value, &task); err != nil {
				return err
			}
			tasks = append(tasks, task)
			return nil
		})
	})
	sortTaskRecords(tasks)
	return tasks, err
}

func sortTaskRecords(tasks []shared.DownloadTaskRecord) {
	sort.Slice(tasks, func(i, j int) bool {
		if tasks[i].CreatedAt == tasks[j].CreatedAt {
			return tasks[i].ID < tasks[j].ID
		}
		return tasks[i].CreatedAt > tasks[j].CreatedAt
	})
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	s.closeOnce.Do(func() { s.closeErr = s.db.Close() })
	return s.closeErr
}
