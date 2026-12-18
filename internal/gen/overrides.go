package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// operationOverride is a generator setting for one operation that the published OpenAPI
// document cannot hold. The drift sync replaces the documents in spec/ but not
// spec/cli-overrides.yaml, so a setting there survives every sync. See DECISIONS.md.
type operationOverride struct {
	// FlagRoot names the object property of the request body whose fields get flags
	// without a prefix. Without it, the generator picks the only required object, and a
	// change to the required list upstream renames every flag of that object.
	FlagRoot string `yaml:"flag_root"`
}

// overrideSection is the top-level key of spec/cli-overrides.yaml for an API version.
func overrideSection(apiVersion string) string {
	if apiVersion == "" {
		return "v1"
	}
	return apiVersion
}

// loadOverrides reads the settings of one API version. An unknown key is an error, so a
// typo cannot be ignored without anyone noticing.
func loadOverrides(path, apiVersion string) (map[string]operationOverride, error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	var sections map[string]map[string]operationOverride
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&sections); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	for section := range sections {
		if section != "v1" && section != "v2" {
			return nil, fmt.Errorf("%s: unknown section %q; use v1 or v2", path, section)
		}
	}
	overrides := sections[overrideSection(apiVersion)]
	for operationID, override := range overrides {
		if override.FlagRoot == "" {
			return nil, fmt.Errorf("%s: %s.%s sets nothing", path, overrideSection(apiVersion), operationID)
		}
	}
	return overrides, nil
}
