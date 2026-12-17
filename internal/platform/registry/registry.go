package registry

import (
	"context"
	"errors"
	"fmt"

	"github.com/yoskeoka/ai-arena/internal/platform/catalog"
	"github.com/yoskeoka/ai-arena/internal/platform/game"
	"github.com/yoskeoka/ai-arena/internal/platform/gamemaster"
	"github.com/yoskeoka/ai-arena/internal/platform/match"
)

// ErrRecordNotFound distinguishes an external tier miss from a failed lookup.
var ErrRecordNotFound = errors.New("registry: descriptor record not found")

// BuildMode aliases the supported game-master hosting modes.
type BuildMode = gamemaster.Mode

const (
	// BuildModeInProcess runs the game master in-process.
	BuildModeInProcess BuildMode = gamemaster.ModeInProcess
	// BuildModeLocalSubprocess runs the game master as a child process.
	BuildModeLocalSubprocess BuildMode = gamemaster.ModeLocalSubprocess
	// BuildModeFutureExternalAdapter reserves an external adapter mode.
	BuildModeFutureExternalAdapter BuildMode = gamemaster.ModeFutureExternalAdapter
	// BuildModeWASMWASI runs an admitted game bundle in the WASI sandbox.
	BuildModeWASMWASI BuildMode = gamemaster.ModeWASMWASI
)

// RegistryKey identifies one game id and supported semver major.
type RegistryKey struct {
	GameID           string
	GameVersionMajor int
}

// BuildSpec captures the inputs required to build a game-master session.
type BuildSpec struct {
	// Context owns the lifetime of a constructed session, rather than only lookup.
	Context     context.Context
	GameVersion string
	Ruleset     string
	RNGSeed     string
	Players     []game.Player
}

// BuildConstraints describes ruleset-level constraints for a descriptor.
type BuildConstraints struct {
	SupportedRulesets []string
}

// DescriptorRecord is the stored metadata for one game descriptor entry.
type DescriptorRecord struct {
	RegistryKey RegistryKey
	GameID      string
	// GameVersion is the exact admitted release version. Empty preserves the
	// legacy built-in record behavior while artifact-backed records require it.
	GameVersion      string
	ArtifactID       string
	RuntimeArgs      []string
	MemoryLimitPages uint32
	BuildMode        BuildMode
	BuilderID        string
	BuildConstraints BuildConstraints

	// Set only on cache hits so materialization can invalidate that source.
	invalidateCachedArtifact func()
}

// GameDescriptor resolves build functions for one registry entry.
type GameDescriptor struct {
	RegistryKey              RegistryKey
	GameID                   string
	GameVersion              string
	ArtifactID               string
	BuilderID                string
	BuildMode                BuildMode
	BuildConstraints         BuildConstraints
	BuildSession             func(BuildSpec) (gamemaster.Session, error)
	BuildSessionFromSnapshot func(BuildSpec, game.Snapshot) (gamemaster.Session, error)
	SnapshotFromHistory      func(BuildSpec, []match.Event, int) (game.Snapshot, error)
}

// RegistryStore looks up stored descriptor metadata by registry key.
type RegistryStore interface {
	Lookup(context.Context, RegistryKey) (DescriptorRecord, error)
}

// ArtifactRecordLookup resolves one exact admitted artifact identity.
type ArtifactRecordLookup interface {
	LookupArtifact(context.Context, string) (DescriptorRecord, error)
}

// DescriptorResolver materializes a descriptor from stored metadata.
type DescriptorResolver interface {
	Resolve(context.Context, DescriptorRecord) (GameDescriptor, error)
}

// Registry coordinates descriptor lookup and resolution.
type Registry struct {
	store    RegistryStore
	resolver DescriptorResolver
}

// RecordRegistrar is implemented by stores that admit new game releases.
type RecordRegistrar interface {
	Register(context.Context, DescriptorRecord) error
}

type legacyRecordRegistrar interface{ Register(DescriptorRecord) error }

// New constructs a registry from a store and resolver.
func New(store RegistryStore, resolver DescriptorResolver) (*Registry, error) {
	if store == nil {
		return nil, fmt.Errorf("registry: store is required")
	}
	if resolver == nil {
		return nil, fmt.Errorf("registry: resolver is required")
	}
	return &Registry{store: store, resolver: resolver}, nil
}

// Lookup resolves a descriptor by registry key.
func (r *Registry) Lookup(ctx context.Context, key RegistryKey) (GameDescriptor, error) {
	record, err := r.store.Lookup(ctx, key)
	if err != nil {
		return GameDescriptor{}, err
	}
	return r.resolver.Resolve(ctx, record)
}

// Register admits one descriptor release when the configured store is writable.
func (r *Registry) Register(ctx context.Context, record DescriptorRecord) error {
	registrar, ok := r.store.(RecordRegistrar)
	if ok {
		return registrar.Register(ctx, record)
	}
	if legacy, ok := r.store.(legacyRecordRegistrar); ok {
		return legacy.Register(record)
	}
	return fmt.Errorf("registry: configured store is read-only")
}

// ValidateDescriptorRecord validates durable descriptor metadata before storing or resolving it.
func ValidateDescriptorRecord(record DescriptorRecord) error { return validateDescriptorRecord(record) }

// LookupVersion resolves a descriptor by game id and semver version string.
func (r *Registry) LookupVersion(ctx context.Context, gameID, gameVersion string) (GameDescriptor, error) {
	major, err := catalog.MajorVersion(gameVersion)
	if err != nil {
		return GameDescriptor{}, fmt.Errorf("registry: invalid game version %q: %w", gameVersion, err)
	}
	return r.Lookup(ctx, RegistryKey{
		GameID:           gameID,
		GameVersionMajor: major,
	})
}

// LookupArtifact resolves the exact descriptor admitted for an immutable digest.
func (r *Registry) LookupArtifact(ctx context.Context, artifactID string) (GameDescriptor, error) {
	lookup, ok := r.store.(ArtifactRecordLookup)
	if !ok {
		return GameDescriptor{}, fmt.Errorf("registry: configured store cannot look up artifact identity")
	}
	record, err := lookup.LookupArtifact(ctx, artifactID)
	if err != nil {
		return GameDescriptor{}, err
	}
	return r.resolver.Resolve(ctx, record)
}

// Default returns the process-wide default registry.
func Default() *Registry {
	return defaultRegistry
}

// Lookup resolves a descriptor through the default registry.
func Lookup(gameID, gameVersion string) (GameDescriptor, error) {
	return defaultRegistry.LookupVersion(context.Background(), gameID, gameVersion)
}

func validateRegistryKey(key RegistryKey) error {
	if key.GameID == "" {
		return fmt.Errorf("registry: registry key game_id is required")
	}
	if key.GameVersionMajor <= 0 {
		return fmt.Errorf("registry: registry key game_version major must be positive")
	}
	return nil
}

func validateBuildMode(mode BuildMode) error {
	switch mode {
	case BuildModeInProcess, BuildModeLocalSubprocess, BuildModeFutureExternalAdapter, BuildModeWASMWASI:
		return nil
	default:
		if mode == "" {
			return fmt.Errorf("registry: BuildMode is required")
		}
		return fmt.Errorf("registry: unsupported BuildMode %q", mode)
	}
}

func validateBuildConstraints(constraints BuildConstraints) error {
	if len(constraints.SupportedRulesets) == 0 {
		return fmt.Errorf("registry: at least one supported ruleset is required")
	}
	for _, ruleset := range constraints.SupportedRulesets {
		if ruleset == "" {
			return fmt.Errorf("registry: supported ruleset must not be empty")
		}
	}
	return nil
}

func copyBuildConstraints(constraints BuildConstraints) BuildConstraints {
	return BuildConstraints{
		SupportedRulesets: append([]string(nil), constraints.SupportedRulesets...),
	}
}

func sameRulesets(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	seen := make(map[string]int, len(a))
	for _, value := range a {
		seen[value]++
	}
	for _, value := range b {
		count, ok := seen[value]
		if !ok {
			return false
		}
		if count == 1 {
			delete(seen, value)
			continue
		}
		seen[value] = count - 1
	}
	return len(seen) == 0
}
