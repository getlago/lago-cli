package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/getlago/lago-cli/internal/generated"
)

func compatOperation(resource, action string, body []generated.Field, parameters ...generated.Parameter) generated.Operation {
	operation := generated.Operation{Resource: resource, Action: action, Parameters: parameters}
	if body != nil {
		operation.Body = &generated.Body{Fields: body}
	}
	return operation
}

func TestBreakingChanges(t *testing.T) {
	t.Parallel()
	baseline := []generated.Operation{
		compatOperation("billable-metrics", "evaluate-expression", []generated.Field{
			{Flag: "expression", Type: "string", Required: true},
			{Flag: "code", Type: "string"},
			{Flag: "properties", Type: "object", Enum: []string{"a"}},
		}),
		compatOperation("customers", "get", nil, generated.Parameter{Name: "external_id", In: "path", Type: "string"}),
		compatOperation("customers", "list", nil, generated.Parameter{Name: "page", Flag: "page", In: "query", Type: "integer"}),
		compatOperation("taxes", "delete", nil, generated.Parameter{Name: "code", In: "path", Type: "string"}),
		{Resource: "plans", Action: "list", APIVersion: "v2", Parameters: []generated.Parameter{{Name: "limit", Flag: "limit", In: "query", Type: "integer"}}},
	}

	t.Run("an unchanged surface passes", func(t *testing.T) {
		t.Parallel()
		current := append([]generated.Operation{}, baseline...)
		// New commands, new optional flags, new enum values and new descriptions are not breaking.
		current[0] = compatOperation("billable-metrics", "evaluate-expression", []generated.Field{
			{Flag: "expression", Type: "string", Required: true, Description: "new"},
			{Flag: "code", Type: "string"},
			{Flag: "properties", Type: "object", Enum: []string{"a", "b"}},
			{Flag: "timestamp", Type: "string"},
		})
		current = append(current, compatOperation("coupons", "list", nil))
		if changes := breakingChanges(baseline, current); len(changes) != 0 {
			t.Errorf("breaking changes = %v, want none", changes)
		}
	})

	t.Run("every kind of break is reported", func(t *testing.T) {
		t.Parallel()
		current := []generated.Operation{
			compatOperation("billable-metrics", "evaluate-expression", []generated.Field{
				{Flag: "expression", Type: "string", Required: true},
				{Flag: "event-code", Type: "string"},
				{Flag: "properties", Type: "string"},
				{Flag: "timestamp", Type: "string", Required: true},
			}),
			compatOperation("customers", "get", nil, generated.Parameter{Name: "lago_id", In: "path", Type: "string"}),
			compatOperation("customers", "list", nil, generated.Parameter{Name: "page", Flag: "page", In: "query", Type: "integer", Required: true}),
			{Resource: "plans", Action: "list", APIVersion: "v2"},
		}
		want := []string{
			"`lago billable-metrics evaluate-expression --code` was removed",
			"`lago billable-metrics evaluate-expression --properties` changed type from object to string",
			"`lago billable-metrics evaluate-expression --timestamp` was added as a required flag",
			"`lago customers get` takes arguments <lago_id> instead of <external_id>",
			"`lago customers list --page` became required",
			"`lago taxes delete` was removed",
			"`lago v2 plans list --limit` was removed",
		}
		if changes := breakingChanges(baseline, current); !reflect.DeepEqual(changes, want) {
			t.Errorf("breaking changes =\n%v\nwant\n%v", changes, want)
		}
	})

	t.Run("flags added by the runtime count", func(t *testing.T) {
		t.Parallel()
		paginated := generated.Operation{Resource: "invoices", Action: "list", Paginated: true}
		current := generated.Operation{Resource: "invoices", Action: "list"}
		want := []string{
			"`lago invoices list --all` was removed",
			"`lago invoices list --limit` was removed",
			"`lago invoices list --page` was removed",
		}
		if changes := breakingChanges([]generated.Operation{paginated}, []generated.Operation{current}); !reflect.DeepEqual(changes, want) {
			t.Errorf("breaking changes = %v, want %v", changes, want)
		}
	})
}

func TestReadManifest(t *testing.T) {
	t.Parallel()
	operations, err := readManifest("../../spec/operations.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(operations) == 0 {
		t.Fatal("the committed manifest has no operation")
	}
	if changes := breakingChanges(operations, operations); len(changes) != 0 {
		t.Errorf("a manifest breaks itself: %v", changes)
	}

	path := filepath.Join(t.TempDir(), "broken.json")
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readManifest(path); err == nil {
		t.Error("a broken manifest was read without an error")
	}
	data, _ := json.Marshal(map[string]any{"operations": []any{}})
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if operations, err := readManifest(path); err != nil || len(operations) != 0 {
		t.Errorf("empty manifest = %v, %v", operations, err)
	}
}
