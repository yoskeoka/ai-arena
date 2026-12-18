package catalog

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/yoskeoka/ai-arena/internal/platform/runtime"
)

// LoadedEntry captures one validated AI runtime configuration.
type LoadedEntry struct {
	Runtime runtime.Config
	AIID    string
}

// LoadEntry resolves one AI entry path plus optional sidecar manifest.
func LoadEntry(matchMeta GameMetadata, entryPath string) (LoadedEntry, error) {
	return loadSidecar(matchMeta, entryPath, entryPath+".arena.json", os.ReadFile)
}

// LoadEntryInRoot applies the same sidecar contract to an entry relative to a trusted root.
func LoadEntryInRoot(matchMeta GameMetadata, root *os.Root, entryPath string) (LoadedEntry, error) {
	if !filepath.IsLocal(entryPath) || entryPath == "." {
		return LoadedEntry{}, fmt.Errorf("entry path must name a file within the artifact root")
	}
	if _, err := root.Stat(entryPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return LoadedEntry{}, err
	}
	return loadSidecar(matchMeta, filepath.Join(root.Name(), entryPath), entryPath+".arena.json", root.ReadFile)
}

func loadSidecar(matchMeta GameMetadata, entryPath, sidecarPath string, readFile func(string) ([]byte, error)) (LoadedEntry, error) {
	data, err := readFile(sidecarPath)
	if err == nil {
		var manifest SidecarManifest
		if err := json.Unmarshal(data, &manifest); err != nil {
			return LoadedEntry{}, fmt.Errorf("decode %s: %w", sidecarPath, err)
		}
		aiMeta := GameMetadata{
			GameID:         manifest.Protocol.GameID,
			GameVersion:    manifest.Protocol.GameVersion,
			RulesetVersion: manifest.Protocol.RulesetVersion,
		}
		if err := Compatible(matchMeta, aiMeta); err != nil {
			return LoadedEntry{}, fmt.Errorf("%s metadata incompatible: %w", filepath.Base(entryPath), err)
		}
		if manifest.Protocol.Transport != "" && manifest.Protocol.Transport != "stdio-jsonrpc-ndjson" {
			return LoadedEntry{}, fmt.Errorf("%s transport %q is unsupported", filepath.Base(entryPath), manifest.Protocol.Transport)
		}
		runtimeCfg, err := ResolveRuntime(entryPath, manifest.Runtime)
		if err != nil {
			return LoadedEntry{}, fmt.Errorf("%s runtime invalid: %w", filepath.Base(entryPath), err)
		}
		return LoadedEntry{Runtime: runtimeCfg, AIID: manifest.AIID}, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return LoadedEntry{}, err
	}

	if err := ValidateMetadata(matchMeta); err != nil {
		return LoadedEntry{}, err
	}
	return LoadedEntry{Runtime: FallbackRuntime(entryPath), AIID: filepath.Base(entryPath)}, nil
}
