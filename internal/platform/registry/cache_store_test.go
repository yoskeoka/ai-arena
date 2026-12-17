package registry

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type cacheTestSource struct {
	*InMemoryStore
	keyReads, artifactReads atomic.Int32
	keyError                error
}

func (s *cacheTestSource) Lookup(ctx context.Context, key RegistryKey) (DescriptorRecord, error) {
	s.keyReads.Add(1)
	if s.keyError != nil {
		return DescriptorRecord{}, s.keyError
	}
	return s.InMemoryStore.Lookup(ctx, key)
}

func (s *cacheTestSource) LookupArtifact(ctx context.Context, artifactID string) (DescriptorRecord, error) {
	s.artifactReads.Add(1)
	return s.InMemoryStore.LookupArtifact(ctx, artifactID)
}

func (s *cacheTestSource) Register(_ context.Context, record DescriptorRecord) error {
	return s.InMemoryStore.Register(record)
}

func cacheTestRecord(gameID, version, artifactID string) DescriptorRecord {
	return DescriptorRecord{
		RegistryKey: RegistryKey{GameID: gameID, GameVersionMajor: 1},
		GameID:      gameID, GameVersion: version, ArtifactID: artifactID,
		BuildMode: BuildModeWASMWASI, BuilderID: "artifact/" + artifactID,
		RuntimeArgs: []string{"original"}, BuildConstraints: BuildConstraints{SupportedRulesets: []string{"regular"}},
	}
}

func newCacheTestSource(t *testing.T, records ...DescriptorRecord) *cacheTestSource {
	t.Helper()
	store, err := NewInMemoryStore(records...)
	if err != nil {
		t.Fatal(err)
	}
	return &cacheTestSource{InMemoryStore: store}
}

func TestDescriptorCacheTTLAndCopyIsolation(t *testing.T) {
	ctx := context.Background()
	record := cacheTestRecord("game", "1.0.0", "sha256:first")
	source := newCacheTestSource(t, record)
	now := time.Unix(0, 0)
	cache := NewCachedDescriptorStore(source, 1, func() time.Time { return now })

	first, err := cache.Lookup(ctx, record.RegistryKey)
	if err != nil {
		t.Fatal(err)
	}
	first.RuntimeArgs[0] = "changed"
	now = now.Add(time.Hour - time.Nanosecond)
	hit, err := cache.LookupArtifact(ctx, record.ArtifactID)
	if err != nil || hit.RuntimeArgs[0] != "original" {
		t.Fatalf("cached exact lookup = %+v, %v", hit, err)
	}
	hit.BuildConstraints.SupportedRulesets[0] = "changed"
	hit, err = cache.Lookup(ctx, record.RegistryKey)
	if err != nil || hit.BuildConstraints.SupportedRulesets[0] != "regular" {
		t.Fatalf("cached key lookup = %+v, %v", hit, err)
	}
	if source.keyReads.Load() != 1 || source.artifactReads.Load() != 0 {
		t.Fatal("both indices should hit the same cached descriptor before expiry")
	}

	now = now.Add(time.Nanosecond)
	if _, err := cache.LookupArtifact(ctx, record.ArtifactID); err != nil {
		t.Fatal(err)
	}
	if _, err := cache.Lookup(ctx, record.RegistryKey); err != nil {
		t.Fatal(err)
	}
	if source.keyReads.Load() != 2 || source.artifactReads.Load() != 1 {
		t.Fatal("expiry must remove both indices; an exact miss must not fill the key index")
	}
}

func TestDescriptorCacheEvictsLeastRecentlyUsed(t *testing.T) {
	ctx := context.Background()
	a := cacheTestRecord("a", "1.0.0", "sha256:a")
	b := cacheTestRecord("b", "1.0.0", "sha256:b")
	c := cacheTestRecord("c", "1.0.0", "sha256:c")
	source := newCacheTestSource(t, a, b, c)
	cache := NewCachedDescriptorStore(source, 2, nil)
	for _, record := range []DescriptorRecord{a, b, a, c, a, b} {
		if _, err := cache.Lookup(ctx, record.RegistryKey); err != nil {
			t.Fatal(err)
		}
	}
	if got := source.keyReads.Load(); got != 4 {
		t.Fatalf("durable key reads = %d, want 4", got)
	}
	if _, err := cache.LookupArtifact(ctx, c.ArtifactID); err != nil {
		t.Fatal(err)
	}
	if got := source.artifactReads.Load(); got != 1 {
		t.Fatalf("exact reads after eviction = %d, want 1", got)
	}
}

func TestDescriptorCachePassesThroughZeroCapacityAndFailures(t *testing.T) {
	ctx := context.Background()
	record := cacheTestRecord("game", "1.0.0", "sha256:first")
	source := newCacheTestSource(t, record)
	disabled := NewCachedDescriptorStore(source, 0, func() time.Time {
		t.Fatal("disabled cache used clock")
		return time.Time{}
	})
	for range 2 {
		if _, err := disabled.Lookup(ctx, record.RegistryKey); err != nil {
			t.Fatal(err)
		}
	}
	if source.keyReads.Load() != 2 {
		t.Fatal("disabled cache retained a result")
	}

	cache := NewCachedDescriptorStore(source, 1, nil)
	outage := errors.New("durable store down")
	source.keyError = outage
	for range 2 {
		if _, err := cache.Lookup(ctx, record.RegistryKey); !errors.Is(err, outage) {
			t.Fatalf("key error = %v, want outage", err)
		}
		if _, err := cache.LookupArtifact(ctx, "sha256:missing"); !errors.Is(err, ErrRecordNotFound) {
			t.Fatalf("artifact error = %v, want not found", err)
		}
	}
	if source.keyReads.Load() != 4 || source.artifactReads.Load() != 2 {
		t.Fatal("durable failures and misses must not be cached")
	}
}

func TestDescriptorCacheRegistrationInvalidatesLocalSelection(t *testing.T) {
	ctx := context.Background()
	old := cacheTestRecord("game", "1.0.0", "sha256:old")
	latest := cacheTestRecord("game", "1.1.0", "sha256:latest")
	source := newCacheTestSource(t, old)
	cache := NewCachedDescriptorStore(source, 2, nil)
	if _, err := cache.Lookup(ctx, old.RegistryKey); err != nil {
		t.Fatal(err)
	}
	if err := cache.Register(ctx, latest); err != nil {
		t.Fatal(err)
	}
	got, err := cache.Lookup(ctx, old.RegistryKey)
	if err != nil || got.ArtifactID != latest.ArtifactID {
		t.Fatalf("latest lookup = %+v, %v", got, err)
	}
	if _, err := cache.LookupArtifact(ctx, old.ArtifactID); err != nil || source.artifactReads.Load() != 0 {
		t.Fatalf("old immutable exact lookup should still hit: %v", err)
	}
	if err := cache.Register(ctx, latest); err != nil {
		t.Fatal(err)
	}
	if _, err := cache.LookupArtifact(ctx, latest.ArtifactID); err != nil || source.artifactReads.Load() != 1 {
		t.Fatalf("registered digest should go back to durable storage: %v", err)
	}
	if _, err := cache.Lookup(ctx, latest.RegistryKey); err != nil || source.keyReads.Load() != 3 {
		t.Fatalf("registered key should go back to durable storage: %v", err)
	}
}

func TestDescriptorCacheConcurrentLookups(t *testing.T) {
	ctx := context.Background()
	record := cacheTestRecord("game", "1.0.0", "sha256:first")
	cache := NewCachedDescriptorStore(newCacheTestSource(t, record), 1, nil)
	var group sync.WaitGroup
	for range 30 {
		group.Go(func() {
			if _, err := cache.Lookup(ctx, record.RegistryKey); err != nil {
				t.Error(err)
			}
			got, err := cache.LookupArtifact(ctx, record.ArtifactID)
			if err != nil {
				t.Error(err)
				return
			}
			got.RuntimeArgs[0] = "private copy"
			if got.invalidateCachedArtifact != nil {
				got.invalidateCachedArtifact()
			}
		})
	}
	group.Wait()
}

type blockedDescriptorLookup struct {
	*cacheTestSource
	started chan struct{}
	release chan struct{}
}

func (s *blockedDescriptorLookup) Lookup(ctx context.Context, key RegistryKey) (DescriptorRecord, error) {
	record, err := s.cacheTestSource.Lookup(ctx, key)
	if s.keyReads.Load() == 1 {
		close(s.started)
		<-s.release
	}
	return record, err
}

func TestDescriptorCacheDoesNotRestoreSelectionAfterConcurrentRegistration(t *testing.T) {
	ctx := context.Background()
	old := cacheTestRecord("game", "1.0.0", "sha256:old")
	latest := cacheTestRecord("game", "1.1.0", "sha256:latest")
	source := &blockedDescriptorLookup{
		cacheTestSource: newCacheTestSource(t, old),
		started:         make(chan struct{}),
		release:         make(chan struct{}),
	}
	cache := NewCachedDescriptorStore(source, 2, nil)
	done := make(chan error, 1)
	go func() {
		_, err := cache.Lookup(ctx, old.RegistryKey)
		done <- err
	}()
	<-source.started
	err := cache.Register(ctx, latest)
	close(source.release)
	if readErr := <-done; readErr != nil || err != nil {
		t.Fatalf("concurrent read = %v, write = %v", readErr, err)
	}
	got, err := cache.Lookup(ctx, old.RegistryKey)
	if err != nil || got.ArtifactID != latest.ArtifactID {
		t.Fatalf("lookup after registration = %+v, %v", got, err)
	}
}
