package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// evaluateDocument mirrors `POST /billable_metrics/evaluate_expression` after `event`
// stopped being required: no required object is left to pick as the primary key.
func evaluateDocument() map[string]any {
	schema := map[string]any{
		"type":     "object",
		"required": []any{"expression"},
		"properties": map[string]any{
			"expression": map[string]any{"type": "string"},
			"event": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"code":       map[string]any{"type": "string"},
					"properties": map[string]any{"type": "object", "additionalProperties": true},
				},
			},
		},
	}
	return map[string]any{
		"openapi": "3.1.0",
		"info":    map[string]any{"version": "test"},
		"paths": map[string]any{
			"/billable_metrics/evaluate_expression": map[string]any{
				"post": map[string]any{"operationId": "evaluateExpression", "tags": []any{"billable_metrics"}, "summary": "Evaluate", "requestBody": map[string]any{"required": true, "content": map[string]any{"application/json": map[string]any{"schema": schema}}}},
			},
			"/billable_metrics/{code}": map[string]any{
				"delete": map[string]any{"operationId": "destroyBillableMetric", "tags": []any{"billable_metrics"}, "summary": "Delete", "parameters": []any{map[string]any{"name": "code", "in": "path", "required": true, "schema": map[string]any{"type": "string"}}}},
			},
		},
	}
}

// evaluateDocumentWithObjects adds to the body of evaluateExpression two objects whose
// fields get no flags of their own: one without properties, one with
// additionalProperties.
func evaluateDocumentWithObjects() map[string]any {
	document := evaluateDocument()
	paths := document["paths"].(map[string]any)
	operation := paths["/billable_metrics/evaluate_expression"].(map[string]any)["post"].(map[string]any)
	content := operation["requestBody"].(map[string]any)["content"].(map[string]any)
	schema := content["application/json"].(map[string]any)["schema"].(map[string]any)
	properties := schema["properties"].(map[string]any)
	properties["empty"] = map[string]any{"type": "object"}
	properties["free"] = map[string]any{"type": "object", "properties": map[string]any{"name": map[string]any{"type": "string"}}, "additionalProperties": true}
	return document
}

func bodyFlags(t *testing.T, g generator) []string {
	t.Helper()
	operations, err := g.operations()
	if err != nil {
		t.Fatal(err)
	}
	for _, operation := range operations {
		if operation.OperationID != "evaluateExpression" {
			continue
		}
		var flags []string
		for _, field := range operation.Body.Fields {
			flags = append(flags, field.Flag)
		}
		return flags
	}
	t.Fatal("evaluateExpression was not generated")
	return nil
}

func TestFlagRootKeepsFlagsWithoutPrefix(t *testing.T) {
	t.Parallel()
	if got, want := bodyFlags(t, generator{document: evaluateDocument()}), []string{"event-code", "event-properties", "expression"}; !reflect.DeepEqual(got, want) {
		t.Errorf("without override, flags = %v, want %v", got, want)
	}
	got := bodyFlags(t, generator{document: evaluateDocument(), overrides: map[string]operationOverride{"evaluateExpression": {FlagRoot: "event"}}})
	if want := []string{"code", "properties", "expression"}; !reflect.DeepEqual(got, want) {
		t.Errorf("with flag_root event, flags = %v, want %v", got, want)
	}
}

// Strict mode, used by make generate and generate-check, fails on an override that no
// longer applies. Lenient mode, used by the drift sync, drops it with a warning and
// generates the flags as without it.
func TestFlagRootRefusesWhatItCannotApply(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		overrides map[string]operationOverride
		want      string
	}{
		{"unknown operation", map[string]operationOverride{"evaluateThing": {FlagRoot: "event"}}, `names operation "evaluateThing"`},
		{"unknown property", map[string]operationOverride{"evaluateExpression": {FlagRoot: "evnt"}}, `flag_root "evnt" is not a property`},
		{"scalar property", map[string]operationOverride{"evaluateExpression": {FlagRoot: "expression"}}, `flag_root "expression" is not an object`},
		{"object without properties", map[string]operationOverride{"evaluateExpression": {FlagRoot: "empty"}}, `flag_root "empty" is an object with no fields to keep`},
		{"object with additionalProperties", map[string]operationOverride{"evaluateExpression": {FlagRoot: "free"}}, `flag_root "free" is an object with no fields to keep`},
		{"operation without body", map[string]operationOverride{"destroyBillableMetric": {FlagRoot: "event"}}, "has no request body"},
	}
	withoutOverride := bodyFlags(t, generator{document: evaluateDocumentWithObjects()})
	for _, test := range tests {
		_, err := (generator{document: evaluateDocumentWithObjects(), overrides: test.overrides}).operations()
		if err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s: error = %v, want it to contain %q", test.name, err, test.want)
		}

		var warnings bytes.Buffer
		lenient := generator{document: evaluateDocumentWithObjects(), overrides: test.overrides, lenientOverrides: true, warnings: &warnings}
		if got := bodyFlags(t, lenient); !reflect.DeepEqual(got, withoutOverride) {
			t.Errorf("%s: lenient flags = %v, want %v", test.name, got, withoutOverride)
		}
		if got := warnings.String(); !strings.HasPrefix(got, "warning: spec/cli-overrides.yaml: ") || !strings.Contains(got, test.want) || !strings.HasSuffix(got, "; generating without it\n") {
			t.Errorf("%s: warnings = %q, want one about %q", test.name, got, test.want)
		}
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Parallel()
	write := func(content string) string {
		path := filepath.Join(t.TempDir(), "cli-overrides.yaml")
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	path := write("v1:\n  evaluateExpression:\n    flag_root: event\nv2: {}\n")
	v1, err := loadOverrides(path, "")
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]operationOverride{"evaluateExpression": {FlagRoot: "event"}}; !reflect.DeepEqual(v1, want) {
		t.Errorf("v1 overrides = %v, want %v", v1, want)
	}
	if v2, err := loadOverrides(path, "v2"); err != nil || len(v2) != 0 {
		t.Errorf("v2 overrides = %v, %v; want none", v2, err)
	}
	if overrides, err := loadOverrides(write(""), ""); err != nil || len(overrides) != 0 {
		t.Errorf("empty file = %v, %v; want no override", overrides, err)
	}

	failures := map[string]string{
		"unknown key":     "v1:\n  evaluateExpression:\n    flag_rot: event\n",
		"unknown section": "v3:\n  evaluateExpression:\n    flag_root: event\n",
		"empty override":  "v1:\n  evaluateExpression: {}\n",
	}
	for name, content := range failures {
		if _, err := loadOverrides(write(content), ""); err == nil {
			t.Errorf("%s: loaded without an error", name)
		}
	}
	if _, err := loadOverrides(filepath.Join(t.TempDir(), "missing.yaml"), ""); err == nil {
		t.Error("a missing file loaded without an error")
	}
}

// The committed file must load for both documents, or `make generate` fails.
func TestCommittedOverridesLoad(t *testing.T) {
	t.Parallel()
	for _, apiVersion := range []string{"", "v2"} {
		if _, err := loadOverrides("../../spec/cli-overrides.yaml", apiVersion); err != nil {
			t.Errorf("api version %q: %v", apiVersion, err)
		}
	}
}

// A flag_root that is still an object of the body can make two fields share a flag after
// drift: `primary.authorization.amount` and a new sibling `authorization.amount` both map
// to --authorization-amount. Strict mode fails, lenient mode drops the override.
func TestFlagRootThatMakesFlagsCollide(t *testing.T) {
	t.Parallel()
	amount := map[string]any{"type": "object", "properties": map[string]any{"amount": map[string]any{"type": "integer"}}}
	document := evaluateDocument()
	paths := document["paths"].(map[string]any)
	operation := paths["/billable_metrics/evaluate_expression"].(map[string]any)["post"].(map[string]any)
	content := operation["requestBody"].(map[string]any)["content"].(map[string]any)
	content["application/json"] = map[string]any{"schema": map[string]any{
		"type": "object",
		"properties": map[string]any{
			"primary":       map[string]any{"type": "object", "properties": map[string]any{"authorization": amount}},
			"authorization": amount,
		},
	}}
	overrides := map[string]operationOverride{"evaluateExpression": {FlagRoot: "primary"}}
	want := `flag_root "primary" makes body fields [authorization amount] and [primary authorization amount] both map to --authorization-amount`

	_, err := (generator{document: document, overrides: overrides}).operations()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("strict error = %v, want it to contain %q", err, want)
	}

	var warnings bytes.Buffer
	got := bodyFlags(t, generator{document: document, overrides: overrides, lenientOverrides: true, warnings: &warnings})
	if want := []string{"authorization-amount", "primary-authorization-amount"}; !reflect.DeepEqual(got, want) {
		t.Errorf("lenient flags = %v, want %v", got, want)
	}
	if !strings.Contains(warnings.String(), want) {
		t.Errorf("warnings = %q, want one about %q", warnings.String(), want)
	}
}

// Lenient mode drops only an override that no longer applies: a valid one still renames
// the flags, without a warning.
func TestLenientOverridesKeepAValidOverride(t *testing.T) {
	t.Parallel()
	var warnings bytes.Buffer
	got := bodyFlags(t, generator{document: evaluateDocument(), overrides: map[string]operationOverride{"evaluateExpression": {FlagRoot: "event"}}, lenientOverrides: true, warnings: &warnings})
	if want := []string{"code", "properties", "expression"}; !reflect.DeepEqual(got, want) {
		t.Errorf("flags = %v, want %v", got, want)
	}
	if warnings.Len() != 0 {
		t.Errorf("warnings = %q, want none", warnings.String())
	}
}
