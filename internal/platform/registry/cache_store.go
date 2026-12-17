package registry

import (
	"container/list"
	"context"
	"fmt"
	"sync"
	"time"
)

const descriptorCacheTTL = time.Hour

// DurableDescriptorStore reads and registers admitted descriptor metadata.
type DurableDescriptorStore interface {
	RegistryStore
	ArtifactRecordLookup
	RecordRegistrar
}

// cachedDescriptorStore bounds process-local retention of durable descriptor metadata.
type cachedDescriptorStore struct {
	source   DurableDescriptorStore
	capacity int
	now      func() time.Time

	mu         sync.Mutex
	byArtifact map[string]*list.Element
	byKey      map[RegistryKey]*list.Element
	recency    list.List
	generation uint64
}

type descriptorCacheEntry struct {
	record    DescriptorRecord
	expiresAt time.Time
}

// NewCachedDescriptorStore wraps a durable store. A zero capacity returns the
// source directly. A nil clock uses wall time.
func NewCachedDescriptorStore(source DurableDescriptorStore, capacity int, now func() time.Time) DurableDescriptorStore {
	if capacity <= 0 {
		return source
	}
	if now == nil {
		now = time.Now
	}
	return &cachedDescriptorStore{
		source: source, capacity: capacity, now: now,
		byArtifact: make(map[string]*list.Element),
		byKey:      make(map[RegistryKey]*list.Element),
	}
}

func (s *cachedDescriptorStore) Lookup(ctx context.Context, key RegistryKey) (DescriptorRecord, error) {
	return s.lookup(ctx, &key, "")
}

func (s *cachedDescriptorStore) LookupArtifact(ctx context.Context, artifactID string) (DescriptorRecord, error) {
	return s.lookup(ctx, nil, artifactID)
}

func (s *cachedDescriptorStore) lookup(ctx context.Context, key *RegistryKey, artifactID string) (DescriptorRecord, error) {
	if err := ctx.Err(); err != nil {
		return DescriptorRecord{}, err
	}
	s.mu.Lock()
	element := s.byArtifact[artifactID]
	if key != nil {
		element = s.byKey[*key]
	}
	if element = s.unexpired(element, s.now()); element != nil {
		s.recency.MoveToFront(element)
		record := copyDescriptorRecord(element.Value.(descriptorCacheEntry).record)
		s.mu.Unlock()
		digest := record.ArtifactID
		record.invalidateCachedArtifact = func() { s.invalidateArtifact(digest) }
		return record, nil
	}
	generation := s.generation
	s.mu.Unlock()

	var record DescriptorRecord
	var err error
	if key != nil {
		record, err = s.source.Lookup(ctx, *key)
	} else {
		record, err = s.source.LookupArtifact(ctx, artifactID)
	}
	if err != nil {
		return record, err
	}
	if err := validateDescriptorRecord(record); err != nil {
		return DescriptorRecord{}, err
	}
	if record.ArtifactID == "" || (key != nil && record.RegistryKey != *key) ||
		(key == nil && record.ArtifactID != artifactID) {
		return DescriptorRecord{}, fmt.Errorf("registry: durable descriptor does not match lookup identity")
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	// A read that overlapped invalidation may return its original result,
	// but it must not repopulate the cache with a pre-invalidation selection.
	if generation == s.generation {
		s.remember(record, key)
	}
	return copyDescriptorRecord(record), nil
}

func (s *cachedDescriptorStore) remember(record DescriptorRecord, key *RegistryKey) {
	now := s.now()
	element := s.unexpired(s.byArtifact[record.ArtifactID], now)
	if element == nil {
		element = s.recency.PushFront(descriptorCacheEntry{
			record: copyDescriptorRecord(record), expiresAt: now.Add(descriptorCacheTTL),
		})
		s.byArtifact[record.ArtifactID] = element
	} else {
		s.recency.MoveToFront(element)
	}
	if key != nil {
		s.byKey[*key] = element
	}
	if s.recency.Len() > s.capacity {
		s.remove(s.recency.Back())
	}
}

func (s *cachedDescriptorStore) unexpired(element *list.Element, now time.Time) *list.Element {
	if element != nil && !now.Before(element.Value.(descriptorCacheEntry).expiresAt) {
		s.remove(element)
		return nil
	}
	return element
}

func (s *cachedDescriptorStore) remove(element *list.Element) {
	record := element.Value.(descriptorCacheEntry).record
	delete(s.byArtifact, record.ArtifactID)
	if s.byKey[record.RegistryKey] == element {
		delete(s.byKey, record.RegistryKey)
	}
	s.recency.Remove(element)
}

func (s *cachedDescriptorStore) Register(ctx context.Context, record DescriptorRecord) error {
	if err := s.source.Register(ctx, record); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.invalidateArtifactLocked(record.ArtifactID)
	delete(s.byKey, record.RegistryKey)
	return nil
}

func (s *cachedDescriptorStore) invalidateArtifact(artifactID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.invalidateArtifactLocked(artifactID)
}

func (s *cachedDescriptorStore) invalidateArtifactLocked(artifactID string) {
	s.generation++
	if element := s.byArtifact[artifactID]; element != nil {
		s.remove(element)
	}
}
