package httpapi

import (
	"net/http"
	"net/http/httptest"
	"res-downloader/internal/config"
	"res-downloader/internal/logging"
	shared "res-downloader/internal/model"
	"res-downloader/internal/plugin"
	"res-downloader/internal/resource"
	"strings"
	"testing"
	"time"
)

func TestPairedPreviewHTTPContract(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if r.Header.Get("X-Track") != name || r.Header.Get("Range") != "bytes=1-3" {
			http.Error(w, "incorrect track headers", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		http.ServeContent(w, r, "", time.Time{}, strings.NewReader(name))
	}))
	defer upstream.Close()
	logger := logging.New(false, "")
	resources := resource.New(t.TempDir(), &config.Config{}, nil, logger, nil)
	t.Cleanup(resources.Close)
	manager := plugin.NewManager(t.TempDir(), func() plugin.NetworkSettings { return plugin.NetworkSettings{} }, nil, resources, logger)
	server := New(Host{}, "test-session", &config.Config{}, nil, resources, manager, nil, nil, logger)
	c := shared.ResourceCandidate{
		ID: "paired", Kind: "media.video", Source: shared.ResourceSource{PluginID: "builtin.generic-detector"},
		Capabilities: []string{"preview", "download"},
		Preview:      &shared.PreviewSpec{Renderer: "video", TrackID: "main", AudioTrackID: "stereo", MIME: "video/mp4"},
		Metadata:     map[string]interface{}{"stream.protocol": "hls"},
		Tracks: []shared.ResourceTrack{
			{ID: "main", Role: "video", URL: upstream.URL + "/video", Headers: map[string]string{"X-Track": "video"}},
			{ID: "stereo", Role: "audio", URL: upstream.URL + "/audio", MIME: "audio/mp4", Headers: map[string]string{"X-Track": "audio"}},
			{ID: "other", Role: "audio", URL: upstream.URL + "/other"},
			{ID: "stream", Role: "video", Executor: "hls", URL: upstream.URL + "/playlist.m3u8"},
		},
	}
	if err := resources.SaveCandidate(c); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		method, query, mime, body string
		status                    int
	}{
		{"GET", "", "video/mp4", "ide", 206},
		{"GET", "&trackId=stereo", "audio/mp4", "udi", 206},
		{"HEAD", "&trackId=stereo", "audio/mp4", "", 206},
		{"GET", "&trackId=main", "video/mp4", "ide", 206},
		{"GET", "&trackId=other", "", "", 422},
		{"HEAD", "&trackId=stream", "", "", 422},
		{"GET", "&trackId=unknown", "", "", 422},
		{"GET", "&trackId=", "", "", 400},
		{"GET", "&trackId=main&trackId=other", "", "", 400},
	} {
		req := httptest.NewRequest(tc.method, "/api/preview?id=paired"+tc.query, nil)
		req.Header.Set("Range", "bytes=1-3")
		req.Header.Set("Authorization", "Bearer "+server.SessionToken())
		rec := httptest.NewRecorder()
		server.HandleAPI(rec, req)
		if rec.Code != tc.status || tc.status == 206 && (rec.Body.String() != tc.body ||
			rec.Header().Get("Content-Type") != tc.mime || rec.Header().Get("Content-Range") != "bytes 1-3/5") {
			t.Fatalf("%s %s: %d %v %q", tc.method, tc.query, rec.Code, rec.Header(), rec.Body.String())
		}
	}
	c.Preview = &shared.PreviewSpec{Renderer: "video", TrackID: "main"}
	if previewTrackAllowed(c, "stereo") {
		t.Fatal("old preview declared no companion track")
	}
	c.Capabilities = []string{"download"}
	if previewTrackAllowed(c, "main") {
		t.Fatal("missing preview capability was ignored")
	}
}
