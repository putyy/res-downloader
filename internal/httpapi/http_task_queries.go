package httpapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	shared "res-downloader/internal/model"
)

// The desktop lists need progress and display fields, never a download plan,
// request headers, or a complete copy of every child in a collection.
type taskListItem struct {
	ID         string           `json:"id"`
	ResourceID string           `json:"resourceId"`
	Resource   taskListResource `json:"resource"`
	PluginID   string           `json:"pluginId,omitempty"`
	State      string           `json:"state"`
	Resumable  bool             `json:"resumable,omitempty"`
	Recording  bool             `json:"recording,omitempty"`
	Attempts   int              `json:"attempts"`
	Resumes    int              `json:"resumes,omitempty"`
	Downloaded int64            `json:"downloaded,omitempty"`
	Total      int64            `json:"total,omitempty"`
	ItemCount  int              `json:"itemCount,omitempty"`
	CreatedAt  int64            `json:"createdAt"`
	UpdatedAt  int64            `json:"updatedAt"`
	StartedAt  int64            `json:"startedAt,omitempty"`
	OutputPath string           `json:"outputPath,omitempty"`
	Error      string           `json:"error,omitempty"`
}

type taskListResource struct {
	ID       string `json:"id"`
	Title    string `json:"title,omitempty"`
	CoverURL string `json:"coverUrl,omitempty"`
}

func downloadListItem(t shared.DownloadTaskRecord) taskListItem {
	return taskListItem{
		ID: t.ID, ResourceID: t.ResourceID, PluginID: t.PluginID,
		Resource: taskListResource{ID: t.Resource.ID, Title: t.Resource.Title, CoverURL: t.Resource.CoverURL},
		State:    t.State, Resumable: t.Resumable, Recording: t.Recording,
		Attempts: t.Attempts, Resumes: t.Resumes, Downloaded: t.Downloaded, Total: t.Total,
		ItemCount: len(t.Items), CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt,
		StartedAt: t.StartedAt, OutputPath: t.OutputPath, Error: t.Error,
	}
}

func (h *Server) queryDownloadTasks(w http.ResponseWriter, r *http.Request) {
	if h.downloads == nil {
		h.error(w, "download scheduler is unavailable")
		return
	}
	if r.URL.Path == "/api/download/tasks/index" {
		h.success(w, h.downloads.Index())
		return
	}

	limit, lookup := 100, h.downloads.Lookup
	if r.URL.Path == "/api/download/tasks/resources" {
		limit, lookup = 1000, h.downloads.ForResources
	}
	var query struct {
		IDs []string `json:"ids"`
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil || json.Unmarshal(body, &query) != nil || len(query.IDs) == 0 || len(query.IDs) > limit {
		h.error(w, fmt.Sprintf("expected 1 to %d ids", limit))
		return
	}
	for _, id := range query.IDs {
		if id == "" {
			h.error(w, "empty id")
			return
		}
	}
	tasks, err := lookup(query.IDs)
	if err != nil {
		h.error(w, err.Error())
		return
	}
	items := make([]taskListItem, 0, len(tasks))
	for _, task := range tasks {
		items = append(items, downloadListItem(task))
	}
	h.success(w, items)
}
