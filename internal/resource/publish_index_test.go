package resource

import (
	"reflect"
	"testing"

	shared "res-downloader/internal/model"
)

func TestPublicationUpdatesOnlyChangedTrees(t *testing.T) {
	r := &Resource{resType: map[string]bool{"all": true}}
	var batches [][]shared.ResourceView
	r.emit = func(name string, args ...interface{}) {
		if name != "resourcesBatch" {
			t.Fatalf("unexpected event %q", name)
		}
		payload := args[0].(map[string]interface{})
		views := payload["items"].([]shared.ResourceView)
		full := r.ListPage(0, 100)
		if payload["total"] != full.Total || payload["recordCount"] != full.RecordCount {
			t.Fatalf("counts = %v/%v, want %d/%d", payload["total"], payload["recordCount"], full.Total, full.RecordCount)
		}
		var want []shared.ResourceView
		for _, root := range full.Items {
			for _, view := range views {
				if root.ID == view.ID {
					want = append(want, root)
				}
			}
		}
		if !reflect.DeepEqual(views, want) {
			t.Fatalf("published views differ from the corresponding catalog roots: %+v vs %+v", views, want)
		}
		batches = append(batches, views)
	}

	// A child may be the first resource the plugin sees, even across batches.
	source := shared.ResourceSource{PluginID: "example"}
	parent := shared.ResourceCandidate{ID: "p", DedupeKey: "p", GroupKey: "group", Source: source, Kind: shared.ResourceKindCollection}
	first := shared.ResourceCandidate{ID: "a", DedupeKey: "a", ParentGroupKey: "group", Source: source, Metadata: map[string]any{"collectionIndex": 1}}
	second := shared.ResourceCandidate{ID: "b", DedupeKey: "b", ParentID: "p", GroupKey: "subgroup", Source: source, Metadata: map[string]any{"collectionIndex": 2}}
	nested := shared.ResourceCandidate{ID: "c", DedupeKey: "c", ParentGroupKey: "subgroup", GroupKey: "nested", Source: source}
	foreign := shared.ResourceCandidate{ID: "foreign", DedupeKey: "foreign", ParentID: "p", Source: shared.ResourceSource{PluginID: "other"}}
	r.PublishCandidates([]shared.ResourceCandidate{first, foreign})
	r.PublishCandidates([]shared.ResourceCandidate{nested, second, parent})
	if len(batches) != 2 || len(batches[1]) != 1 || batches[1][0].ID != "p" || len(batches[1][0].Children) != 2 {
		t.Fatalf("missing collection update: %+v", batches)
	}
	nested.Title = "new title"
	r.PublishCandidate(nested)
	if len(batches) != 3 || len(batches[2]) != 1 || batches[2][0].Children[1].Children[0].Title != nested.Title {
		t.Fatalf("nested update not reflected in published collection: %+v", batches)
	}
	r.PublishCandidates([]shared.ResourceCandidate{nested, first})
	if len(batches) != 3 {
		t.Fatal("duplicate passive reports emitted another event")
	}

	if err := r.DeleteMany([]string{"p"}); err != nil {
		t.Fatal(err)
	}
	r.PublishCandidate(parent)
	if len(batches) != 4 || len(batches[3]) != 1 || len(batches[3][0].Children) != 0 || r.RecordCount() != 2 {
		t.Fatal("deleted descendants reappeared or crossed a plugin boundary")
	}
	if err := r.Clear(); err != nil {
		t.Fatal(err)
	}
	r.PublishCandidate(first)
	if len(batches) != 5 || r.childCount != 0 || batches[4][0].ID != first.ID {
		t.Fatal("stale parent reference after clear")
	}
}

func TestChildIndexFollowsParentReplacement(t *testing.T) {
	r := &Resource{}
	parent := shared.ResourceCandidate{ID: "parent", GroupKey: "old"}
	child := shared.ResourceCandidate{ID: "child", ParentGroupKey: "old"}
	r.saveCandidateLocked(child)
	r.saveCandidateLocked(parent)
	if r.childCount != 1 || len(r.ChildrenOf(parent)) != 1 {
		t.Fatal("existing child not attached")
	}
	parent.GroupKey = "new"
	r.saveCandidateLocked(parent)
	if r.childCount != 0 || len(r.ChildrenOf(parent)) != 0 {
		t.Fatal("child survived parent group replacement")
	}
	child.ParentID = parent.ID
	r.saveCandidateLocked(child)
	r.saveCandidateLocked(parent)
	if r.childCount != 1 || len(r.ChildrenOf(parent)) != 1 {
		t.Fatal("explicit parent ID did not take precedence")
	}
}

func TestChildIndexAcrossImportsAndMoves(t *testing.T) {
	r := &Resource{resType: map[string]bool{"all": true}}
	parent := operationCandidate("post")
	parent.ID, parent.Kind, parent.Tracks = "old", shared.ResourceKindCollection, nil
	replacement := parent
	replacement.ID = "imported"
	child := operationCandidate("image")
	child.ID, child.ParentGroupKey = "image", parent.GroupKey
	_, err := r.Import([]shared.ResourceView{
		{ResourceCandidate: child}, {ResourceCandidate: parent}, {ResourceCandidate: replacement},
	})
	if err != nil {
		t.Fatal(err)
	}
	check := func(wantParent string) {
		t.Helper()
		item, _ := r.Candidate(child.ID)
		roots := r.publicationViewsLocked([]shared.ResourceCandidate{item})
		if len(roots) != 1 || roots[0].ID != wantParent || len(roots[0].Children) != 1 {
			t.Fatalf("expected child under %s, got %+v", wantParent, roots)
		}
		if r.childCount != 1 || r.RecordCount()-r.childCount != len(r.List()) {
			t.Fatalf("incorrect child count: %d", r.childCount)
		}
	}
	check(replacement.ID)
	replacement.GroupKey = "different"
	if err := r.SaveCandidate(replacement); err != nil {
		t.Fatal(err)
	}
	check(parent.ID)
	child.ParentGroupKey = replacement.GroupKey
	if err := r.SaveCandidate(child); err != nil {
		t.Fatal(err)
	}
	check(replacement.ID)
	if len(r.ChildrenOf(parent)) != 0 {
		t.Fatal("old parent retained moved child")
	}
	if err := r.DeleteMany([]string{replacement.ID}); err != nil {
		t.Fatal(err)
	}
	if r.RecordCount() != 1 || r.childCount != 0 || len(r.children) != 0 {
		t.Fatal("cascade left stale child references")
	}
}
