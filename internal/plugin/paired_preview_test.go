package plugin

import (
	"context"
	shared "res-downloader/internal/model"
	"slices"
	"strings"
	"testing"
)

func pairedCandidate() shared.ResourceCandidate {
	return shared.ResourceCandidate{
		Kind: "media.video", GroupKey: "paired",
		Source:       shared.ResourceSource{PluginID: "example.paired"},
		Capabilities: []string{"preview", "download"}, RequiredTracks: []string{"video", "audio"},
		Preview: &shared.PreviewSpec{Renderer: "video", TrackID: "v-720", AudioTrackID: "sound"},
		Tracks: []shared.ResourceTrack{
			{ID: "v-720", Role: "video", URL: "https://cdn.example/video.mp4"},
			{ID: "sound", Role: "audio", URL: "https://cdn.example/audio.m4a"},
		},
	}
}

func TestPairedPreviewValidationAndIncrementalMerge(t *testing.T) {
	for _, change := range []func(*shared.ResourceCandidate){
		func(c *shared.ResourceCandidate) { c.Preview.Renderer = "audio" },
		func(c *shared.ResourceCandidate) { c.Preview.TrackID = "" },
		func(c *shared.ResourceCandidate) { c.Preview.AudioTrackID = c.Preview.TrackID },
		func(c *shared.ResourceCandidate) { c.Preview.AudioTrackID = "missing" },
		func(c *shared.ResourceCandidate) {
			c.Preview.AudioTrackID = strings.Repeat("a", 65)
			c.Tracks[1].ID = c.Preview.AudioTrackID
		},
		func(c *shared.ResourceCandidate) {
			c.Preview.TrackID = "invalid/id"
			c.Tracks[0].ID = c.Preview.TrackID
		},
		func(c *shared.ResourceCandidate) { c.Tracks[0].Role = "primary" },
		func(c *shared.ResourceCandidate) { c.Tracks[1].Role = "video" },
		func(c *shared.ResourceCandidate) { c.Tracks[1].Executor = "hls" },
	} {
		c := pairedCandidate()
		change(&c)
		if err := ValidateCandidate(&c); err == nil {
			t.Fatalf("accepted invalid preview: %+v, %+v", c.Preview, c.Tracks)
		}
	}
	for _, index := range []int{0, 1} {
		first, next := pairedCandidate(), pairedCandidate()
		first.Tracks[index].URL, next.Tracks[1-index].URL = "", ""
		for _, c := range []*shared.ResourceCandidate{&first, &next} {
			if err := ValidateCandidate(c); err != nil || c.State != shared.ResourceStatePartial {
				t.Fatalf("partial candidate: %s, %v", c.State, err)
			}
		}
		merged := MergeResourceCandidate(first, next)
		if merged.State != shared.ResourceStateReady || merged.PairedPreviewTrack("sound") == nil {
			t.Fatalf("merge did not preserve the preview pair: %+v", merged)
		}
	}
}

type previewMuxPlugin struct {
	handledTestPlugin
	selected []string
}

func (p *previewMuxPlugin) Resolve(_ context.Context, _ shared.ResourceCandidate, options shared.DownloadOptions) (shared.DownloadPlan, bool, error) {
	p.selected = options.SelectedTrackIDs
	step := shared.DownloadStep{Type: "xor-prefix", Options: map[string]interface{}{"key": "AQ=="}}
	return shared.DownloadPlan{
		Inputs: []shared.DownloadInput{
			{ID: "v-720", Executor: "http-file", URL: "https://cdn.example/video.mp4"},
			{ID: "sound", Executor: "http-file", URL: "https://cdn.example/resolved.m4a", Processors: []shared.DownloadStep{step}},
		},
		Pipeline: []shared.PipelineStep{{ID: "muxed", Executor: "builtin.media.mux", Inputs: []string{"v-720", "sound"}}},
		Output:   shared.DownloadOutput{Input: "muxed", Processors: []shared.DownloadStep{step}},
	}, true, nil
}

func TestPairedPreviewResolvesBothSelectionsWithoutRunningMux(t *testing.T) {
	c := pairedCandidate()
	p := &previewMuxPlugin{}
	p.manifest.ID = c.Source.PluginID
	p.manifest.Permissions.Capabilities = []string{"media.basic"}
	m := &PluginManager{plugins: []managedPlugin{{runtime: p}}}
	ctx := context.Background()
	if _, err := m.CreateDownloadPlan(ctx, c, shared.DownloadOptions{}); err == nil || !strings.Contains(err.Error(), "FFmpeg") {
		t.Fatalf("download did not check FFmpeg: %v", err)
	}
	for _, id := range []string{"sound", "v-720"} {
		input, err := m.ResolvePairedPreviewInput(ctx, c, id)
		if err != nil || input.ID != id || !slices.Equal(p.selected, []string{"v-720", "sound"}) {
			t.Fatalf("preview input = %+v selected = %v err = %v", input, p.selected, err)
		}
		if (id == "sound" && (input.URL != "https://cdn.example/resolved.m4a" || len(input.Processors) != 1)) ||
			(id == "v-720" && len(input.Processors) != 0) {
			t.Fatalf("unexpected direct input: %+v", input)
		}
	}
	p.manifest.Permissions.Capabilities = nil
	if _, err := m.ResolvePairedPreviewInput(ctx, c, "sound"); err == nil || !strings.Contains(err.Error(), "media.basic") {
		t.Fatalf("preview did not check mux permission: %v", err)
	}
}
