package service

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/yoskeoka/ai-arena/artifactbundle"
	"github.com/yoskeoka/ai-arena/internal/platform/catalog"
	"github.com/yoskeoka/ai-arena/internal/platform/contract"
	"github.com/yoskeoka/ai-arena/internal/platform/registry"
	"github.com/yoskeoka/ai-arena/internal/platform/runtime"
)

// DefaultAdmissionValidator checks submission structure, registry compatibility, and dry-run startability.
type DefaultAdmissionValidator struct {
	registry *registry.Registry
	dryRun   DryRunChecker
}

// NewDefaultAdmissionValidator constructs the initial submission admission validator.
func NewDefaultAdmissionValidator(reg *registry.Registry, dryRun DryRunChecker) (*DefaultAdmissionValidator, error) {
	if dryRun == nil {
		return nil, fmt.Errorf("service: dry-run checker is required")
	}
	if reg == nil {
		reg = registry.Default()
	}
	return &DefaultAdmissionValidator{
		registry: reg,
		dryRun:   dryRun,
	}, nil
}

// Validate enforces the initial service skeleton admission contract.
func (v *DefaultAdmissionValidator) Validate(ctx context.Context, submission MatchSubmission) error {
	if err := ValidateSubmission(submission); err != nil {
		return err
	}

	var descriptor registry.GameDescriptor
	var err error
	artifactID := submission.GameArtifactID
	if artifactID != "" {
		descriptor, err = v.registry.LookupArtifact(ctx, artifactID)
		if err != nil {
			return err
		}
		if descriptor.ArtifactID != artifactID || descriptor.GameID != submission.Game.GameID || descriptor.GameVersion != submission.Game.GameVersion {
			return fmt.Errorf(
				"service: game artifact %q does not match game %q version %q",
				artifactID,
				submission.Game.GameID,
				submission.Game.GameVersion,
			)
		}
	} else {
		descriptor, err = v.registry.LookupVersion(ctx, submission.Game.GameID, submission.Game.GameVersion)
		if err != nil {
			return err
		}
	}
	if !slicesContain(descriptor.BuildConstraints.SupportedRulesets, submission.Game.RulesetVersion) {
		return fmt.Errorf(
			"service: ruleset %q is not supported for game %q version %q",
			submission.Game.RulesetVersion,
			submission.Game.GameID,
			submission.Game.GameVersion,
		)
	}
	return v.dryRun.Check(ctx, submission)
}

// LocalDryRunChecker resolves local artifact locators and verifies minimal runtime startability.
type LocalDryRunChecker struct {
	baseDir string
	bundles BundleStore
}

// NewLocalDryRunChecker constructs the initial local file-backed dry-run validator.
func NewLocalDryRunChecker(baseDir string) (*LocalDryRunChecker, error) {
	if strings.TrimSpace(baseDir) == "" {
		return nil, fmt.Errorf("service: base_dir is required")
	}
	return &LocalDryRunChecker{baseDir: baseDir}, nil
}

// WithBundleStore enables admission checks for digest-identified AI bundles.
func (c *LocalDryRunChecker) WithBundleStore(bundles BundleStore) *LocalDryRunChecker {
	c.bundles = bundles
	return c
}

// Check validates local artifact locator resolution and runtime entrypoint existence.
func (c *LocalDryRunChecker) Check(ctx context.Context, submission MatchSubmission) error {
	if looksLikeURI(submission.OutputDir) {
		return fmt.Errorf("service: output_dir must be a local path")
	}

	for _, player := range submission.Players {
		if strings.TrimSpace(player.ArtifactID) != "" {
			if c.bundles == nil {
				return fmt.Errorf("service: %s admission failed: artifact bundle store is not configured", player.PlayerID)
			}
			data, err := c.bundles.Read(ctx, player.ArtifactID)
			if err != nil {
				return fmt.Errorf("service: %s admission failed: read artifact bundle: %w", player.PlayerID, err)
			}
			bundle, err := artifactbundle.Read(data)
			if err != nil {
				return fmt.Errorf("service: %s admission failed: invalid artifact bundle: %w", player.PlayerID, err)
			}
			if bundle.Digest != player.ArtifactID || bundle.Manifest.ArtifactKind != "ai" {
				return fmt.Errorf("service: %s admission failed: artifact_id is not an AI bundle", player.PlayerID)
			}
			continue
		}
		if _, err := validateRegisteredArtifact(c.baseDir, submission.Game, player.ArtifactRef); err != nil {
			return fmt.Errorf("service: %s admission failed: %w", player.PlayerID, err)
		}
	}
	return nil
}

func validateRegisteredArtifact(baseDir string, meta contract.GameMetadata, artifactRef string) (catalog.LoadedEntry, error) {
	root, err := openArtifactRoot(baseDir)
	if err != nil {
		return catalog.LoadedEntry{}, err
	}
	defer root.Close()
	return loadRegisteredArtifact(root, catalog.GameMetadata(meta), artifactRef)
}

func openArtifactRoot(baseDir string) (*os.Root, error) {
	baseDir, err := filepath.Abs(baseDir)
	if err != nil {
		return nil, err
	}
	return os.OpenRoot(baseDir)
}

func loadRegisteredArtifact(root *os.Root, meta catalog.GameMetadata, artifactRef string) (catalog.LoadedEntry, error) {
	entryPath, err := resolveLocalArtifactRef(root.Name(), artifactRef)
	if err != nil {
		return catalog.LoadedEntry{}, fmt.Errorf("artifact_ref invalid: %w", err)
	}
	loaded, err := catalog.LoadEntryInRoot(meta, root, entryPath)
	if err != nil {
		return catalog.LoadedEntry{}, err
	}
	cfg := &loaded.Runtime
	switch cfg.Kind {
	case "", runtime.KindLocalSubprocess:
		err = ensureCommandStartable(root, cfg.Command)
	case runtime.KindWASMWASI:
		cfg.ModulePath, err = artifactRelativePath(root.Name(), cfg.ModulePath)
		if err == nil {
			var info os.FileInfo
			info, err = root.Stat(cfg.ModulePath)
			if err == nil && !info.Mode().IsRegular() {
				err = fmt.Errorf("WASM module must be a regular file")
			}
		}
	default:
		err = fmt.Errorf("unsupported runtime kind %q", cfg.Kind)
	}
	if err != nil {
		return catalog.LoadedEntry{}, fmt.Errorf("runtime entrypoint invalid: %w", err)
	}
	return loaded, nil
}

func resolveLocalArtifactRef(baseDir, artifactRef string) (string, error) {
	if strings.TrimSpace(artifactRef) == "" {
		return "", fmt.Errorf("artifact_ref is required")
	}
	if parsed, err := url.Parse(artifactRef); err == nil && parsed.Scheme != "" {
		if parsed.Scheme != "file" {
			return "", fmt.Errorf("unsupported artifact_ref scheme %q", parsed.Scheme)
		}
		if parsed.User != nil || (parsed.Host != "" && parsed.Host != "localhost") {
			return "", fmt.Errorf("expected a local file host")
		}
		artifactRef = parsed.Path
	}
	return artifactRelativePath(baseDir, artifactRef)
}

func artifactRelativePath(baseDir, name string) (string, error) {
	if filepath.IsAbs(name) {
		var err error
		name, err = filepath.Rel(baseDir, name)
		if err != nil {
			return "", err
		}
	}
	if !filepath.IsLocal(name) {
		return "", fmt.Errorf("path must stay within the artifact root")
	}
	return filepath.Clean(name), nil
}

func ensureCommandStartable(root *os.Root, command []string) error {
	if len(command) == 0 {
		return fmt.Errorf("runtime.command is required")
	}
	if len(command) >= 3 && command[0] == "go" && command[1] == "run" {
		target, err := goRunTargetIndex(command)
		if err != nil {
			return err
		}
		if err := ensureCommandTargetExists(root, command[target]); err != nil {
			return err
		}
		if strings.HasSuffix(command[target], ".go") {
			for _, filename := range command[target+1:] {
				if !strings.HasSuffix(filename, ".go") {
					break
				}
				if err := ensureCommandTargetExists(root, filename); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if !looksLikePath(command[0]) {
		return nil
	}
	return ensureCommandTargetExists(root, command[0])
}

func goRunTargetIndex(command []string) (int, error) {
	const separator = "--"

	for i := 2; i < len(command); i++ {
		arg := command[i]
		if arg == separator {
			if i+1 >= len(command) {
				return 0, fmt.Errorf("go run command is missing a package or file target")
			}
			return i + 1, nil
		}
		if !strings.HasPrefix(arg, "-") || arg == "-" {
			return i, nil
		}
		if strings.Contains(arg, "=") || isGoRunBooleanFlag(arg) {
			continue
		}
		if isGoRunValueFlag(arg) {
			i++
			if i >= len(command) {
				return 0, fmt.Errorf("go run flag %q is missing a value", arg)
			}
			continue
		}
	}
	return 0, fmt.Errorf("go run command is missing a package or file target")
}

func ensureCommandTargetExists(root *os.Root, target string) error {
	name, err := artifactRelativePath(root.Name(), target)
	if err != nil {
		return err
	}
	_, err = root.Stat(name)
	return err
}

func looksLikePath(value string) bool {
	return filepath.IsAbs(value) ||
		strings.HasPrefix(value, ".") ||
		strings.Contains(value, string(filepath.Separator))
}

func looksLikeURI(value string) bool {
	parsed, err := url.Parse(value)
	return err == nil && parsed.Scheme != ""
}

func slicesContain(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func isGoRunBooleanFlag(flag string) bool {
	switch flag {
	case "-asan", "-cover", "-modcacherw", "-msan", "-n", "-race", "-trimpath", "-v", "-work", "-x":
		return true
	default:
		return false
	}
}

func isGoRunValueFlag(flag string) bool {
	switch flag {
	case "-C", "-buildmode", "-buildvcs", "-compiler", "-exec", "-mod", "-modfile", "-overlay", "-pgo", "-pkgdir", "-tags", "-toolexec":
		return true
	default:
		return false
	}
}
