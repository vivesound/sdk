// Copyright (c) ViveSound, LLC.
// All rights reserved.

package vsctl

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/op/go-logging"
)

var discoveryLog = logging.MustGetLogger("discovery")

const (
	sharedEngineIdentifier = "com.vivesound.viveengine-shared"

	metadataPrefix = "com.vivesound."
	metadataSuffix = ".metadata.json"
)

// EngineMetadata describes a running engine, parsed from its metadata file.
type EngineMetadata struct {
	// Edition is the human-readable edition title, e.g. "ViveEngine (Shared)".
	Edition string `json:"edition"`
	// Identifier is the reverse-DNS engine identifier, derived from the metadata filename.
	Identifier string `json:"identifier"`
	// Version is the engine version, e.g. "1.1.92".
	Version string `json:"version"`
	// RpcAddress is the gRPC address of the engine, e.g. "127.0.0.1:52731".
	RpcAddress string `json:"rpc_address"`
}

// DiscoveryDir is the directory searched for engine metadata files.
// Defaults to the platform-specific system location.
var DiscoveryDir = defaultDiscoveryDir()

// DiscoverEngines finds all engine metadata files on the system and returns
// info about each running engine. Returns an empty slice if none are found.
func DiscoverEngines() ([]EngineMetadata, error) {
	entries, err := os.ReadDir(DiscoveryDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read discovery directory: %w", err)
	}

	var engines []EngineMetadata

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if !strings.HasPrefix(name, metadataPrefix) || !strings.HasSuffix(name, metadataSuffix) {
			continue
		}

		identifier := strings.TrimSuffix(name, metadataSuffix)
		path := filepath.Join(DiscoveryDir, name)

		meta, ok := parseMetadataFile(path, identifier)
		if !ok {
			continue
		}

		engines = append(engines, meta)
	}

	return engines, nil
}

// DefaultEngine selects the default engine to connect to.
//
// Selection rule: if the shared engine edition is present, it is selected;
// otherwise fails with [ErrEngineNotDiscovered].
func DefaultEngine() (EngineMetadata, error) {
	engines, err := DiscoverEngines()
	if err != nil {
		return EngineMetadata{}, err
	}

	for _, engine := range engines {
		if engine.Identifier == sharedEngineIdentifier {
			return engine, nil
		}
	}

	return EngineMetadata{}, ErrEngineNotDiscovered
}

func parseMetadataFile(path, identifier string) (EngineMetadata, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		discoveryLog.Warningf("failed to read metadata file %s: %v", path, err)
		return EngineMetadata{}, false
	}

	var raw struct {
		Edition    string `json:"edition"`
		Version    string `json:"version"`
		RpcAddress string `json:"rpc_address"`
	}

	if err := json.Unmarshal(data, &raw); err != nil {
		discoveryLog.Warningf("failed to parse metadata file %s: %v", path, err)
		return EngineMetadata{}, false
	}

	if raw.Edition == "" || raw.Version == "" || raw.RpcAddress == "" {
		discoveryLog.Warningf("metadata file %s is missing required fields", path)
		return EngineMetadata{}, false
	}

	return EngineMetadata{
		Edition:    raw.Edition,
		Identifier: identifier,
		Version:    raw.Version,
		RpcAddress: raw.RpcAddress,
	}, true
}

func defaultDiscoveryDir() string {
	switch runtime.GOOS {
	case "darwin":
		return "/Library/Application Support"
	case "windows":
		programData := os.Getenv("PROGRAMDATA")
		if programData == "" {
			programData = `C:\ProgramData`
		}
		return filepath.Join(programData, "ViveSound")
	default:
		return "/var/lib/vivesound"
	}
}
