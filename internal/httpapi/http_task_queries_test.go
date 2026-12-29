package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"res-downloader/internal/config"
	"res-downloader/internal/download"
	"res-downloader/internal/logging"
	shared "res-downloader/internal/model"
)

func TestDesktopDownloadQueries(t *testing.T) {
	dir := t.TempDir()
	store, err := download.Open(filepath.Join(dir, "tasks.db"))
	if err != nil {
		t.Fatal(err)
	}
	const resourceID = "collection"
	task := shared.DownloadTaskRecord{
		ID: "history", ResourceID: resourceID, State: shared.DownloadTaskCompleted, CreatedAt: 99,
		Resource: shared.ResourceCandidate{ID: resourceID, Title: "Album"},
		Items:    []shared.DownloadTaskItem{{Resource: shared.ResourceCandidate{ID: "child"}}},
	}
	if err := store.Upsert(task); err != nil {
		t.Fatal(err)
	}
	task.ID, task.State, task.CreatedAt = "paused", shared.DownloadTaskPaused, 1
	if err := store.Upsert(task); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	s := download.NewScheduler(dir, &config.Config{}, nil, nil, logging.New(false, ""))
	defer s.Close()
	h := &Server{sessionToken: "desktop", downloads: s}
	for _, tc := range []struct {
		path, body, wantID string
		count              int
	}{
		{"index", "", "history", 2},
		{"details", `{"ids":["history","missing"]}`, "history", 1},
		{"resources", `{"ids":["collection"]}`, "paused", 1},
		{"details", `{"ids":[]}`, "", 0},
		{"details", `{"ids":["history"]}{}`, "", 0},
		{"details", `{"ids":[` + strings.Repeat(`"history",`, 100) + `"paused"]}`, "", 0},
		{"resources", `{"ids":[` + strings.Repeat(`"collection",`, 1000) + `"other"]}`, "", 0},
	} {
		r := httptest.NewRequest(http.MethodPost, "/api/download/tasks/"+tc.path, strings.NewReader(tc.body))
		r.Header.Set("Authorization", "Bearer desktop")
		r.Header.Set("Origin", "http://wails.localhost")
		w := httptest.NewRecorder()
		h.HandleAPI(w, r)
		var result struct {
			Code int
			Data []taskListItem
		}
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatalf("%s: %v", tc.path, err)
		}
		if tc.count == 0 {
			if result.Code != 0 {
				t.Fatalf("%s accepted invalid IDs", tc.path)
			}
			continue
		}
		if result.Code != 1 || len(result.Data) != tc.count || result.Data[0].ID != tc.wantID {
			t.Fatalf("%s: unexpected response %s", tc.path, w.Body.String())
		}
		body := w.Body.String()
		if strings.Contains(body, `"plan"`) || strings.Contains(body, `"items"`) || strings.Contains(body, `"child"`) {
			t.Fatalf("%s contained full task data", tc.path)
		}
		if tc.path == "index" {
			if strings.Contains(body, `"resource"`) {
				t.Fatal("index should omit resource snapshots")
			}
		} else if result.Data[0].ItemCount != 1 || result.Data[0].Resource.Title != "Album" {
			t.Fatal("missing collection display fields")
		}
	}
}

func TestDesktopDownloadQueryAccess(t *testing.T) {
	h := &Server{sessionToken: "desktop"}
	for _, path := range []string{"index", "details", "resources"} {
		for _, tc := range []struct {
			method, origin, token string
			want                  int
		}{
			{http.MethodPost, "", "", http.StatusUnauthorized},
			{http.MethodGet, "", "desktop", http.StatusMethodNotAllowed},
			{http.MethodPost, "https://example.com", "desktop", http.StatusForbidden},
			{http.MethodOptions, "http://wails.localhost", "", http.StatusNoContent},
		} {
			r := httptest.NewRequest(tc.method, "/api/download/tasks/"+path, nil)
			r.Header.Set("Authorization", "Bearer "+tc.token)
			r.Header.Set("Origin", tc.origin)
			w := httptest.NewRecorder()
			h.HandleAPI(w, r)
			if w.Code != tc.want {
				t.Fatalf("%s: got %d, want %d", path, w.Code, tc.want)
			}
		}
	}
}
