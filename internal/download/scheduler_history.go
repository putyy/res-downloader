package download

import (
	"sort"
	"time"

	shared "res-downloader/internal/model"
)

// restore runs before the scheduler is published. Only active tasks need their
// plans, child snapshots and headers to recover correctly after a restart.
func (s *Scheduler) restore() {
	entries, err := s.store.Index()
	var records []shared.DownloadTaskRecord
	if err == nil {
		active := make([]string, 0)
		s.history = make(map[string]TaskIndex, len(entries))
		for _, entry := range entries {
			if taskOwnsResource(entry.State) {
				active = append(active, entry.ID)
				continue
			}
			s.history[entry.ID] = entry
		}
		records, err = s.store.Lookup(active)
	}
	if err != nil {
		// If the derived index is unreadable, retain the original restore path.
		s.logger.Esg(err, "read download task index; restoring from task records")
		s.history = nil
		records, err = s.store.List()
		if err != nil {
			s.logger.Esg(err, "restore download tasks")
			return
		}
	}
	s.resourceTaskIDs = make(map[string][]string, len(records)+len(s.history))
	for id, entry := range s.history {
		s.indexResourceLocked(entry.ResourceID, id)
	}

	now := time.Now().UnixMilli()
	changed := make([]shared.DownloadTaskRecord, 0)
	for _, task := range records {
		previous := task.State
		switch task.State {
		case shared.DownloadTaskPending:
			if taskNeedsRecaptureForHeaders(task) {
				task.State = shared.DownloadTaskInterrupted
				task.Error = "non-persistent request headers require recapture"
			} else {
				s.restoredPending = append(s.restoredPending, task.ID)
			}
		case shared.DownloadTaskPausing:
			task.State = shared.DownloadTaskPaused
			task.Error = ""
		case shared.DownloadTaskResolving, shared.DownloadTaskDownloading, shared.DownloadTaskProcessing:
			task.State = shared.DownloadTaskInterrupted
			task.Error = "application exited before the task completed"
		}
		if previous != task.State {
			task.UpdatedAt = now
			changed = append(changed, task)
		}
		s.tasks[task.ID] = task
		s.indexResourceLocked(task.ResourceID, task.ID)
		if taskOwnsResource(task.State) {
			s.byResource[task.ResourceID] = task.ID
		}
	}
	const batchSize = 500
	for len(changed) > 0 {
		n := min(len(changed), batchSize)
		if err := s.store.UpsertMany(changed[:n]); err != nil {
			s.logger.Esg(err, "persist recovered download task states")
		}
		changed = changed[n:]
	}
}

func (s *Scheduler) indexResourceLocked(resourceID, id string) {
	if s.resourceTaskIDs == nil {
		s.resourceTaskIDs = make(map[string][]string)
	}
	s.resourceTaskIDs[resourceID] = append(s.resourceTaskIDs[resourceID], id)
}

func (s *Scheduler) TaskCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.tasks) + len(s.history)
}

func taskBefore(a, b TaskIndex) bool {
	if a.CreatedAt == b.CreatedAt {
		return a.ID < b.ID
	}
	return a.CreatedAt > b.CreatedAt
}

// Index serves filtering, selection and counts without opening task bodies.
func (s *Scheduler) Index() []TaskIndex {
	s.mu.RLock()
	index := make([]TaskIndex, 0, len(s.tasks)+len(s.history))
	for _, entry := range s.history {
		index = append(index, entry)
	}
	for _, task := range s.tasks {
		index = append(index, taskIndex(task))
	}
	s.mu.RUnlock()
	sort.Slice(index, func(i, j int) bool { return taskBefore(index[i], index[j]) })
	return index
}

// List keeps the original full-record API for legacy clients.
func (s *Scheduler) List() []shared.DownloadTaskRecord {
	s.mu.RLock()
	ids := make([]string, 0, len(s.tasks)+len(s.history))
	for id := range s.tasks {
		ids = append(ids, id)
	}
	for id := range s.history {
		ids = append(ids, id)
	}
	tasks, err := s.lookupLocked(ids)
	s.mu.RUnlock()
	if err != nil {
		s.logger.Esg(err, "list download tasks")
		return nil
	}
	sortTaskRecords(tasks)
	return tasks
}

// Lookup resolves a page in request order, ignoring records since removed.
func (s *Scheduler) Lookup(ids []string) ([]shared.DownloadTaskRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lookupLocked(ids)
}

// Callers hold s.mu through the single read transaction so a concurrent
// retry, deletion or progress event cannot tear the snapshot.
func (s *Scheduler) lookupLocked(ids []string) ([]shared.DownloadTaskRecord, error) {
	var cold []string
	for _, id := range ids {
		if _, exists := s.history[id]; exists {
			cold = append(cold, id)
		}
	}
	var stored []shared.DownloadTaskRecord
	if len(cold) > 0 {
		var err error
		stored, err = s.store.Lookup(cold)
		if err != nil {
			return nil, err
		}
		if len(cold) == len(ids) {
			return stored, nil
		}
	}
	tasks := make([]shared.DownloadTaskRecord, 0, len(ids))
	for _, id := range ids {
		if len(stored) > 0 && stored[0].ID == id {
			tasks = append(tasks, stored[0])
			stored = stored[1:]
		} else if task, exists := s.tasks[id]; exists {
			tasks = append(tasks, task)
		}
	}
	return tasks, nil
}

func (s *Scheduler) taskLocked(id string) (shared.DownloadTaskRecord, bool, error) {
	if task, ok := s.tasks[id]; ok {
		return task, true, nil
	}
	if _, ok := s.history[id]; !ok {
		return shared.DownloadTaskRecord{}, false, nil
	}
	tasks, err := s.store.Lookup([]string{id})
	if err != nil || len(tasks) == 0 {
		return shared.DownloadTaskRecord{}, false, err
	}
	return tasks[0], true, nil
}

// ForResources returns each resource's owner (including paused tasks), or
// the latest history entry when no task owns the resource.
func (s *Scheduler) ForResources(ids []string) ([]shared.DownloadTaskRecord, error) {
	return s.resourceTasks(ids, false)
}

// AllForResources also includes older attempts for operation associations.
func (s *Scheduler) AllForResources(ids []string) ([]shared.DownloadTaskRecord, error) {
	tasks, err := s.resourceTasks(ids, true)
	sortTaskRecords(tasks)
	return tasks, err
}

func (s *Scheduler) resourceTasks(ids []string, all bool) ([]shared.DownloadTaskRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	seen := make(map[string]bool, len(ids))
	matches := make([]string, 0, len(ids))
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		if all {
			matches = append(matches, s.resourceTaskIDs[id]...)
			continue
		}
		if owner := s.byResource[id]; owner != "" {
			matches = append(matches, owner)
			continue
		}
		var latest TaskIndex
		for _, taskID := range s.resourceTaskIDs[id] {
			entry, ok := s.history[taskID]
			if !ok {
				entry = taskIndex(s.tasks[taskID])
			}
			if latest.ID == "" || taskBefore(entry, latest) {
				latest = entry
			}
		}
		if latest.ID != "" {
			matches = append(matches, latest.ID)
		}
	}
	return s.lookupLocked(matches)
}
