package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/getlago/lago-cli/internal/generated"
)

// commandFlag is what a script relies on for one flag of a generated command.
type commandFlag struct {
	Type     string
	Required bool
}

// commandSurface is the part of a generated command a script relies on: its name, its
// positional arguments and its flags. Descriptions and enum values are left out: the CLI
// shows enum values in the help and never refuses a value.
type commandSurface struct {
	Arguments []string
	Flags     map[string]commandFlag
}

// surface lists the commands of a manifest with the flags the runtime registers for them
// (internal/cli/generated_commands.go). The first registration of a flag wins there, so
// it wins here too.
func surface(operations []generated.Operation) map[string]commandSurface {
	result := map[string]commandSurface{}
	for _, operation := range operations {
		command := operation.Resource + " " + operation.Action
		if operation.APIVersion != "" {
			command = operation.APIVersion + " " + command
		}
		entry := commandSurface{Flags: map[string]commandFlag{}}
		add := func(name, valueType string, required bool) {
			if _, exists := entry.Flags[name]; !exists {
				entry.Flags[name] = commandFlag{Type: valueType, Required: required}
			}
		}
		for _, parameter := range operation.Parameters {
			if parameter.In == "path" {
				entry.Arguments = append(entry.Arguments, parameter.Name)
				continue
			}
			add(parameter.Flag, parameter.Type, parameter.Required)
		}
		if operation.Body != nil {
			add("input", "string", false)
			for _, field := range operation.Body.Fields {
				add(field.Flag, field.Type, field.Required)
			}
		}
		if operation.Paginated {
			add("limit", "string", false)
			add("page", "string", false)
			add("all", "boolean", false)
		}
		if operation.CursorPaginated {
			add("all", "boolean", false)
		}
		result[command] = entry
	}
	return result
}

// breakingChanges lists what a script written against baseline can no longer run against
// current: a removed command or flag, a changed list of positional arguments, a flag that
// changed type or became required, and a new required flag.
func breakingChanges(baseline, current []generated.Operation) []string {
	before, after := surface(baseline), surface(current)
	var changes []string
	for _, command := range sortedKeys(before) {
		old := before[command]
		next, exists := after[command]
		if !exists {
			changes = append(changes, fmt.Sprintf("`lago %s` was removed", command))
			continue
		}
		if strings.Join(old.Arguments, " ") != strings.Join(next.Arguments, " ") {
			changes = append(changes, fmt.Sprintf("`lago %s` takes arguments <%s> instead of <%s>", command, strings.Join(next.Arguments, "> <"), strings.Join(old.Arguments, "> <")))
		}
		for _, name := range sortedKeys(old.Flags) {
			oldFlag := old.Flags[name]
			newFlag, exists := next.Flags[name]
			switch {
			case !exists:
				changes = append(changes, fmt.Sprintf("`lago %s --%s` was removed", command, name))
			case oldFlag.Type != newFlag.Type:
				changes = append(changes, fmt.Sprintf("`lago %s --%s` changed type from %s to %s", command, name, oldFlag.Type, newFlag.Type))
			case !oldFlag.Required && newFlag.Required:
				changes = append(changes, fmt.Sprintf("`lago %s --%s` became required", command, name))
			}
		}
		for _, name := range sortedKeys(next.Flags) {
			if _, existed := old.Flags[name]; !existed && next.Flags[name].Required {
				changes = append(changes, fmt.Sprintf("`lago %s --%s` was added as a required flag", command, name))
			}
		}
	}
	sort.Strings(changes)
	return changes
}

func readManifest(path string) ([]generated.Operation, error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	var manifest struct {
		Operations []generated.Operation `json:"operations"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return manifest.Operations, nil
}

// runCompat compares two manifests and exits 1 when the current one breaks a command of
// the baseline. CI runs it against the manifest of the base branch.
func runCompat(baselinePath, manifestPath string) {
	baseline, err := readManifest(baselinePath)
	fatalIf(err)
	current, err := readManifest(manifestPath)
	fatalIf(err)
	changes := breakingChanges(baseline, current)
	if len(changes) == 0 {
		fmt.Printf("%s: no breaking change to the command line\n", manifestPath)
		return
	}
	fmt.Printf("%s: %d breaking changes to the command line:\n", manifestPath, len(changes))
	for _, change := range changes {
		fmt.Printf("- %s\n", change)
	}
	os.Exit(1)
}
