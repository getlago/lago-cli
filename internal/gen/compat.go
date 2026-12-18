package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/getlago/lago-cli/internal/generated"
)

// flagType is the type the runtime parses a flag value with.
type flagType struct {
	Type    string
	Complex bool
}

// commandFlag is what a script relies on for one flag of a generated command.
type commandFlag struct {
	Type    string
	Complex bool
	// OtherTypes lists the types of the later registrations that read the value of a
	// shared flag, such as a body field with the flag of a query parameter. A value must
	// parse with each of them.
	OtherTypes []flagType
	Required   bool
	// Destinations lists where the runtime sends the value: query or body. The runtime
	// never sends a header or cookie parameter, and reads some flags itself (--all,
	// --watch): those have none.
	Destinations []string
	// Repeatable marks a deepObject flag, which takes one key=value pair or JSON object
	// per occurrence.
	Repeatable bool
}

// commandSurface is the part of a generated command a script relies on: the endpoint it
// calls, the number of its positional arguments, whether it needs a request body, and its
// flags. Descriptions and enum values are left out: the CLI shows enum values in the help
// and never refuses a value. Path parameter names are left out too: a script never types
// them.
type commandSurface struct {
	Method       string
	Path         string
	Arguments    int
	BodyRequired bool
	Flags        map[string]commandFlag
}

// pathParameterName matches a `{name}` placeholder of an operation path.
var pathParameterName = regexp.MustCompile(`\{[^}]*\}`)

// surface lists the commands of a manifest with the flags the runtime registers for them,
// in its order (internal/cli/generated_commands.go). When two parameters or fields share
// a flag, the runtime registers the first one and sends the value to each of them: the
// value must parse with the type of each, the flag is required when one of them is, and
// the destinations come from all. The
// registrations that would panic at runtime (--all twice, a deepObject flag after another
// flag of the same name) are refused by the generator, so they never reach a manifest.
func surface(operations []generated.Operation) map[string]commandSurface {
	result := map[string]commandSurface{}
	for _, operation := range operations {
		command := operation.Resource + " " + operation.Action
		if operation.APIVersion != "" {
			command = operation.APIVersion + " " + command
		}
		entry := commandSurface{
			Method:       operation.Method,
			Path:         pathParameterName.ReplaceAllString(operation.Path, "{}"),
			BodyRequired: operation.Body != nil && operation.Body.Required && operation.Method != http.MethodGet && operation.Method != http.MethodDelete,
			Flags:        map[string]commandFlag{},
		}
		add := func(name, valueType string, complex, required bool, destination string) {
			flag, exists := entry.Flags[name]
			if !exists {
				flag = commandFlag{Type: valueType, Complex: complex, Required: required}
			}
			if exists && destination != "" {
				flag.Required = flag.Required || required
				// A field whose flag a deepObject parameter owns can only be set through
				// --input, so the runtime never parses the flag value with its type.
				added := flagType{Type: valueType, Complex: complex}
				if !flag.Repeatable && !slices.Contains(flagTypes(flag), added) {
					flag.OtherTypes = append(flag.OtherTypes, added)
				}
			}
			if destination != "" && (!flag.Repeatable || !exists) && !slices.Contains(flag.Destinations, destination) {
				flag.Destinations = append(flag.Destinations, destination)
				sort.Strings(flag.Destinations)
			}
			entry.Flags[name] = flag
		}
		for _, parameter := range operation.Parameters {
			if parameter.In == "path" {
				entry.Arguments++
				continue
			}
			destination := ""
			if parameter.In == "query" {
				destination = "query"
			}
			add(parameter.Flag, parameter.Type, isComplex(parameter.Type, false), parameter.Required, destination)
			if parameter.In == "query" && parameter.Style == "deepObject" {
				flag := entry.Flags[parameter.Flag]
				flag.Repeatable = true
				entry.Flags[parameter.Flag] = flag
			}
		}
		if operation.Body != nil {
			add("input", "string", false, false, "body")
			for _, field := range operation.Body.Fields {
				add(field.Flag, field.Type, isComplex(field.Type, field.Complex), field.Required, "body")
			}
		}
		if operation.Paginated {
			add("limit", "string", false, false, "query")
			add("page", "string", false, false, "query")
			add("all", "boolean", false, false, "")
		}
		if operation.CursorPaginated {
			add("all", "boolean", false, false, "")
		}
		if operation.Resource == "events" && operation.Action == "send" {
			add("file", "string", false, false, "")
			add("concurrency", "integer", false, false, "")
		}
		if operation.Method == http.MethodGet {
			add("watch", "boolean", false, false, "")
			add("watch-interval", "duration", false, false, "")
		}
		result[command] = entry
	}
	return result
}

// isComplex tells whether the runtime reads a flag value as JSON.
func isComplex(valueType string, complex bool) bool {
	return complex || valueType == "object" || valueType == "array"
}

// flagTypes lists every type the runtime parses the value of a flag with.
func flagTypes(flag commandFlag) []flagType {
	return append([]flagType{{Type: flag.Type, Complex: flag.Complex}}, flag.OtherTypes...)
}

// compatibleTypes tells whether every value a script passes for flag before, which
// parsed with each of its types, still parses with each type of flag after. A type of
// after accepts those values when it accepts every value of one type of before.
func compatibleTypes(before, after commandFlag) bool {
	for _, next := range flagTypes(after) {
		accepted := false
		for _, old := range flagTypes(before) {
			accepted = accepted || compatibleType(old, next)
		}
		if !accepted {
			return false
		}
	}
	return true
}

// compatibleType tells whether every value a script passes for a flag of type before is
// still accepted with type after. Every generated flag is a string flag: the runtime
// accepts any integer as a number, and any text as a string.
func compatibleType(before, after flagType) bool {
	if before.Complex != after.Complex {
		return false
	}
	if before.Type == after.Type {
		return true
	}
	if before.Complex {
		return false
	}
	switch after.Type {
	case "number":
		return before.Type == "integer"
	case "string":
		return before.Type == "integer" || before.Type == "number" || before.Type == "boolean"
	}
	return false
}

func describeType(flag commandFlag) string {
	var names []string
	for _, valueType := range flagTypes(flag) {
		if valueType.Complex && valueType.Type != "object" && valueType.Type != "array" {
			names = append(names, "JSON "+valueType.Type)
		} else {
			names = append(names, valueType.Type)
		}
	}
	return strings.Join(names, " and ")
}

func describeDestinations(destinations []string) string {
	if len(destinations) == 0 {
		return "the CLI"
	}
	return strings.Join(destinations, " and ")
}

// breakingChanges lists what a script written against baseline can no longer run against
// current: a removed command or flag, another endpoint, another number of positional
// arguments, a request body that became required, a flag that changed type, destination
// or repetition, a flag that became required, and a new required flag.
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
		if old.Method != next.Method || old.Path != next.Path {
			changes = append(changes, fmt.Sprintf("`lago %s` now calls %s %s instead of %s %s", command, next.Method, next.Path, old.Method, old.Path))
		}
		if old.Arguments != next.Arguments {
			changes = append(changes, fmt.Sprintf("`lago %s` takes %d arguments instead of %d", command, next.Arguments, old.Arguments))
		}
		if !old.BodyRequired && next.BodyRequired {
			changes = append(changes, fmt.Sprintf("`lago %s` now requires a request body", command))
		}
		for _, name := range sortedKeys(old.Flags) {
			oldFlag := old.Flags[name]
			newFlag, exists := next.Flags[name]
			if !exists {
				changes = append(changes, fmt.Sprintf("`lago %s --%s` was removed", command, name))
				continue
			}
			if !compatibleTypes(oldFlag, newFlag) {
				changes = append(changes, fmt.Sprintf("`lago %s --%s` changed type from %s to %s", command, name, describeType(oldFlag), describeType(newFlag)))
			}
			if !oldFlag.Required && newFlag.Required {
				changes = append(changes, fmt.Sprintf("`lago %s --%s` became required", command, name))
			}
			// A value that the runtime used to drop (a header parameter) and now sends
			// breaks no script.
			if len(oldFlag.Destinations) > 0 && !slices.Equal(oldFlag.Destinations, newFlag.Destinations) {
				changes = append(changes, fmt.Sprintf("`lago %s --%s` now sends its value to %s instead of %s", command, name, describeDestinations(newFlag.Destinations), describeDestinations(oldFlag.Destinations)))
			}
			switch {
			case oldFlag.Repeatable && !newFlag.Repeatable:
				changes = append(changes, fmt.Sprintf("`lago %s --%s` can no longer be repeated", command, name))
			case !oldFlag.Repeatable && newFlag.Repeatable:
				changes = append(changes, fmt.Sprintf("`lago %s --%s` now takes one key=value pair or JSON object per occurrence", command, name))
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

// compatBreakStatus is the exit status of a comparison that found breaking changes, so
// that scripts/check-compat.sh can tell it from a failure to run (status 1).
const compatBreakStatus = 2

// runCompat compares two manifests and exits with compatBreakStatus when the current one
// breaks a command of the baseline. CI runs it against the manifest of the base branch.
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
	os.Exit(compatBreakStatus)
}
