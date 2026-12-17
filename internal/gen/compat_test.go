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
		// A renamed path parameter is not breaking: a script never types its name.
		current[3] = compatOperation("taxes", "delete", nil, generated.Parameter{Name: "tax_code", In: "path", Type: "string"})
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
			compatOperation("customers", "get", nil, generated.Parameter{Name: "external_id", In: "path", Type: "string"}, generated.Parameter{Name: "lago_id", In: "path", Type: "string"}),
			compatOperation("customers", "list", nil, generated.Parameter{Name: "page", Flag: "page", In: "query", Type: "integer", Required: true}),
			{Resource: "plans", Action: "list", APIVersion: "v2"},
		}
		want := []string{
			"`lago billable-metrics evaluate-expression --code` was removed",
			"`lago billable-metrics evaluate-expression --properties` changed type from object to string",
			"`lago billable-metrics evaluate-expression --timestamp` was added as a required flag",
			"`lago customers get` takes 2 arguments instead of 1",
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

	t.Run("a GET that becomes a POST loses --watch", func(t *testing.T) {
		t.Parallel()
		get := generated.Operation{Resource: "invoices", Action: "refresh", Method: "GET", Path: "/invoices/{lago_id}/refresh"}
		post := generated.Operation{Resource: "invoices", Action: "refresh", Method: "POST", Path: "/invoices/{lago_id}/refresh"}
		want := []string{
			"`lago invoices refresh --watch-interval` was removed",
			"`lago invoices refresh --watch` was removed",
			"`lago invoices refresh` now calls POST /invoices/{}/refresh instead of GET /invoices/{}/refresh",
		}
		if changes := breakingChanges([]generated.Operation{get}, []generated.Operation{post}); !reflect.DeepEqual(changes, want) {
			t.Errorf("breaking changes =\n%v\nwant\n%v", changes, want)
		}
	})

	t.Run("events send keeps --file and --concurrency", func(t *testing.T) {
		t.Parallel()
		send := generated.Operation{Resource: "events", Action: "send", Method: "POST", Path: "/events"}
		renamed := generated.Operation{Resource: "events", Action: "create", Method: "POST", Path: "/events"}
		surfaces := surface([]generated.Operation{send})
		want := map[string]commandFlag{"file": {Type: "string"}, "concurrency": {Type: "integer"}}
		if got := surfaces["events send"].Flags; !reflect.DeepEqual(got, want) {
			t.Errorf("events send flags = %v, want %v", got, want)
		}
		if changes := breakingChanges([]generated.Operation{send}, []generated.Operation{renamed}); !reflect.DeepEqual(changes, []string{"`lago events send` was removed"}) {
			t.Errorf("breaking changes = %v", changes)
		}
	})

	t.Run("an endpoint change is reported, a path parameter rename is not", func(t *testing.T) {
		t.Parallel()
		before := []generated.Operation{
			{Resource: "taxes", Action: "delete", Method: "DELETE", Path: "/taxes/{code}", Parameters: []generated.Parameter{{Name: "code", In: "path"}}},
			{Resource: "taxes", Action: "update", Method: "PUT", Path: "/taxes/{code}", Parameters: []generated.Parameter{{Name: "code", In: "path"}}},
		}
		after := []generated.Operation{
			{Resource: "taxes", Action: "delete", Method: "DELETE", Path: "/taxes/{tax_code}", Parameters: []generated.Parameter{{Name: "tax_code", In: "path"}}},
			{Resource: "taxes", Action: "update", Method: "PUT", Path: "/taxes/{code}/archive", Parameters: []generated.Parameter{{Name: "code", In: "path"}}},
		}
		want := []string{"`lago taxes update` now calls PUT /taxes/{}/archive instead of PUT /taxes/{}"}
		if changes := breakingChanges(before, after); !reflect.DeepEqual(changes, want) {
			t.Errorf("breaking changes = %v, want %v", changes, want)
		}
	})

	t.Run("a request body that becomes required is reported", func(t *testing.T) {
		t.Parallel()
		operation := func(method string, required bool) generated.Operation {
			return generated.Operation{Resource: "invoices", Action: "void", Method: method, Path: "/invoices/{}/void", Body: &generated.Body{Required: required}}
		}
		want := []string{"`lago invoices void` now requires a request body"}
		if changes := breakingChanges([]generated.Operation{operation("POST", false)}, []generated.Operation{operation("POST", true)}); !reflect.DeepEqual(changes, want) {
			t.Errorf("breaking changes = %v, want %v", changes, want)
		}
		// The runtime never asks for a body on a DELETE, and a body that becomes optional
		// breaks nothing.
		if changes := breakingChanges([]generated.Operation{operation("DELETE", false)}, []generated.Operation{operation("DELETE", true)}); len(changes) != 0 {
			t.Errorf("DELETE breaking changes = %v, want none", changes)
		}
		if changes := breakingChanges([]generated.Operation{operation("POST", true)}, []generated.Operation{operation("POST", false)}); len(changes) != 0 {
			t.Errorf("optional body breaking changes = %v, want none", changes)
		}
	})

	t.Run("a flag whose value goes elsewhere is reported", func(t *testing.T) {
		t.Parallel()
		before := compatOperation("subscriptions", "update", []generated.Field{{Flag: "status", Type: "string"}, {Flag: "name", Type: "string"}},
			generated.Parameter{Name: "status", Flag: "status", In: "query", Type: "string"},
			generated.Parameter{Name: "metadata", Flag: "metadata", In: "query", Type: "object", Style: "deepObject"},
			generated.Parameter{Name: "plan_code", Flag: "plan-code", In: "query", Type: "string"},
		)
		after := compatOperation("subscriptions", "update", []generated.Field{{Flag: "status", Type: "string"}, {Flag: "name", Type: "string"}, {Flag: "plan-code", Type: "string"}},
			generated.Parameter{Name: "metadata", Flag: "metadata", In: "query", Type: "object"},
			generated.Parameter{Name: "name", Flag: "name", In: "query", Type: "string", Style: "deepObject"},
		)
		want := []string{
			"`lago subscriptions update --metadata` can no longer be repeated",
			"`lago subscriptions update --name` now sends its value to query instead of body",
			"`lago subscriptions update --name` now takes one key=value pair or JSON object per occurrence",
			"`lago subscriptions update --plan-code` now sends its value to body instead of query",
			"`lago subscriptions update --status` now sends its value to body instead of body and query",
		}
		if changes := breakingChanges([]generated.Operation{before}, []generated.Operation{after}); !reflect.DeepEqual(changes, want) {
			t.Errorf("breaking changes =\n%v\nwant\n%v", changes, want)
		}
	})

	t.Run("a type widening passes, a narrowing fails", func(t *testing.T) {
		t.Parallel()
		operation := func(fields ...generated.Field) []generated.Operation {
			return []generated.Operation{compatOperation("plans", "create", fields)}
		}
		before := operation(
			generated.Field{Flag: "amount", Type: "integer"},
			generated.Field{Flag: "rate", Type: "number"},
			generated.Field{Flag: "count", Type: "integer"},
			generated.Field{Flag: "active", Type: "boolean"},
			generated.Field{Flag: "price", Type: "number"},
			generated.Field{Flag: "tags", Type: "array"},
			generated.Field{Flag: "config", Type: "string", Complex: true},
		)
		after := operation(
			generated.Field{Flag: "amount", Type: "number"},
			generated.Field{Flag: "rate", Type: "string"},
			generated.Field{Flag: "count", Type: "string"},
			generated.Field{Flag: "active", Type: "string"},
			generated.Field{Flag: "price", Type: "integer"},
			generated.Field{Flag: "tags", Type: "string"},
			generated.Field{Flag: "config", Type: "string"},
		)
		want := []string{
			"`lago plans create --config` changed type from JSON string to string",
			"`lago plans create --price` changed type from number to integer",
			"`lago plans create --tags` changed type from array to string",
		}
		if changes := breakingChanges(before, after); !reflect.DeepEqual(changes, want) {
			t.Errorf("breaking changes =\n%v\nwant\n%v", changes, want)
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
