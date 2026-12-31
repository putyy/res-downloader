package resource

import shared "res-downloader/internal/model"

// A child refers to one parent, either by ID or by plugin-local group.
// Unresolved references stay indexed so a later parent adopts them.
type parentRef struct {
	plugin string
	id     string
	group  string
}

func idRef(c shared.ResourceCandidate) parentRef {
	return parentRef{plugin: c.Source.PluginID, id: c.ID}
}

func groupRef(c shared.ResourceCandidate) parentRef {
	return parentRef{plugin: c.Source.PluginID, group: c.GroupKey}
}

func parentOf(c shared.ResourceCandidate) (parentRef, bool) {
	if c.ParentID != "" {
		return parentRef{plugin: c.Source.PluginID, id: c.ParentID}, true
	}
	return parentRef{plugin: c.Source.PluginID, group: c.ParentGroupKey}, c.ParentGroupKey != ""
}

func (r *Resource) resolveParentLocked(ref parentRef) string {
	if ref.id == "" {
		return r.groupIndex[resourceGroupIndexKey(ref.plugin, ref.group)]
	}
	if parent, exists := r.catalog[ref.id]; exists && parent.Source.PluginID == ref.plugin {
		return ref.id
	}
	return ""
}

// Build only affected subtrees. An ancestor shared by several changes only
// needs to be visited once, including when a batch contains malformed cycles.
func (r *Resource) publicationViewsLocked(plan []shared.ResourceCandidate) []shared.ResourceView {
	if len(plan) == 1 && r.childCount == 0 {
		return []shared.ResourceView{resourceViewFromCandidate(plan[0])}
	}
	seen := make(map[string]bool, len(plan))
	snapshot := make([]shared.ResourceCandidate, 0, len(plan))
	for _, changed := range plan {
		for id := changed.ID; !seen[id]; {
			seen[id] = true
			candidate := r.catalog[id]
			ref, ok := parentOf(candidate)
			if ok {
				id = r.resolveParentLocked(ref)
			}
			if !ok || id == "" {
				snapshot = append(snapshot, candidate)
				break
			}
		}
	}
	for i := 0; i < len(snapshot); i++ {
		parent := snapshot[i]
		for _, ref := range [...]parentRef{idRef(parent), groupRef(parent)} {
			if len(r.children[ref]) == 0 || r.resolveParentLocked(ref) != parent.ID {
				continue
			}
			for id := range r.children[ref] {
				snapshot = append(snapshot, r.catalog[id])
			}
		}
	}
	return resourceViewTree(snapshot)
}
