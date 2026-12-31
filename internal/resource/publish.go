package resource

import (
	"errors"
	"fmt"
	"reflect"
	shared "res-downloader/internal/model"
	"res-downloader/internal/plugin"
	"time"

	gonanoid "github.com/matoous/go-nanoid/v2"
)

// PublishCandidate is the narrow ingestion boundary used by plugin runtimes.
// Keeping catalog mutation here prevents the plugin manager from depending on
// Resource's storage and indexing internals.
func (r *Resource) PublishCandidate(candidate shared.ResourceCandidate) {
	r.PublishCandidates([]shared.ResourceCandidate{candidate})
}

func (r *Resource) PublishCandidates(candidates []shared.ResourceCandidate) {
	_, err := r.publishCandidates(candidates, false)
	if err != nil && r.logger != nil {
		r.logger.Esg(err, "publish resource batch")
	}
}

// PublishOperationCandidates publishes an explicitly requested result without
// applying passive capture filters. Returned records have their final catalog
// IDs, in first-occurrence order, with duplicate groups merged into one record.
// Success requires durable storage; no catalog or event changes escape a failed
// transaction. Plugin permissions and candidate ownership are checked upstream.
func (r *Resource) PublishOperationCandidates(candidates []shared.ResourceCandidate) ([]shared.ResourceCandidate, error) {
	return r.publishCandidates(candidates, true)
}

func (r *Resource) publishCandidates(candidates []shared.ResourceCandidate, requireDurable bool) ([]shared.ResourceCandidate, error) {
	if len(candidates) == 0 {
		return []shared.ResourceCandidate{}, nil
	}
	if requireDurable {
		// Validation and normalization modify nested tracks and metadata. Keep
		// caller objects and existing catalog snapshots untouched until commit.
		var err error
		candidates, err = shared.CloneJSON(candidates)
		if err != nil {
			return nil, fmt.Errorf("copy operation resources: %w", err)
		}
		for i := range candidates {
			if candidates[i].Source.PluginID == "" {
				return nil, fmt.Errorf("operation resource %d has no plugin owner", i)
			}
			if err := validateCandidate(&candidates[i]); err != nil {
				return nil, fmt.Errorf("operation resource %d: %w", i, err)
			}
		}
	}
	now := time.Now()
	for i := range candidates {
		normalizeResourceModel(&candidates[i], now)
	}
	r.catalogMux.Lock()
	if requireDurable && r.store == nil {
		r.catalogMux.Unlock()
		return nil, errors.New("resource database is not available")
	}
	plan, err := r.planPublicationLocked(candidates, requireDurable)
	if err != nil {
		r.catalogMux.Unlock()
		return nil, err
	}
	if len(plan) == 0 {
		r.catalogMux.Unlock()
		return plan, nil
	}
	if r.store != nil {
		if err := r.store.UpsertMany(plan); err != nil {
			if requireDurable {
				r.catalogMux.Unlock()
				return nil, fmt.Errorf("persist operation resources: %w", err)
			}
			if r.logger != nil {
				r.logger.Esg(err, "persist resource batch")
			}
		}
	}
	types := make([]string, 0, len(plan))
	for _, candidate := range plan {
		r.saveCandidateLocked(candidate)
		types = append(types, candidate.PrimaryType)
	}
	r.registerTypes(types)
	recordCount, total := len(r.catalog), len(r.catalog)-r.childCount
	updates := r.publicationViewsLocked(plan)
	r.catalogMux.Unlock()

	if len(updates) > 0 {
		r.emitEvent("resourcesBatch", map[string]interface{}{"items": updates, "total": total, "recordCount": recordCount})
	}
	return plan, nil
}

type publicationIndex[T any] struct {
	base  map[string]T
	batch map[string]T
}

func (index publicationIndex[T]) get(key string) (T, bool) {
	if value, ok := index.batch[key]; ok {
		return value, true
	}
	value, ok := index.base[key]
	return value, ok
}

// planPublicationLocked builds a private overlay: every candidate in this call
// sees earlier group merges, but no shared map is mutated before persistence.
func (r *Resource) planPublicationLocked(candidates []shared.ResourceCandidate, strict bool) ([]shared.ResourceCandidate, error) {
	byID := publicationIndex[shared.ResourceCandidate]{r.catalog, make(map[string]shared.ResourceCandidate, len(candidates))}
	byGroup := publicationIndex[string]{r.groupIndex, make(map[string]string, len(candidates))}
	byDedupe := publicationIndex[string]{r.dedupeIndex, make(map[string]string, len(candidates))}
	ids := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		isUpdate := false
		if candidate.GroupKey != "" {
			if id, _ := byGroup.get(resourceGroupIndexKey(candidate.Source.PluginID, candidate.GroupKey)); id != "" {
				stored, _ := byID.get(id)
				candidate = plugin.MergeResourceCandidate(stored, candidate)
				candidate.ID = id
				isUpdate = true
			}
		}
		if !isUpdate {
			if id, exists := byDedupe.get(candidate.DedupeKey); exists {
				if !strict {
					continue
				}
				stored, ok := byID.get(id)
				if !ok || stored.Source.PluginID != candidate.Source.PluginID {
					return nil, errors.New("resource deduplication references an unavailable or differently owned resource")
				}
				candidate = stored
				isUpdate = true
			}
		}
		if candidate.ID == "" || (strict && !isUpdate) {
			id, err := gonanoid.New()
			if err != nil && strict {
				return nil, fmt.Errorf("create resource ID: %w", err)
			}
			if id == "" {
				id = candidate.DedupeKey
			}
			candidate.ID = id
		}
		if candidate.ParentID == "" && candidate.ParentGroupKey != "" {
			candidate.ParentID, _ = byGroup.get(resourceGroupIndexKey(candidate.Source.PluginID, candidate.ParentGroupKey))
		}
		if _, selected := byID.batch[candidate.ID]; !selected {
			ids = append(ids, candidate.ID)
		}
		byID.batch[candidate.ID] = candidate
		byDedupe.batch[candidate.DedupeKey] = candidate.ID
		if candidate.GroupKey != "" {
			byGroup.batch[resourceGroupIndexKey(candidate.Source.PluginID, candidate.GroupKey)] = candidate.ID
		}
	}
	// Resolve forward parent references after every ID is known. This makes
	// publication independent of parent/child input order.
	for _, id := range ids {
		candidate := byID.batch[id]
		if candidate.ParentGroupKey != "" && (strict || candidate.ParentID == "") {
			candidate.ParentID, _ = byGroup.get(resourceGroupIndexKey(candidate.Source.PluginID, candidate.ParentGroupKey))
		}
		if strict {
			cloned, err := shared.CloneJSON(candidate)
			if err != nil {
				return nil, fmt.Errorf("copy merged operation resource: %w", err)
			}
			candidate = cloned
			if err := validateCandidate(&candidate); err != nil {
				return nil, fmt.Errorf("merged operation resource: %w", err)
			}
		}
		byID.batch[id] = candidate
	}
	if strict {
		if err := validatePublicationParents(ids, byID, byGroup); err != nil {
			return nil, err
		}
	}
	plan := make([]shared.ResourceCandidate, 0, len(ids))
	for _, id := range ids {
		candidate := byID.batch[id]
		// Explicit operations always return their final durable IDs, even when
		// the merge is a no-op. Passive duplicates need no write or event.
		if !strict && candidate.GroupKey != "" {
			if old, ok := r.catalog[id]; ok && reflect.DeepEqual(old, candidate) {
				continue
			}
		}
		plan = append(plan, candidate)
	}
	return plan, nil
}

func validatePublicationParents(ids []string, byID publicationIndex[shared.ResourceCandidate], byGroup publicationIndex[string]) error {
	for _, id := range ids {
		seen := map[string]bool{}
		for current := id; current != ""; {
			if seen[current] {
				return errors.New("operation resources contain a parent cycle")
			}
			seen[current] = true
			candidate, _ := byID.get(current)
			parentID := candidate.ParentID
			if parentID == "" && candidate.ParentGroupKey != "" {
				parentID, _ = byGroup.get(resourceGroupIndexKey(candidate.Source.PluginID, candidate.ParentGroupKey))
			}
			if parentID == "" && candidate.ParentGroupKey == "" {
				break
			}
			parent, exists := byID.get(parentID)
			if !exists || parent.Source.PluginID != candidate.Source.PluginID {
				return errors.New("operation resource parent is missing or owned by another plugin")
			}
			current = parentID
		}
	}
	return nil
}
