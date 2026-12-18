package main

import (
	"bytes"
	"os"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestCommandNamingHelpers(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, got, want string
	}{
		{"snake case", normalizeName("billable_metrics"), "billable-metrics"},
		{"camel case", normalizeName("invoicePreview"), "invoice-preview"},
		{"plural", singular("customers"), "customer"},
		{"summary", derivedAction("createEvent", "events", "/events", "Send usage events"), "send"},
		{"custom path", derivedAction("invoicePreview", "invoices", "/invoices/preview", "Create an invoice preview"), "preview"},
		{"qualified", qualifiedAction("findAllAppliedCoupons", "coupons", false), "list-applied"},
		{"qualified keeps the noun behind a qualifier", qualifiedAction("findAllAppliedCoupons", "coupons", true), "list-applied-coupons"},
		{"qualified bare verb keeps its short name", qualifiedAction("applyCoupon", "coupons", true), "apply"},
		{"scoped create names what it creates", derivedAction("createCustomerWallet", "wallets", "/customers/{external_customer_id}/wallets", "Create a customer wallet"), "create-customer-wallet"},
		{"scoped destroy names what it destroys", derivedAction("destroySubscriptionEntitlement", "entitlements", "/subscriptions/{external_id}/entitlements/{feature_code}", "Remove"), "destroy-subscription-entitlement"},
		{"scoped bare verb", derivedAction("createEntitlement", "entitlements", "/plans/{code}/entitlements", "Create"), "create"},
		{"scoped apply", derivedAction("applyCoupon", "coupons", "/applied_coupons", "Apply a coupon"), "apply"},
	}
	for _, test := range tests {
		if test.got != test.want {
			t.Errorf("%s = %q, want %q", test.name, test.got, test.want)
		}
	}
}

func TestGeneratorRejectsMissingPaths(t *testing.T) {
	t.Parallel()
	if _, err := (generator{document: map[string]any{}}).operations(); err == nil {
		t.Fatal("missing paths unexpectedly generated")
	}
}

// The terse-output classification is a generator rule, so it is tested here rather than
// re-asserted at 109 call sites. Every write is terse; the excluded cases are the ones
// that would be wrong to reduce: read-shaped POSTs whose body is the answer, and bulk
// ingestion whose output is a summary.
func TestMutationClassification(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		method, action string
		want           bool
	}{
		{"POST", "create", true},
		{"PUT", "update", true},
		{"PATCH", "update", true},
		{"POST", "create-plan-charge", true},
		{"PUT", "update-subscription-alert", true},
		{"PATCH", "update-subscription", true},
		{"DELETE", "delete", true}, // QA X-3: deletes print identifiers plus status
		{"DELETE", "terminate", true},
		{"DELETE", "destroy-plan-charge", true},
		{"POST", "apply", true},
		{"PUT", "finalize", true}, // the new state is the status column
		{"POST", "void", true},
		{"POST", "execute", true},
		{"PUT", "refresh", true},
		{"PATCH", "merge-plan-metadata", true},
		{"POST", "created", true}, // any write not excluded is terse
		{"POST", "updates", true},

		{"GET", "create", false}, // a read is never terse, whatever it is called
		{"HEAD", "create", false},
		{"POST", "preview", false}, // invoices preview: the body is the answer
		{"POST", "estimate", false},
		{"POST", "estimate-fees", false},
		{"POST", "estimate-instant-fees", false},
		{"POST", "batch-estimate-instant-fees", false},
		{"POST", "evaluate-expression", false},
		{"POST", "send", false}, // events send: the summary is the answer
		{"POST", "batch", false},
		{"POST", "download", false},
		{"POST", "download-xml", false},
		{"POST", "checkout-url", false},
		{"POST", "payment-url", false},
		{"POST", "wallet-transaction-payment-url", false},
	} {
		if got := mutationOperation(test.method, test.action); got != test.want {
			t.Errorf("mutationOperation(%q, %q) = %v, want %v", test.method, test.action, got, test.want)
		}
	}
}

// QA M-subscriptions-u: `ending_at` is `type: [string, 'null']` and listed under
// `required`. The union must split into its base type and a nullable flag.
func TestQA_L2f_NullableTypeSplitsUnions(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		schema   map[string]any
		wantType string
		wantNull bool
	}{
		{map[string]any{"type": "integer"}, "integer", false},
		{map[string]any{"type": []any{"integer", "null"}}, "integer", true},
		{map[string]any{"type": []any{"null", "string"}}, "string", true},
		{map[string]any{"type": []any{"boolean"}}, "boolean", false},
		{map[string]any{"type": []any{"integer", "string"}}, "", false},
		{map[string]any{"type": []any{"integer", "string", "null"}}, "", true},
		{map[string]any{"type": "null"}, "null", true},
		{map[string]any{"properties": map[string]any{}}, "", false},
		{nil, "", false},
	} {
		gotType, gotNull := nullableType(test.schema)
		if gotType != test.wantType || gotNull != test.wantNull {
			t.Errorf("nullableType(%v) = (%q, %v), want (%q, %v)", test.schema, gotType, gotNull, test.wantType, test.wantNull)
		}
	}
}

// QA L-2f, M-optional-body: Body.Required follows requestBody.required, whose OpenAPI
// default is false. A nullable field listed under `required` is not a required flag.
func TestQA_MOptionalBody_BodyRequiredFollowsRequestBodyRequired(t *testing.T) {
	t.Parallel()
	schema := map[string]any{
		"type":     "object",
		"required": []any{"thing"},
		"properties": map[string]any{
			"thing": map[string]any{
				"type":     "object",
				"required": []any{"code", "ending_at"},
				"properties": map[string]any{
					"code":      map[string]any{"type": "string"},
					"ending_at": map[string]any{"type": []any{"string", "null"}},
				},
			},
		},
	}
	document := map[string]any{
		"openapi": "3.1.0",
		"info":    map[string]any{"version": "test"},
		"paths": map[string]any{
			"/things": map[string]any{
				"post": map[string]any{"operationId": "createThing", "tags": []any{"things"}, "summary": "Create", "requestBody": map[string]any{"required": true, "content": map[string]any{"application/json": map[string]any{"schema": schema}}}},
				"put":  map[string]any{"operationId": "updateThing", "tags": []any{"things"}, "summary": "Update", "requestBody": map[string]any{"required": false, "content": map[string]any{"application/json": map[string]any{"schema": schema}}}},
			},
			"/things/{code}/void": map[string]any{
				"post": map[string]any{"operationId": "voidThing", "tags": []any{"things"}, "summary": "Void", "parameters": []any{map[string]any{"name": "code", "in": "path", "required": true, "schema": map[string]any{"type": "string"}}}, "requestBody": map[string]any{"content": map[string]any{"application/json": map[string]any{"schema": schema}}}},
			},
		},
	}
	operations, err := (generator{document: document}).operations()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"createThing": true, "updateThing": false, "voidThing": false}
	for _, operation := range operations {
		wantRequired, known := want[operation.OperationID]
		if !known {
			t.Fatalf("unexpected operation %s", operation.OperationID)
		}
		if operation.Body == nil || operation.Body.Required != wantRequired {
			t.Errorf("%s body required = %v, want %v", operation.OperationID, operation.Body != nil && operation.Body.Required, wantRequired)
		}
		for _, field := range operation.Body.Fields {
			switch field.Flag {
			case "code":
				if !field.Required || field.Nullable {
					t.Errorf("%s --code required=%v nullable=%v", operation.OperationID, field.Required, field.Nullable)
				}
			case "ending-at":
				if field.Required || !field.Nullable {
					t.Errorf("%s --ending-at must be optional and nullable, got required=%v nullable=%v", operation.OperationID, field.Required, field.Nullable)
				}
			}
		}
	}
}

// QA type coercion: `coupons create --amount-cents 1` sent `"1"` because the field is
// `type: [integer, 'null']` and the generator only read a plain string type. Unions
// resolve to their non-null member; a oneOf/anyOf resolves only when its scalar members
// agree, so `event.timestamp` (`oneOf [integer, string]`) stays a string.
func TestQA_TypeCoercion_SchemaTypeResolvesUnions(t *testing.T) {
	t.Parallel()
	g := generator{document: map[string]any{"components": map[string]any{"schemas": map[string]any{
		"Cents": map[string]any{"type": "integer"},
	}}}}
	for _, test := range []struct {
		schema map[string]any
		want   string
	}{
		{map[string]any{"type": "integer"}, "integer"},
		{map[string]any{"type": []any{"integer", "null"}}, "integer"},
		{map[string]any{"type": []any{"null", "number"}}, "number"},
		{map[string]any{"type": []any{"boolean", "null"}}, "boolean"},
		{map[string]any{"type": []any{"object", "null"}, "properties": map[string]any{"a": map[string]any{"type": "string"}}}, "object"},
		{map[string]any{"type": []any{"array", "null"}, "items": map[string]any{"type": "string"}}, "array"},
		{map[string]any{"oneOf": []any{map[string]any{"type": "integer"}, map[string]any{"type": "string"}}}, "string"},
		{map[string]any{"anyOf": []any{map[string]any{"type": "integer"}, map[string]any{"$ref": "#/components/schemas/Cents"}}}, "integer"},
		{map[string]any{"oneOf": []any{map[string]any{"type": "integer"}, map[string]any{"type": "null"}}}, "integer"},
		{map[string]any{"oneOf": []any{map[string]any{"type": "object", "properties": map[string]any{}}, map[string]any{"type": "integer"}}}, "string"},
		{map[string]any{"type": "string", "pattern": "^[0-9]+.?[0-9]*$"}, "string"},
		{map[string]any{}, "string"},
		{nil, "string"},
	} {
		if got := g.schemaType(test.schema); got != test.want {
			t.Errorf("schemaType(%v) = %q, want %q", test.schema, got, test.want)
		}
	}
}

// A list with after/before query parameters is cursor-paginated; one with page/per_page
// is not. Only the v2 document records an APIVersion, so the v1 output stays unchanged.
func TestCursorPaginationAndAPIVersion(t *testing.T) {
	t.Parallel()
	document := map[string]any{"paths": map[string]any{
		"/products": map[string]any{"get": map[string]any{
			"operationId": "findAllProducts", "summary": "List products", "tags": []any{"products"},
			"parameters": []any{map[string]any{"name": "after", "in": "query", "schema": map[string]any{"type": "string"}}},
		}},
		"/customers": map[string]any{"get": map[string]any{
			"operationId": "findAllCustomers", "summary": "List customers", "tags": []any{"customers"},
			"parameters": []any{map[string]any{"name": "page", "in": "query", "schema": map[string]any{"type": "integer"}}},
		}},
	}}
	for _, version := range []string{"", "v1", "v2"} {
		operations, err := (generator{document: document, apiVersion: version}).operations()
		if err != nil {
			t.Fatal(err)
		}
		for _, operation := range operations {
			wantVersion := version
			if version == "v1" {
				wantVersion = ""
			}
			if operation.APIVersion != wantVersion {
				t.Errorf("%s with -api-version %q recorded %q", operation.OperationID, version, operation.APIVersion)
			}
			isProducts := operation.Resource == "products"
			if operation.CursorPaginated != isProducts || operation.Paginated == isProducts {
				t.Errorf("%s cursor=%v page=%v", operation.OperationID, operation.CursorPaginated, operation.Paginated)
			}
		}
	}
}

func TestSymbolSuffix(t *testing.T) {
	t.Parallel()
	for version, want := range map[string]string{"": "", "v1": "", "v2": "V2"} {
		if got, err := symbolSuffix(version); err != nil || got != want {
			t.Errorf("symbolSuffix(%q) = %q, %v", version, got, err)
		}
	}
	if _, err := symbolSuffix("v3"); err == nil {
		t.Error("v3 was accepted")
	}
}

// The five object query params of the two pinned specs keep style deepObject, so the
// CLI sends them as name[key]=value. Only --filters accepts list values.
func TestDeepObjectQueryParamsKeepTheirStyle(t *testing.T) {
	t.Parallel()
	want := map[string]bool{
		"v1 customers attributed-usage filters":      true,
		"v1 customers current-usage group":           false,
		"v1 customers current-usage filter_by_group": false,
		"v1 customers projected-usage group":         false,
		"v2 customers list metadata":                 false,
	}
	got := map[string]bool{}
	for _, spec := range []struct{ version, path string }{{"v1", "../../spec/openapi.yaml"}, {"v2", "../../spec/openapi-v2.yaml"}} {
		data, err := os.ReadFile(spec.path)
		if err != nil {
			t.Fatal(err)
		}
		var document map[string]any
		if err := yaml.Unmarshal(data, &document); err != nil {
			t.Fatal(err)
		}
		operations, err := (generator{document: document, apiVersion: spec.version}).operations()
		if err != nil {
			t.Fatal(err)
		}
		for _, operation := range operations {
			for _, parameter := range operation.Parameters {
				if parameter.In != "query" || parameter.Type != "object" {
					continue
				}
				if parameter.Style != "deepObject" || parameter.Explode == nil || !*parameter.Explode {
					t.Errorf("%s %s %s: style %q explode %v", spec.version, operation.Resource, parameter.Name, parameter.Style, parameter.Explode)
				}
				got[spec.version+" "+operation.Resource+" "+operation.Action+" "+parameter.Name] = parameter.ArrayValues
			}
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("deepObject params = %v, want %v", got, want)
	}
}

func TestGeneratorRejectsUnsupportedObjectQueryStyles(t *testing.T) {
	t.Parallel()
	for name, parameter := range map[string]map[string]any{
		"no style":                   {},
		"form style":                 {"style": "form"},
		"explode false":              {"style": "deepObject", "explode": false},
		"deepObject without explode": {"style": "deepObject"},
		"form unexploded":            {"style": "form", "explode": false},
	} {
		parameter["name"] = "group"
		parameter["in"] = "query"
		parameter["schema"] = map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}}
		document := map[string]any{"paths": map[string]any{
			"/usage": map[string]any{"get": map[string]any{
				"operationId": "findUsage", "summary": "Find usage", "tags": []any{"usage"},
				"parameters": []any{parameter},
			}},
		}}
		_, err := (generator{document: document}).operations()
		if err == nil || !strings.Contains(err.Error(), "only style deepObject with explode true is supported") {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

// The runtime registers --all once per kind of pagination, a deepObject flag with
// StringArrayVar, and --all, --watch and --watch-interval with typed setters. pflag panics
// on a flag defined twice, so the generator refuses each collision.
func TestGeneratorRefusesFlagsTheRuntimeWouldDefineTwice(t *testing.T) {
	t.Parallel()
	query := func(name string, extra map[string]any) map[string]any {
		parameter := map[string]any{"name": name, "in": "query", "schema": map[string]any{"type": "string"}}
		for key, value := range extra {
			parameter[key] = value
		}
		return parameter
	}
	deepObject := map[string]any{"style": "deepObject", "explode": true, "schema": map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}}}
	tests := []struct {
		name       string
		parameters []any
		want       string
	}{
		{"page and cursor pagination", []any{query("page", nil), query("after", nil)}, "findUsage has both page (page, per_page) and cursor (after, before) query parameters"},
		{"deepObject after a flag of the same name", []any{query("group[]", nil), query("group", deepObject)}, "findUsage: deepObject query parameter group and parameter group[] both map to --group"},
		{"deepObject after a header of the same name", []any{map[string]any{"name": "group", "in": "header", "schema": map[string]any{"type": "string"}}, query("group", deepObject)}, "both map to --group"},
		{"flag of the same name after a deepObject", []any{query("group", deepObject), query("group[]", nil)}, "findUsage: deepObject query parameter group and parameter group[] both map to --group"},
		{"header of the same name after a deepObject", []any{query("group", deepObject), map[string]any{"name": "group", "in": "header", "schema": map[string]any{"type": "string"}}}, "both map to --group"},
		{"query parameter named like --watch", []any{query("watch", nil)}, "findUsage: query parameter watch maps to --watch, which the CLI defines itself"},
		{"query parameter named like --all on a paginated list", []any{query("page", nil), query("all", nil)}, "findUsage: query parameter all maps to --all, which the CLI defines itself"},
	}
	for _, test := range tests {
		document := map[string]any{"paths": map[string]any{
			"/usage": map[string]any{"get": map[string]any{
				"operationId": "findUsage", "summary": "Find usage", "tags": []any{"usage"},
				"parameters": test.parameters,
			}},
		}}
		_, err := (generator{document: document}).operations()
		if err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s: err = %v, want it to contain %q", test.name, err, test.want)
		}
	}
}

// Lenient mode drops an override that no longer applies, never another body error.
func TestLenientOverridesKeepBodyErrors(t *testing.T) {
	t.Parallel()
	document := map[string]any{"paths": map[string]any{
		"/things": map[string]any{"post": map[string]any{
			"operationId": "createThing", "summary": "Create", "tags": []any{"things"},
			"requestBody": map[string]any{"content": map[string]any{"application/json": map[string]any{"schema": map[string]any{"$ref": "#/components/schemas/Missing"}}}},
		}},
	}}
	var warnings bytes.Buffer
	g := generator{document: document, overrides: map[string]operationOverride{"createThing": {FlagRoot: "thing"}}, lenientOverrides: true, warnings: &warnings}
	if _, err := g.operations(); err == nil || !strings.Contains(err.Error(), "createThing request body") {
		t.Errorf("err = %v, want a request body error", err)
	}
	if warnings.Len() != 0 {
		t.Errorf("warnings = %q, want none", warnings.String())
	}
}
