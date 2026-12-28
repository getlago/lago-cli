package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/getlago/lago-cli/internal/apperr"
)

// fakeCatalog is an in-memory stand-in for the lago-api v2 catalog endpoints apply
// uses. Lists page two items at a time so every list goes through the cursor walk.
type fakeCatalog struct {
	t        *testing.T
	mutex    sync.Mutex
	objects  map[string]map[string]map[string]any // collection -> code -> object
	children map[string]map[string]map[string]any // "rate_cards/<code>/rates" -> identity -> child
	writes   []string
	bodies   map[string]map[string]any
	failOn   string // "METHOD /path" answered with a 422
	// v1Plans is what GET /api/v1/plans answers: the v1 plans with their charges.
	v1Plans []any
	reads   []string
	// walletsOff answers 403 to every plan wallet request, as without catalog_wallets.
	walletsOff bool
}

// The fixtures date rates from 2026-11-01: pin the clock the rate checks read before it.
func init() {
	applyNow = func() time.Time { return time.Date(2026, 10, 15, 12, 0, 0, 0, time.UTC) }
}

var fakeWrappers = map[string]string{
	"billable_metrics": "billable_metric", "product_categories": "product_category", "products": "product",
	"rate_cards": "rate_card", "plans": "plan", "rates": "rate", "applied_rate_cards": "applied_rate_card", "contracts": "contract",
	"wallets": "plan_wallet", "credit_allocations": "credit_allocation",
}

func newFakeCatalog(t *testing.T) *fakeCatalog {
	catalog := &fakeCatalog{t: t, objects: map[string]map[string]map[string]any{}, children: map[string]map[string]map[string]any{}, bodies: map[string]map[string]any{}}
	for _, kind := range applyKinds {
		catalog.objects[kind.key] = map[string]map[string]any{}
	}
	catalog.objects["contracts"] = map[string]map[string]any{}
	return catalog
}

func (c *fakeCatalog) put(collection, code string, object map[string]any) {
	object["code"] = code
	if object["lago_id"] == nil {
		object["lago_id"] = "id-" + collection + "-" + code
	}
	c.objects[collection][code] = object
}

// fakeHidden are fields lago-api only returns through expands[]: they are stored, left
// out of every response, and expanded on a show.
var fakeHidden = map[string]string{"tax_codes": "taxes", "filters": "filters", "metadata": "metadata"}

func fakeView(object map[string]any, expands []string) map[string]any {
	view := map[string]any{}
	for key, value := range object {
		if _, hidden := fakeHidden[key]; !hidden {
			view[key] = value
		}
	}
	for _, name := range expands {
		switch name {
		case "taxes":
			codes, _ := object["tax_codes"].([]any)
			taxes := make([]any, 0, len(codes))
			for _, code := range codes {
				taxes = append(taxes, map[string]any{"code": code})
			}
			view["taxes"] = taxes
		case "metadata":
			view["metadata"] = object["metadata"]
		case "filters":
			filters, _ := object["filters"].([]any)
			if filters == nil {
				filters = []any{}
			}
			view["filters"] = filters
		}
	}
	return view
}

func (c *fakeCatalog) putChild(parentCollection, parent, collection, identity string, object map[string]any) {
	key := parentCollection + "/" + parent + "/" + collection
	if c.children[key] == nil {
		c.children[key] = map[string]map[string]any{}
	}
	if collection == "rates" {
		object["code"] = identity
		if object["status"] == nil {
			object["status"] = "active"
		}
	} else if collection == "applied_rate_cards" {
		object["rate_card_code"] = identity
	} else {
		object["code"] = identity
	}
	c.children[key][identity] = object
}

func (c *fakeCatalog) server() string {
	server := jsonAPI(c.t, func(response http.ResponseWriter, request *http.Request) {
		c.mutex.Lock()
		defer c.mutex.Unlock()
		if request.Method == http.MethodGet && request.URL.Path == "/api/v1/plans" {
			c.reads = append(c.reads, "GET v1 /plans")
			encoded, _ := json.Marshal(map[string]any{"plans": c.v1Plans, "meta": map[string]any{"next_page": nil}})
			_, _ = response.Write(encoded)
			return
		}
		path := strings.TrimPrefix(request.URL.Path, "/api/v2/")
		if path == request.URL.Path {
			c.t.Errorf("request outside /api/v2: %s", request.URL.Path)
		}
		line := request.Method + " /" + path
		if request.Method == http.MethodGet {
			c.reads = append(c.reads, line+"?"+request.URL.RawQuery)
		}
		if request.Method != http.MethodGet {
			c.writes = append(c.writes, line)
			if body, _ := io.ReadAll(request.Body); len(body) > 0 {
				var decoded map[string]any
				_ = json.Unmarshal(body, &decoded)
				c.bodies[line] = decoded
			}
		}
		if line == c.failOn {
			response.WriteHeader(http.StatusUnprocessableEntity)
			_, _ = io.WriteString(response, `{"status":422,"error":"Unprocessable Entity","code":"validation_errors","error_details":{"name":["value_is_mandatory"]}}`)
			return
		}
		if path == "organizations" {
			_, _ = io.WriteString(response, `{"organization":{"lago_id":"org_1","name":"Test org"}}`)
			return
		}
		parts := strings.Split(path, "/")
		if c.walletsOff && len(parts) > 2 && parts[2] == "wallets" {
			response.WriteHeader(http.StatusForbidden)
			_, _ = io.WriteString(response, `{"status":403,"error":"Forbidden","code":"feature_unavailable"}`)
			return
		}
		if len(parts) > 2 && parts[2] == "wallets" && c.objects["plans"][parts[1]] == nil {
			response.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(response, `{"status":404,"error":"Not Found","code":"plan_not_found"}`)
			return
		}
		var store map[string]map[string]any
		var collection string
		var identity string
		switch len(parts) {
		case 1, 2:
			collection = parts[0]
			store = c.objects[collection]
			if len(parts) == 2 {
				identity = parts[1]
			}
		case 3, 4:
			collection = parts[2]
			key := parts[0] + "/" + parts[1] + "/" + parts[2]
			if c.children[key] == nil {
				c.children[key] = map[string]map[string]any{}
			}
			store = c.children[key]
			if len(parts) == 4 {
				identity = parts[3]
			}
		case 5, 6:
			collection = parts[4]
			key := strings.Join(parts[:5], "/")
			if c.children[key] == nil {
				c.children[key] = map[string]map[string]any{}
			}
			store = c.children[key]
			if len(parts) == 6 {
				identity = parts[5]
			}
		}
		if store == nil {
			response.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(response, `{"status":404,"error":"Not Found","code":"not_found"}`)
			return
		}
		wrapper := fakeWrappers[collection]
		query := request.URL.Query()
		switch request.Method {
		case http.MethodGet:
			if identity != "" {
				object, exists := store[identity]
				if !exists {
					response.WriteHeader(http.StatusNotFound)
					_, _ = io.WriteString(response, `{"status":404,"error":"Not Found","code":"not_found"}`)
					return
				}
				encoded, _ := json.Marshal(map[string]any{wrapper: fakeView(object, query["expands[]"])})
				_, _ = response.Write(encoded)
				return
			}
			if len(query["expands[]"]) > 0 {
				c.t.Errorf("%s: lago-api refuses expands on a list", line)
			}
			// lago-api returns the rates of a card whole and refuses pagination.
			if (collection == "rates" || collection == "credit_allocations") && (query.Has("limit") || query.Has("after") || query.Has("before")) {
				response.WriteHeader(http.StatusBadRequest)
				_, _ = io.WriteString(response, `{"status":400,"error":"Bad Request","code":"invalid_pagination_parameter"}`)
				return
			}
			if rateCardID := query.Get("rate_card_id"); rateCardID != "" && collection == "plans" {
				store = c.plansApplying(rateCardID)
			}
			if planCode := query.Get("plan_code"); planCode != "" && collection == "contracts" {
				filtered := map[string]map[string]any{}
				for id, contract := range store {
					if contract["plan_code"] == planCode {
						filtered[id] = contract
					}
				}
				store = filtered
			}
			codes := make([]string, 0, len(store))
			for code := range store {
				codes = append(codes, code)
			}
			sort.Strings(codes)
			start := 0
			if after := request.URL.Query().Get("after"); after != "" {
				_, _ = fmt.Sscan(after, &start)
			}
			end := min(start+2, len(codes))
			if collection == "credit_allocations" {
				end = len(codes)
			}
			items := make([]any, 0, 2)
			for _, code := range codes[start:end] {
				items = append(items, fakeView(store[code], nil))
			}
			listKey := collection
			if collection == "wallets" {
				listKey = "plan_wallets"
			}
			var next any
			if end < len(codes) {
				next = fmt.Sprint(end)
			}
			encoded, _ := json.Marshal(map[string]any{listKey: items, "meta": map[string]any{"next_cursor": next}})
			_, _ = response.Write(encoded)
		case http.MethodPost:
			recorded, _ := c.bodies[line][wrapper].(map[string]any)
			fields := copyFields(recorded)
			key := "code"
			if collection == "applied_rate_cards" {
				key = "rate_card_code"
			}
			code, _ := fields[key].(string)
			if collection == "rate_cards" {
				rates, _ := fields["rates"].([]any)
				delete(fields, "rates")
				for _, raw := range rates {
					rate := raw.(map[string]any)
					c.putChild("rate_cards", code, "rates", rate["code"].(string), rate)
				}
			}
			if collection == "wallets" {
				allocations, _ := fields["credit_allocations"].([]any)
				delete(fields, "credit_allocations")
				for _, raw := range allocations {
					allocation := raw.(map[string]any)
					c.putChild(path, code, "credit_allocations", allocation["code"].(string), allocation)
				}
			}
			if collection == "rates" {
				fields["status"] = "pending"
			}
			fields["lago_id"] = fmt.Sprintf("id-%s-%s-%d", collection, code, len(c.writes))
			store[code] = fields
			encoded, _ := json.Marshal(map[string]any{wrapper: fakeView(fields, nil)})
			_, _ = response.Write(encoded)
		case http.MethodPut:
			fields, _ := c.bodies[line][wrapper].(map[string]any)
			for key, value := range fields {
				store[identity][key] = value
			}
			encoded, _ := json.Marshal(map[string]any{wrapper: fakeView(store[identity], nil)})
			_, _ = response.Write(encoded)
		case http.MethodDelete:
			delete(store, identity)
			_, _ = io.WriteString(response, `{}`)
		}
	})
	profileAt(c.t, server.URL)
	return server.URL
}

// plansApplying is the plans list filtered by rate_card_id.
func (c *fakeCatalog) plansApplying(rateCardID string) map[string]map[string]any {
	plans := map[string]map[string]any{}
	for code, card := range c.objects["rate_cards"] {
		if card["lago_id"] != rateCardID {
			continue
		}
		for plan, object := range c.objects["plans"] {
			if _, applied := c.children["plans/"+plan+"/applied_rate_cards"][code]; applied {
				plans[plan] = object
			}
		}
	}
	return plans
}

func (c *fakeCatalog) takeWrites() []string {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	writes := c.writes
	c.writes = nil
	return writes
}

func writeCatalogFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

const catalogMetrics = `
billable_metrics:
  - code: billing_volume
    name: Billing volume
    aggregation_type: sum_agg
    field_name: total_usd_billing_volume
    recurring: false
`

const catalogProducts = `
product_categories:
  - code: usage
    name: Usage
products:
  - code: billing_volume
    name: Billing volume
    product_type: metered
    product_category_code: usage
    billable_metric_code: billing_volume
`

const catalogRateCards = `
rate_cards:
  - code: billing_volume_usd
    product_code: billing_volume
    name: Billing volume (USD)
    currency: USD
    billing_timing: arrears
    rates:
      - code: bv_2026_11
        effective_from: 2026-11-01T00:00:00Z
        rate_model: percentage
        rate_properties:
          rate: 0.7
        billing_interval_unit: month
        billing_interval_count: 1
`

const catalogPlans = `
plans:
  - code: launch
    name: Launch
    currency: USD
    applied_rate_cards:
      - rate_card_code: billing_volume_usd
        units: "1"
`

func catalogFiles() map[string]string {
	return map[string]string{
		"metrics.yml":           catalogMetrics,
		"catalog/products.yaml": catalogProducts,
		"catalog/rates.yml":     catalogRateCards,
		"plans.yml":             catalogPlans,
		"README.md":             "not a catalog file",
	}
}

// A first apply creates every object in dependency order, records them in the state,
// and a second apply finds nothing to do.
func TestApplyCreatesInDependencyOrderThenConverges(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.server()
	dir := writeCatalogFiles(t, catalogFiles())

	stdout, stderr, err := execute(t, "", "v2", "apply", dir)
	if err != nil {
		t.Fatalf("apply: %v\n%s", err, stderr)
	}
	want := []string{
		"POST /billable_metrics", "POST /product_categories", "POST /products", "POST /rate_cards", "POST /plans",
		"POST /plans/launch/applied_rate_cards",
	}
	if got := catalog.takeWrites(); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("writes = %v, want %v", got, want)
	}
	if !strings.Contains(stdout, "Plan: 6 to create, 0 to update, 0 to delete, 0 unchanged.") || !strings.Contains(stdout, "with 1 rate(s)") {
		t.Fatalf("plan output:\n%s", stdout)
	}
	rateCard := catalog.bodies["POST /rate_cards"]["rate_card"].(map[string]any)
	rate := rateCard["rates"].([]any)[0].(map[string]any)
	if fmt.Sprint(rate["rate_properties"]) != "map[rate:0.7]" || rate["effective_from"] != "2026-11-01T00:00:00Z" {
		t.Fatalf("rate body = %v", rate)
	}

	stateData, err := os.ReadFile(filepath.Join(dir, ".lago-state", "org_1.json"))
	if err != nil {
		t.Fatal(err)
	}
	var state applyState
	if err := json.Unmarshal(stateData, &state); err != nil {
		t.Fatal(err)
	}
	if state.OrganizationID != "org_1" || strings.Join(sortedKeysOf(state.Managed["products"]), ",") != "billing_volume" || strings.Join(sortedKeysOf(state.Managed["plans"]), ",") != "launch" {
		t.Fatalf("state = %+v", state)
	}
	if id := state.Managed["products"]["billing_volume"]; id == "" || id != catalog.objects["products"]["billing_volume"]["lago_id"] {
		t.Fatalf("state records lago_id %q for the product, Lago has %v", id, catalog.objects["products"]["billing_volume"]["lago_id"])
	}

	// The API answers numbers and timestamps in its own format; they still match.
	catalog.children["rate_cards/billing_volume_usd/rates"]["bv_2026_11"]["effective_from"] = "2026-11-01T00:00:00.000000Z"
	catalog.children["rate_cards/billing_volume_usd/rates"]["bv_2026_11"]["rate_properties"] = map[string]any{"rate": "0.70", "pricing_group_keys": []any{}}
	catalog.children["plans/launch/applied_rate_cards"]["billing_volume_usd"]["units"] = "1.0"
	_, stderr, err = execute(t, "", "v2", "apply", dir)
	if err != nil {
		t.Fatal(err)
	}
	if writes := catalog.takeWrites(); len(writes) != 0 || !strings.Contains(stderr, "Nothing to apply.") {
		t.Fatalf("second apply wrote %v, stderr %s", writes, stderr)
	}
}

func TestApplyDryRunSendsNoWrite(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.server()
	dir := writeCatalogFiles(t, catalogFiles())
	stdout, stderr, err := execute(t, "", "--dry-run", "v2", "apply", dir)
	if err != nil {
		t.Fatal(err)
	}
	if writes := catalog.takeWrites(); len(writes) != 0 {
		t.Fatalf("dry run wrote %v", writes)
	}
	if !strings.Contains(stdout, "6 to create") || !strings.Contains(stderr, "Dry run: no request was sent.") {
		t.Fatalf("stdout=%s stderr=%s", stdout, stderr)
	}
	if _, err := os.Stat(filepath.Join(dir, ".lago-state")); !os.IsNotExist(err) {
		t.Fatalf("dry run wrote the state: %v", err)
	}
}

// An existing object is adopted and updated with only the fields that differ.
func TestApplyUpdatesOnlyChangedFields(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.put("billable_metrics", "billing_volume", map[string]any{"name": "Old name", "aggregation_type": "sum_agg", "field_name": "total_usd_billing_volume", "recurring": false, "description": nil})
	catalog.put("product_categories", "usage", map[string]any{"name": "Usage"})
	catalog.server()
	dir := writeCatalogFiles(t, map[string]string{"metrics.yml": catalogMetrics, "categories.yml": "product_categories:\n  - code: usage\n    name: Usage\n"})

	stdout, _, err := execute(t, "", "v2", "apply", dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := catalog.takeWrites(); strings.Join(got, ",") != "PUT /billable_metrics/billing_volume" {
		t.Fatalf("writes = %v", got)
	}
	body := catalog.bodies["PUT /billable_metrics/billing_volume"]["billable_metric"].(map[string]any)
	if len(body) != 1 || body["name"] != "Billing volume" {
		t.Fatalf("update body = %v, want only the name", body)
	}
	if !strings.Contains(stdout, "adopted: already in Lago") || !strings.Contains(stdout, "unchanged") {
		t.Fatalf("plan:\n%s", stdout)
	}
}

func TestApplyRefusesInvalidFolders(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.put("product_categories", "usage", map[string]any{"name": "Usage"})
	catalog.put("billable_metrics", "billing_volume", map[string]any{"name": "Billing volume", "aggregation_type": "count_agg"})
	catalog.put("products", "billing_volume", map[string]any{"name": "Billing volume", "product_type": "fixed", "product_category_code": "usage"})
	catalog.server()

	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"immutable field", map[string]string{"p.yml": catalogProducts}, `product_type cannot change in place (Lago has "fixed", the files declare "metered")`},
		{"unknown field", map[string]string{"m.yml": "billable_metrics:\n  - code: x\n    colour: red\n"}, `unknown field "colour"`},
		{"unknown key", map[string]string{"m.yml": "coupons: []\n"}, `unknown key "coupons"`},
		{"not a list", map[string]string{"m.yml": "products: {}\n"}, "products must be a list"},
		{"not a map", map[string]string{"m.yml": "- a\n"}, "the document is not a map"},
		{"missing code", map[string]string{"m.yml": "products:\n  - name: x\n"}, "code is required"},
		{"duplicate", map[string]string{"a.yml": catalogMetrics, "b.yml": catalogMetrics}, `billable metric "billing_volume" is declared twice`},
		{"bad reference", map[string]string{"r.yml": strings.Replace(catalogRateCards, "product_code: billing_volume", "product_code: nope", 1)}, `product_code "nope" is neither declared nor in Lago`},
		{"bad plan reference", map[string]string{"p.yml": catalogPlans}, `rate card "billing_volume_usd" is neither declared nor in Lago`},
		{"odd number", map[string]string{"m.yml": "billable_metrics:\n  - code: x\n    rounding_precision: 1_000\n"}, "is not a plain decimal number"},
		{"repeated key", map[string]string{"m.yml": "billable_metrics:\n  - code: x\n    code: y\n"}, `key "code" is repeated`},
		{"bad yaml", map[string]string{"m.yml": "billable_metrics: [\n"}, "m.yml: yaml:"},
		{"child not a list", map[string]string{"p.yml": "plans:\n  - code: x\n    applied_rate_cards: {}\n"}, "applied_rate_cards must be a list"},
		{"child without identity", map[string]string{"p.yml": "plans:\n  - code: x\n    applied_rate_cards:\n      - units: 1\n"}, "rate_card_code is required"},
		{"child unknown field", map[string]string{"p.yml": "plans:\n  - code: x\n    applied_rate_cards:\n      - rate_card_code: a\n        rate_phases: []\n"}, `unknown field "rate_phases"`},
		{"child duplicate", map[string]string{"p.yml": "plans:\n  - code: x\n    applied_rate_cards:\n      - rate_card_code: a\n      - rate_card_code: a\n"}, "declared twice"},
		{"empty folder", map[string]string{"notes.txt": "x"}, "no .yml or .yaml file"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeCatalogFiles(t, tc.files)
			_, _, err := execute(t, "", "v2", "apply", dir)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
			if writes := catalog.takeWrites(); len(writes) != 0 {
				t.Fatalf("an invalid folder wrote %v", writes)
			}
		})
	}
}

// --prune deletes the managed objects the files dropped, children first, and never an
// object the folder does not manage. Active rates are history and stay.
func TestApplyPruneDeletesOnlyManagedObjects(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.server()
	extra := `
billable_metrics:
  - code: tmp_metric
    name: Tmp
    aggregation_type: count_agg
products:
  - code: tmp_product
    name: Tmp
    product_type: metered
    product_category_code: usage
    billable_metric_code: tmp_metric
`
	files := catalogFiles()
	files["tmp.yml"] = extra
	dir := writeCatalogFiles(t, files)
	if _, _, err := execute(t, "", "v2", "apply", dir); err != nil {
		t.Fatal(err)
	}
	catalog.takeWrites()
	// Objects someone else made, and a pending rate added outside the folder.
	catalog.put("products", "someone_elses", map[string]any{"name": "Not ours", "product_type": "fixed"})
	catalog.putChild("rate_cards", "billing_volume_usd", "rates", "bv_2027_01", map[string]any{"status": "pending"})
	catalog.putChild("plans", "launch", "applied_rate_cards", "other_card", map[string]any{})

	if err := os.Remove(filepath.Join(dir, "tmp.yml")); err != nil {
		t.Fatal(err)
	}
	// The active rate is dropped from the file too: it must be kept.
	// The rates key stays, empty: the card's rates match the files.
	if err := os.WriteFile(filepath.Join(dir, "catalog", "rates.yml"), []byte(strings.SplitN(catalogRateCards, "    rates:", 2)[0]+"    rates: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	stdout, stderr, err := execute(t, "", "v2", "apply", dir)
	if err != nil {
		t.Fatalf("%v %s", err, stderr)
	}
	if writes := catalog.takeWrites(); len(writes) != 0 {
		t.Fatalf("apply without --prune wrote %v", writes)
	}
	if strings.Count(stdout, "skipped: pass --prune to delete") != 4 || !strings.Contains(stdout, "4 deletion(s) skipped") {
		t.Fatalf("plan without --prune:\n%s", stdout)
	}

	if _, _, err := execute(t, "", "v2", "apply", dir, "--prune"); err == nil || !strings.Contains(err.Error(), "confirmation required for prune") {
		t.Fatalf("unconfirmed prune: %v", err)
	}
	if writes := catalog.takeWrites(); len(writes) != 0 {
		t.Fatalf("unconfirmed prune wrote %v", writes)
	}

	if _, stderr, err := execute(t, "", "--confirm", "prune", "v2", "apply", dir, "--prune"); err != nil {
		t.Fatalf("%v %s", err, stderr)
	}
	// Pending rates go first, before any rate create could need their effective_from.
	want := []string{
		"DELETE /rate_cards/billing_volume_usd/rates/bv_2027_01",
		"DELETE /plans/launch/applied_rate_cards/other_card",
		"DELETE /products/tmp_product",
		"DELETE /billable_metrics/tmp_metric",
	}
	if got := catalog.takeWrites(); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("prune writes = %v, want %v", got, want)
	}
	if catalog.objects["products"]["someone_elses"] == nil || catalog.children["rate_cards/billing_volume_usd/rates"]["bv_2026_11"] == nil {
		t.Fatal("prune deleted an object the folder does not manage, or an active rate")
	}
}

// A plan has no delete route: dropping it releases it from the state.
func TestApplyReleasesDroppedPlan(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.server()
	files := catalogFiles()
	dir := writeCatalogFiles(t, files)
	if _, _, err := execute(t, "", "v2", "apply", dir); err != nil {
		t.Fatal(err)
	}
	catalog.takeWrites()
	if err := os.Remove(filepath.Join(dir, "plans.yml")); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, err := execute(t, "", "--confirm", "prune", "v2", "apply", dir, "--prune")
	if err != nil {
		t.Fatal(err)
	}
	if writes := catalog.takeWrites(); len(writes) != 0 {
		t.Fatalf("release wrote %v", writes)
	}
	if !strings.Contains(stdout, "the API cannot delete a plan") || !strings.Contains(stdout, "1 object(s) released") || !strings.Contains(stderr, "Nothing to apply.") {
		t.Fatalf("stdout=%s stderr=%s", stdout, stderr)
	}
	data, _ := os.ReadFile(filepath.Join(dir, ".lago-state", "org_1.json"))
	if strings.Contains(string(data), "launch") {
		t.Fatalf("released plan is still in the state: %s", data)
	}
}

// A failed write stops the apply, names what failed and how far it got, and the state
// keeps what was created so the rerun only does the rest.
func TestApplyStopsAtFirstFailureAndRecordsProgress(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.failOn = "POST /rate_cards"
	catalog.server()
	dir := writeCatalogFiles(t, catalogFiles())
	_, _, err := execute(t, "", "v2", "apply", dir)
	if err == nil || !strings.Contains(err.Error(), `create rate card "billing_volume_usd" failed after 3 applied change(s)`) {
		t.Fatalf("err = %v", err)
	}
	if got := catalog.takeWrites(); len(got) != 4 {
		t.Fatalf("writes = %v, want 3 creates and the failed one", got)
	}
	data, _ := os.ReadFile(filepath.Join(dir, ".lago-state", "org_1.json"))
	if !strings.Contains(string(data), `"billing_volume"`) || strings.Contains(string(data), "rate_cards") {
		t.Fatalf("state after failure = %s", data)
	}

	catalog.failOn = ""
	if _, _, err := execute(t, "", "v2", "apply", dir); err != nil {
		t.Fatal(err)
	}
	if got := catalog.takeWrites(); strings.Join(got, ",") != "POST /rate_cards,POST /plans,POST /plans/launch/applied_rate_cards" {
		t.Fatalf("rerun writes = %v", got)
	}
}

func TestApplyJSONOutputAndChildUpdates(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.server()
	dir := writeCatalogFiles(t, catalogFiles())
	if _, _, err := execute(t, "", "v2", "apply", dir); err != nil {
		t.Fatal(err)
	}
	catalog.takeWrites()
	plans := strings.Replace(catalogPlans, `units: "1"`, `units: "2"`, 1)
	rates := strings.Replace(catalogRateCards, "rate: 0.7", "rate: 0.6", 1) + `      - code: bv_2027_01
        effective_from: 2027-01-01T00:00:00Z
        rate_model: percentage
        rate_properties: {rate: "0.5"}
        billing_interval_unit: month
        billing_interval_count: 1
`
	for name, content := range map[string]string{"plans.yml": plans, filepath.Join("catalog", "rates.yml"): rates} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	stdout, _, err := execute(t, "", "--output", "json", "v2", "apply", dir)
	if err != nil {
		t.Fatal(err)
	}
	var plan struct {
		Changes []applyChange `json:"changes"`
	}
	if err := json.Unmarshal([]byte(stdout), &plan); err != nil {
		t.Fatalf("%v\n%s", err, stdout)
	}
	var summary []string
	for _, change := range plan.Changes {
		if change.Action != applyUnchanged {
			summary = append(summary, change.Action+" "+change.Kind+" "+change.Code+" "+strings.Join(change.Fields, "+"))
		}
	}
	want := "update rate bv_2026_11 rate_properties,create rate bv_2027_01 ,update applied rate card billing_volume_usd units"
	if strings.Join(summary, ",") != want {
		t.Fatalf("changes = %v, want %s", summary, want)
	}
	want = "PUT /rate_cards/billing_volume_usd/rates/bv_2026_11,POST /rate_cards/billing_volume_usd/rates,PUT /plans/launch/applied_rate_cards/billing_volume_usd"
	if got := catalog.takeWrites(); strings.Join(got, ",") != want {
		t.Fatalf("writes = %v", got)
	}
}

func TestApplyStateMustMatchOrganization(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.server()
	dir := writeCatalogFiles(t, map[string]string{"m.yml": catalogMetrics})
	statePath := filepath.Join(t.TempDir(), "state.json")
	for content, want := range map[string]string{
		`{"version":1,"organization_id":"org_2","managed":{}}`: "belongs to organization org_2",
		`{"version":9,"organization_id":"org_1"}`:              "state version 9",
		`not json`: "is not a valid apply state",
	} {
		if err := os.WriteFile(statePath, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, _, err := execute(t, "", "v2", "apply", dir, "--state", statePath); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("state %s: err = %v, want %q", content, err, want)
		}
	}
	if err := os.WriteFile(statePath, []byte(`{"version":1,"organization_id":"org_1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := execute(t, "", "v2", "apply", dir, "--state", statePath); err != nil {
		t.Fatal(err)
	}
}

func TestApplyAcceptsASingleFile(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.server()
	dir := writeCatalogFiles(t, map[string]string{"m.yml": catalogMetrics + "---\n# empty document\n"})
	// Without --state, the state goes next to the file.
	if _, _, err := execute(t, "", "v2", "apply", filepath.Join(dir, "m.yml")); err != nil {
		t.Fatal(err)
	}
	if got := catalog.takeWrites(); strings.Join(got, ",") != "POST /billable_metrics" {
		t.Fatalf("writes = %v", got)
	}
	// Its own state, not the folder's: the folder's other files are not dropped.
	if _, err := os.Stat(filepath.Join(dir, ".lago-state", "org_1.m.yml.json")); err != nil {
		t.Fatalf("state next to the file: %v", err)
	}
	entries, _ := os.ReadDir(filepath.Join(dir, ".lago-state"))
	if len(entries) != 1 {
		t.Fatalf("state folder holds %d entries, want only the state (no temporary or lock file left)", len(entries))
	}
	if _, _, err := execute(t, "", "v2", "apply", filepath.Join(dir, "missing")); err == nil {
		t.Fatal("a missing path was accepted")
	}
}

func TestApplyYAMLValues(t *testing.T) {
	dir := writeCatalogFiles(t, map[string]string{"m.yml": `
defaults: &defaults
  aggregation_type: count_agg
billable_metrics: []
`})
	if _, err := loadApplyDir(dir); err == nil || !strings.Contains(err.Error(), `unknown key "defaults"`) {
		t.Fatalf("err = %v", err)
	}
	dir = writeCatalogFiles(t, map[string]string{"m.yml": `
billable_metrics:
  - &metric
    code: a
    name: A
    recurring: true
    expression: null
    rounding_precision: 2
  - code: b
    name: B
    recurring: false
`})
	desired, err := loadApplyDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	fields := desired["billable_metrics"][0].fields
	if fields["recurring"] != true || fields["expression"] != nil || fields["rounding_precision"] != json.Number("2") {
		t.Fatalf("fields = %#v", fields)
	}
}

func TestApplyValuesEqual(t *testing.T) {
	cases := []struct {
		existing, desired any
		equal             bool
	}{
		{"0.70", json.Number("0.7"), true},
		{json.Number("1"), "1.0", true},
		{"2026-11-01T00:00:00.000000Z", "2026-11-01T01:00:00+01:00", true},
		{"2026-11-01T00:00:00Z", "2026-11-02T00:00:00Z", false},
		{map[string]any{"amount": "1", "pricing_group_keys": []any{}, "cap": nil}, map[string]any{"amount": json.Number("1")}, true},
		{map[string]any{"amount": "1", "free_units": "100"}, map[string]any{"amount": json.Number("1")}, false},
		{"2026-12-01T00:00:00.000000Z", "2026-12-01", true},
		{"2026-12-01T00:00:00.000000Z", "2026-12-02", false},
		{map[string]any{"amount": "1"}, map[string]any{"amount": "2"}, false},
		{"x", map[string]any{}, false},
		{[]any{"a"}, []any{"a"}, true},
		{[]any{"a"}, []any{"a", "b"}, false},
		{nil, nil, true},
		{"", nil, false},
		{"abc", json.Number("1"), false},
		{true, true, true},
		{"true", true, false},
		{"a", "a", true},
	}
	for _, tc := range cases {
		if got := applyValuesEqual(tc.existing, tc.desired); got != tc.equal {
			t.Errorf("applyValuesEqual(%#v, %#v) = %v, want %v", tc.existing, tc.desired, got, tc.equal)
		}
	}
}

// applyOnce runs a first apply of files and clears the writes it made.
func applyOnce(t *testing.T, catalog *fakeCatalog, files map[string]string) string {
	t.Helper()
	dir := writeCatalogFiles(t, files)
	if _, stderr, err := execute(t, "", "v2", "apply", dir); err != nil {
		t.Fatalf("first apply: %v\n%s", err, stderr)
	}
	catalog.takeWrites()
	return dir
}

func rewriteCatalogFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// The rates of a card are listed in one GET without pagination parameters, which
// lago-api refuses on that list.
func TestApplyListsRatesWithoutPagination(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.server()
	dir := applyOnce(t, catalog, catalogFiles())
	catalog.reads = nil
	if _, stderr, err := execute(t, "", "v2", "apply", dir); err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	found := false
	for _, read := range catalog.reads {
		if strings.HasPrefix(read, "GET /rate_cards/billing_volume_usd/rates?") {
			found = true
			if read != "GET /rate_cards/billing_volume_usd/rates?" {
				t.Fatalf("rates listed with %q", read)
			}
		}
	}
	if !found {
		t.Fatalf("rates never listed: %v", catalog.reads)
	}
}

// An unquoted YAML date and a time of day on an arrears card match what Lago stores,
// and an active rate never gets effective_from or another frozen field sent.
func TestApplyEffectiveFromMatchesLago(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.server()
	files := catalogFiles()
	files["catalog/rates.yml"] = strings.Replace(catalogRateCards, "2026-11-01T00:00:00Z", "2026-11-01", 1)
	dir := applyOnce(t, catalog, files)
	rate := catalog.children["rate_cards/billing_volume_usd/rates"]["bv_2026_11"]
	rate["effective_from"] = "2026-11-01T00:00:00.000000Z"
	rate["status"] = "active"
	if _, _, err := execute(t, "", "v2", "apply", dir); err != nil {
		t.Fatal(err)
	}
	if writes := catalog.takeWrites(); len(writes) != 0 {
		t.Fatalf("a date-only effective_from was resent: %v", writes)
	}

	// Arrears: Lago moved 10:30 to the start of the day.
	rewriteCatalogFile(t, dir, filepath.Join("catalog", "rates.yml"), strings.Replace(catalogRateCards, "2026-11-01T00:00:00Z", "2026-11-01T10:30:00Z", 1))
	if _, _, err := execute(t, "", "v2", "apply", dir); err != nil {
		t.Fatal(err)
	}
	if writes := catalog.takeWrites(); len(writes) != 0 {
		t.Fatalf("an arrears effective_from was resent: %v", writes)
	}

	// A real change to an active rate's effective_from is refused before any write.
	rewriteCatalogFile(t, dir, filepath.Join("catalog", "rates.yml"), strings.Replace(catalogRateCards, "2026-11-01T00:00:00Z", "2026-11-05", 1))
	_, _, err := execute(t, "", "v2", "apply", dir)
	if err == nil || !strings.Contains(err.Error(), `rate "bv_2026_11": effective_from cannot change because the rate is active`) {
		t.Fatalf("err = %v", err)
	}
	if writes := catalog.takeWrites(); len(writes) != 0 {
		t.Fatalf("refused plan wrote %v", writes)
	}
}

// Fields lago-api locks in the object's current state are refused in the plan.
func TestApplyRefusesLockedFields(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.server()
	dir := applyOnce(t, catalog, catalogFiles())

	cases := []struct {
		name, file, content, want string
	}{
		{"rate card with rates", filepath.Join("catalog", "rates.yml"), strings.Replace(catalogRateCards, "billing_timing: arrears", "billing_timing: advance", 1),
			`rate card "billing_volume_usd": billing_timing cannot change because the rate card has rates`},
		{"plan with applied rate cards", "plans.yml", strings.Replace(catalogPlans, "currency: USD", "currency: EUR", 1),
			`plan "launch": currency cannot change because the plan has applied rate cards`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rewriteCatalogFile(t, dir, tc.file, tc.content)
			defer func() {
				files := catalogFiles()
				rewriteCatalogFile(t, dir, tc.file, files[filepath.ToSlash(tc.file)])
			}()
			_, _, err := execute(t, "", "v2", "apply", dir)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
			if writes := catalog.takeWrites(); len(writes) != 0 {
				t.Fatalf("refused plan wrote %v", writes)
			}
		})
	}

	// A terminated rate takes no change at all.
	catalog.children["rate_cards/billing_volume_usd/rates"]["bv_2026_11"]["status"] = "terminated"
	rewriteCatalogFile(t, dir, filepath.Join("catalog", "rates.yml"), strings.Replace(catalogRateCards, "rate: 0.7", "rate: 0.6", 1))
	if _, _, err := execute(t, "", "v2", "apply", dir); err == nil || !strings.Contains(err.Error(), "because the rate is terminated") {
		t.Fatalf("err = %v", err)
	}

	// A metric a v1 plan charges keeps its aggregation fields.
	catalog.v1Plans = []any{map[string]any{"code": "legacy", "charges": []any{map[string]any{"billable_metric_code": "billing_volume"}}}}
	rewriteCatalogFile(t, dir, "metrics.yml", strings.Replace(catalogMetrics, "sum_agg", "max_agg", 1))
	if _, _, err := execute(t, "", "v2", "apply", dir); err == nil || !strings.Contains(err.Error(), `aggregation_type cannot change because it is charged by v1 plan(s) legacy`) {
		t.Fatalf("err = %v", err)
	}
	if writes := catalog.takeWrites(); len(writes) != 0 {
		t.Fatalf("refused plan wrote %v", writes)
	}
}

// tax_codes and metric filters are not in the lists: apply reads them with expands[]
// and compares them, in any order.
func TestApplyComparesTaxesAndFilters(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.server()
	metrics := catalogMetrics + "    filters:\n      - key: region\n        values: [us, eu]\n"
	plans := strings.Replace(catalogPlans, "currency: USD", "currency: USD\n    tax_codes: [vat, gst]", 1)
	files := catalogFiles()
	files["metrics.yml"], files["plans.yml"] = metrics, plans
	dir := applyOnce(t, catalog, files)
	// Lago answers them in its own order.
	catalog.objects["plans"]["launch"]["tax_codes"] = []any{"gst", "vat"}
	catalog.objects["billable_metrics"]["billing_volume"]["filters"] = []any{map[string]any{"key": "region", "values": []any{"eu", "us"}}}
	if _, _, err := execute(t, "", "v2", "apply", dir); err != nil {
		t.Fatal(err)
	}
	if writes := catalog.takeWrites(); len(writes) != 0 {
		t.Fatalf("unchanged taxes or filters were resent: %v", writes)
	}

	rewriteCatalogFile(t, dir, "plans.yml", strings.Replace(plans, "[vat, gst]", "[vat]", 1))
	rewriteCatalogFile(t, dir, "metrics.yml", strings.Replace(metrics, "[us, eu]", "[us, eu, apac]", 1))
	if _, _, err := execute(t, "", "v2", "apply", dir); err != nil {
		t.Fatal(err)
	}
	want := "PUT /billable_metrics/billing_volume,PUT /plans/launch"
	if got := catalog.takeWrites(); strings.Join(got, ",") != want {
		t.Fatalf("writes = %v, want %s", got, want)
	}
}

// Dropping a key from a declared map is a change.
func TestApplyDetectsRemovedMapKey(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.server()
	files := catalogFiles()
	files["catalog/rates.yml"] = strings.Replace(catalogRateCards, "rate: 0.7", "rate: 0.7\n          free_units_per_events: 10", 1)
	dir := applyOnce(t, catalog, files)
	rewriteCatalogFile(t, dir, filepath.Join("catalog", "rates.yml"), catalogRateCards)
	if _, _, err := execute(t, "", "v2", "apply", dir); err != nil {
		t.Fatal(err)
	}
	if got := catalog.takeWrites(); strings.Join(got, ",") != "PUT /rate_cards/billing_volume_usd/rates/bv_2026_11" {
		t.Fatalf("writes = %v", got)
	}
}

// A pending rate replaced by a new code on the same effective_from is deleted before
// the create under --prune, and refused without it.
func TestApplyReplacesPendingRateOnSameDate(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.server()
	dir := applyOnce(t, catalog, catalogFiles())
	catalog.children["rate_cards/billing_volume_usd/rates"]["bv_2026_11"]["status"] = "pending"
	rewriteCatalogFile(t, dir, filepath.Join("catalog", "rates.yml"), strings.Replace(catalogRateCards, "code: bv_2026_11", "code: bv_2026_11_v2", 1))

	_, _, err := execute(t, "", "v2", "apply", dir)
	var appErr *apperr.Error
	if !errors.As(err, &appErr) || !strings.Contains(appErr.Message, `rates "bv_2026_11" and "bv_2026_11_v2" both start at`) || !strings.Contains(appErr.Suggestion, "Pass --prune") {
		t.Fatalf("err = %#v", err)
	}
	if _, stderr, err := execute(t, "", "--confirm", "prune", "v2", "apply", dir, "--prune"); err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	want := "DELETE /rate_cards/billing_volume_usd/rates/bv_2026_11,POST /rate_cards/billing_volume_usd/rates"
	if got := catalog.takeWrites(); strings.Join(got, ",") != want {
		t.Fatalf("writes = %v, want %s", got, want)
	}
}

// --prune refuses a delete that lago-api would cascade to objects this run keeps, or
// that a plan still blocks, before any write.
func TestApplyPruneRefusesCascades(t *testing.T) {
	cases := []struct {
		name   string
		drop   []string // files removed before the prune
		setup  func(*fakeCatalog)
		edit   map[string]string
		wanted string
	}{
		{
			name: "category of a product someone else owns",
			drop: []string{"catalog/products.yaml", "catalog/rates.yml", "plans.yml"},
			setup: func(c *fakeCatalog) {
				c.put("products", "theirs", map[string]any{"name": "Theirs", "product_category_code": "usage"})
			},
			wanted: `product category "usage" would also delete product(s) theirs`,
		},
		{
			name: "product with filters",
			drop: []string{"catalog/products.yaml", "catalog/rates.yml", "plans.yml"},
			setup: func(c *fakeCatalog) {
				c.children["products/billing_volume/filters"] = map[string]map[string]any{"eu": {"code": "eu"}}
			},
			wanted: `product "billing_volume" would also delete its 1 product filter(s)`,
		},
		{
			name: "metric charged by a v1 plan",
			drop: []string{"metrics.yml", "catalog/products.yaml", "catalog/rates.yml", "plans.yml"},
			setup: func(c *fakeCatalog) {
				c.v1Plans = []any{map[string]any{"code": "legacy", "charges": []any{map[string]any{"billable_metric_code": "billing_volume"}}}}
			},
			wanted: `billable metric "billing_volume" would also discard the charges of v1 plan(s) legacy`,
		},
		{
			name:   "rate card of a released plan",
			drop:   []string{"catalog/rates.yml", "plans.yml"},
			wanted: `rate card "billing_volume_usd" is still applied by plan(s) launch`,
		},
		{
			name:   "rate card a declared plan still applies",
			drop:   []string{"catalog/rates.yml"},
			wanted: `rate card "billing_volume_usd" is still applied by plan(s) launch`,
		},
		{
			name: "product a kept rate card uses",
			edit: map[string]string{
				"catalog/products.yaml": "product_categories:\n  - code: usage\n    name: Usage\n",
			},
			wanted: `product "billing_volume" would also delete rate card(s) billing_volume_usd`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			catalog := newFakeCatalog(t)
			catalog.server()
			dir := applyOnce(t, catalog, catalogFiles())
			if tc.setup != nil {
				tc.setup(catalog)
			}
			for _, name := range tc.drop {
				if err := os.Remove(filepath.Join(dir, name)); err != nil {
					t.Fatal(err)
				}
			}
			for name, content := range tc.edit {
				rewriteCatalogFile(t, dir, name, content)
			}
			if len(tc.drop) == 4 {
				rewriteCatalogFile(t, dir, "keep.yml", "product_categories: []\n")
			}
			_, _, err := execute(t, "", "--confirm", "prune", "v2", "apply", dir, "--prune")
			if err == nil || !strings.Contains(err.Error(), tc.wanted) || !strings.Contains(err.Error(), "nothing was changed") {
				t.Fatalf("err = %v, want %q", err, tc.wanted)
			}
			if writes := catalog.takeWrites(); len(writes) != 0 {
				t.Fatalf("refused prune wrote %v", writes)
			}
		})
	}

	// Dropping the plan's applied rate card with the rate card, and the product with
	// it, is allowed: the applied rate card goes first.
	catalog := newFakeCatalog(t)
	catalog.server()
	dir := applyOnce(t, catalog, catalogFiles())
	rewriteCatalogFile(t, dir, "plans.yml", "plans:\n  - code: launch\n    name: Launch\n    currency: USD\n    applied_rate_cards: []\n")
	rewriteCatalogFile(t, dir, filepath.Join("catalog", "products.yaml"), "product_categories:\n  - code: usage\n    name: Usage\n")
	if err := os.Remove(filepath.Join(dir, "catalog", "rates.yml")); err != nil {
		t.Fatal(err)
	}
	if _, stderr, err := execute(t, "", "--confirm", "prune", "v2", "apply", dir, "--prune"); err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	want := "DELETE /plans/launch/applied_rate_cards/billing_volume_usd,DELETE /rate_cards/billing_volume_usd,DELETE /products/billing_volume"
	if got := catalog.takeWrites(); strings.Join(got, ",") != want {
		t.Fatalf("writes = %v, want %s", got, want)
	}
}

// An object deleted outside apply and recreated under the same code by someone else is
// not the managed one: it is released, never pruned.
func TestApplyPruneChecksLagoID(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.server()
	files := map[string]string{"metrics.yml": catalogMetrics}
	dir := applyOnce(t, catalog, files)
	catalog.put("billable_metrics", "billing_volume", map[string]any{"lago_id": "someone-elses", "name": "Theirs"})
	if err := os.Remove(filepath.Join(dir, "metrics.yml")); err != nil {
		t.Fatal(err)
	}
	rewriteCatalogFile(t, dir, "empty.yml", "billable_metrics: []\n")
	stdout, _, err := execute(t, "", "--confirm", "prune", "v2", "apply", dir, "--prune")
	if err != nil {
		t.Fatal(err)
	}
	if writes := catalog.takeWrites(); len(writes) != 0 {
		t.Fatalf("pruned someone else's object: %v", writes)
	}
	if !strings.Contains(stdout, "replaced outside apply") {
		t.Fatalf("plan:\n%s", stdout)
	}
	data, _ := os.ReadFile(filepath.Join(dir, ".lago-state", "org_1.json"))
	if strings.Contains(string(data), "billing_volume") {
		t.Fatalf("replaced object still managed: %s", data)
	}
}

// Timestamps without a zone are UTC, as lago-api reads them; a value that is not a
// timestamp is refused when the files load.
func TestApplyTimestampsWithoutZone(t *testing.T) {
	for _, declared := range []string{"2026-11-01T00:00:00", "2026-11-01 00:00:00", `"2026-11-01 00:00:00.000000"`} {
		if !applyValuesEqual("2026-11-01T00:00:00.000000Z", strings.Trim(declared, `"`)) {
			t.Errorf("%s does not match Lago's value", declared)
		}
	}
	catalog := newFakeCatalog(t)
	catalog.server()
	files := catalogFiles()
	files["catalog/rates.yml"] = strings.Replace(catalogRateCards, "2026-11-01T00:00:00Z", "2026-11-01 00:00:00", 1)
	dir := applyOnce(t, catalog, files)
	rate := catalog.children["rate_cards/billing_volume_usd/rates"]["bv_2026_11"]
	rate["effective_from"], rate["status"] = "2026-11-01T00:00:00.000000Z", "active"
	if _, _, err := execute(t, "", "v2", "apply", dir); err != nil {
		t.Fatal(err)
	}
	if writes := catalog.takeWrites(); len(writes) != 0 {
		t.Fatalf("a zone-less effective_from was resent: %v", writes)
	}
	rewriteCatalogFile(t, dir, filepath.Join("catalog", "rates.yml"), strings.Replace(catalogRateCards, "2026-11-01T00:00:00Z", "next monday", 1))
	if _, _, err := execute(t, "", "v2", "apply", dir); err == nil || !strings.Contains(err.Error(), `effective_from "next monday" is not a timestamp`) {
		t.Fatalf("err = %v", err)
	}
}

// A declared null tax_codes or filters is left alone, as lago-api leaves it.
func TestApplyNullTaxCodesConverges(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.server()
	files := catalogFiles()
	files["plans.yml"] = strings.Replace(catalogPlans, "currency: USD", "currency: USD\n    tax_codes:", 1)
	files["metrics.yml"] = catalogMetrics + "    filters: null\n"
	dir := applyOnce(t, catalog, files)
	if _, _, err := execute(t, "", "v2", "apply", dir); err != nil {
		t.Fatal(err)
	}
	if writes := catalog.takeWrites(); len(writes) != 0 {
		t.Fatalf("a null tax_codes or filters never converges: %v", writes)
	}
}

// The applied rate cards of a plan with a live contract are locked: a change to them is
// refused before any write. A canceled contract does not lock the plan.
func TestApplyRefusesAppliedRateCardChangesOnContractedPlan(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.server()
	dir := applyOnce(t, catalog, catalogFiles())
	catalog.objects["contracts"]["acme-1"] = map[string]any{"external_id": "acme-1", "plan_code": "launch", "status": "active"}
	catalog.objects["contracts"]["old-1"] = map[string]any{"external_id": "old-1", "plan_code": "launch", "status": "canceled"}
	rewriteCatalogFile(t, dir, "plans.yml", strings.Replace(catalogPlans, `units: "1"`, `units: "2"`, 1))
	_, _, err := execute(t, "", "v2", "apply", dir)
	if err == nil || !strings.Contains(err.Error(), `plan "launch": its applied rate cards cannot change while contract(s) acme-1 use it`) {
		t.Fatalf("err = %v", err)
	}
	if writes := catalog.takeWrites(); len(writes) != 0 {
		t.Fatalf("refused plan wrote %v", writes)
	}
	catalog.objects["contracts"]["acme-1"]["status"] = "canceled"
	if _, _, err := execute(t, "", "v2", "apply", dir); err != nil {
		t.Fatal(err)
	}
	if got := catalog.takeWrites(); strings.Join(got, ",") != "PUT /plans/launch/applied_rate_cards/billing_volume_usd" {
		t.Fatalf("writes = %v", got)
	}
}

// A declared object without its children key keeps its children, even under --prune.
func TestApplyKeepsChildrenWhenKeyNotDeclared(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.server()
	dir := applyOnce(t, catalog, catalogFiles())
	catalog.putChild("rate_cards", "billing_volume_usd", "rates", "bv_2027_01", map[string]any{"status": "pending", "effective_from": "2027-01-01T00:00:00Z"})
	rewriteCatalogFile(t, dir, "plans.yml", "plans:\n  - code: launch\n    name: Launch v2\n    currency: USD\n")
	rewriteCatalogFile(t, dir, filepath.Join("catalog", "rates.yml"), strings.SplitN(catalogRateCards, "    rates:", 2)[0])
	if _, stderr, err := execute(t, "", "--confirm", "prune", "v2", "apply", dir, "--prune"); err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	if got := catalog.takeWrites(); strings.Join(got, ",") != "PUT /plans/launch" {
		t.Fatalf("writes = %v, want only the rename", got)
	}
}

// The rate dates of a card are checked as they will be after the run.
func TestApplyChecksRateDates(t *testing.T) {
	newRate := func(code, start string) string {
		return "      - code: " + code + "\n        effective_from: " + start + "\n        rate_model: percentage\n        rate_properties: {rate: \"0.5\"}\n        billing_interval_unit: month\n        billing_interval_count: 1\n"
	}
	t.Run("two new rates on one date, new card", func(t *testing.T) {
		catalog := newFakeCatalog(t)
		catalog.server()
		files := catalogFiles()
		files["catalog/rates.yml"] = catalogRateCards + newRate("bv_dup", "2026-11-01T08:00:00Z")
		dir := writeCatalogFiles(t, files)
		// Arrears: 08:00 moves to the start of the day, onto bv_2026_11.
		_, _, err := execute(t, "", "v2", "apply", dir)
		if err == nil || !strings.Contains(err.Error(), `rates "bv_2026_11" and "bv_dup" both start at 2026-11-01T00:00:00Z`) {
			t.Fatalf("err = %v", err)
		}
		if writes := catalog.takeWrites(); len(writes) != 0 {
			t.Fatalf("refused plan wrote %v", writes)
		}
	})

	catalog := newFakeCatalog(t)
	catalog.server()
	dir := applyOnce(t, catalog, catalogFiles())
	rates := catalog.children["rate_cards/billing_volume_usd/rates"]
	rates["bv_2026_11"]["status"] = "pending"

	t.Run("move a pending rate off a date and add one on it", func(t *testing.T) {
		moved := strings.Replace(catalogRateCards, "2026-11-01T00:00:00Z", "2026-12-01T00:00:00Z", 1) + newRate("bv_new", "2026-11-01T00:00:00Z")
		rewriteCatalogFile(t, dir, filepath.Join("catalog", "rates.yml"), moved)
		if _, stderr, err := execute(t, "", "v2", "apply", dir); err != nil {
			t.Fatalf("%v\n%s", err, stderr)
		}
		want := "PUT /rate_cards/billing_volume_usd/rates/bv_2026_11,POST /rate_cards/billing_volume_usd/rates"
		if got := catalog.takeWrites(); strings.Join(got, ",") != want {
			t.Fatalf("writes = %v, want the update before the create", got)
		}
	})

	t.Run("an update onto a taken date", func(t *testing.T) {
		onto := strings.Replace(catalogRateCards, "2026-11-01T00:00:00Z", "2026-12-01T00:00:00Z", 1) + newRate("bv_new", "2026-12-01T00:00:00Z")
		rewriteCatalogFile(t, dir, filepath.Join("catalog", "rates.yml"), onto)
		_, _, err := execute(t, "", "v2", "apply", dir)
		if err == nil || !strings.Contains(err.Error(), "both start at 2026-12-01T00:00:00Z") {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("before today", func(t *testing.T) {
		rates["bv_2026_11"]["status"] = "active"
		rates["bv_2026_11"]["effective_from"] = "2026-10-01T00:00:00Z"
		base := strings.Replace(catalogRateCards, "2026-11-01T00:00:00Z", "2026-10-01T00:00:00Z", 1)
		for start, want := range map[string]string{
			"2026-09-01T00:00:00Z": "is before today",
			"2026-10-15T00:00:00Z": "", // today in UTC: lago-api decides with the organization's timezone
		} {
			rewriteCatalogFile(t, dir, filepath.Join("catalog", "rates.yml"), base+newRate("bv_new", start))
			_, _, err := execute(t, "", "--dry-run", "v2", "apply", dir)
			if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
				t.Fatalf("%s: err = %v, want %q", start, err, want)
			}
		}
	})

	t.Run("not after the rate in effect, advance card", func(t *testing.T) {
		catalog := newFakeCatalog(t)
		catalog.server()
		advance := strings.Replace(catalogRateCards, "billing_timing: arrears", "billing_timing: advance", 1)
		files := catalogFiles()
		files["catalog/rates.yml"] = advance
		dir := applyOnce(t, catalog, files)
		rate := catalog.children["rate_cards/billing_volume_usd/rates"]["bv_2026_11"]
		rate["status"], rate["effective_from"] = "active", "2026-10-15T06:00:00Z"
		current := strings.Replace(advance, "2026-11-01T00:00:00Z", "2026-10-15T06:00:00Z", 1)
		rewriteCatalogFile(t, dir, filepath.Join("catalog", "rates.yml"), current+newRate("bv_new", "2026-10-15T03:00:00Z"))
		_, _, err := execute(t, "", "--dry-run", "v2", "apply", dir)
		if err == nil || !strings.Contains(err.Error(), `rate "bv_new" of rate card "billing_volume_usd": effective_from 2026-10-15T03:00:00Z is not after the rate in effect since 2026-10-15T06:00:00Z`) {
			t.Fatalf("err = %v", err)
		}
		rewriteCatalogFile(t, dir, filepath.Join("catalog", "rates.yml"), current+newRate("bv_new", "2026-10-15T18:00:00Z"))
		if _, _, err := execute(t, "", "--dry-run", "v2", "apply", dir); err != nil {
			t.Fatalf("a rate after the one in effect: %v", err)
		}
	})
}

// A run holds a lock on its state; a second one is refused while it exists.
func TestApplyLocksTheState(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.server()
	dir := writeCatalogFiles(t, map[string]string{"m.yml": catalogMetrics})
	lock := filepath.Join(dir, ".lago-state", "org_1.json.lock")
	if err := os.MkdirAll(filepath.Dir(lock), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(lock, []byte("1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := execute(t, "", "v2", "apply", dir); err == nil || !strings.Contains(err.Error(), "another apply is running") {
		t.Fatalf("err = %v", err)
	}
	if _, _, err := execute(t, "", "--dry-run", "v2", "apply", dir); err != nil {
		t.Fatalf("a dry run does not need the lock: %v", err)
	}
	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	if _, _, err := execute(t, "", "v2", "apply", dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(lock); !os.IsNotExist(err) {
		t.Fatalf("lock left behind: %v", err)
	}
}

const catalogWalletPlan = catalogPlans + `    wallets:
      - code: free_credits
        name: "Free credits: billing volume"
        currency: USD
        tax_application: tax_on_purchase
        scope:
          - type: contract
            product_code: billing_volume
        credit_allocations:
          - code: welcome_grant
            trigger: billing_cycle
            product_code: billing_volume
            billing_cycles: 1
            credit_amount: "50.00"
            priority: 50
`

func walletFiles() map[string]string {
	files := catalogFiles()
	files["plans.yml"] = catalogWalletPlan
	return files
}

const (
	walletPath     = "plans/launch/wallets/free_credits"
	allocationsKey = walletPath + "/credit_allocations"
)

// A wallet is created after the rate cards of its plan, with its credit allocations in
// the same request, and a second apply finds nothing to do on what lago-api answers.
func TestApplyCreatesPlanWalletsThenConverges(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.server()
	dir := writeCatalogFiles(t, walletFiles())
	stdout, stderr, err := execute(t, "", "v2", "apply", dir)
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	writes := catalog.takeWrites()
	if got := strings.Join(writes[len(writes)-3:], ","); got != "POST /plans,POST /plans/launch/applied_rate_cards,POST /plans/launch/wallets" {
		t.Fatalf("writes = %v", writes)
	}
	if !strings.Contains(stdout, "with 1 credit allocation(s)") {
		t.Fatalf("plan output:\n%s", stdout)
	}
	wallet := catalog.bodies["POST /plans/launch/wallets"]["plan_wallet"].(map[string]any)
	allocation := wallet["credit_allocations"].([]any)[0].(map[string]any)
	if wallet["tax_application"] != "tax_on_purchase" || allocation["credit_amount"] != "50.00" || fmt.Sprint(allocation["billing_cycles"]) != "1" {
		t.Fatalf("wallet body = %v", wallet)
	}

	stored := catalog.children["plans/launch/wallets"]["free_credits"]
	stored["plan_code"], stored["priority"], stored["invoice_display_name"] = "launch", 50, nil
	stored["scope"] = []any{map[string]any{"type": "contract", "product_code": "billing_volume", "with_product_filters": false}}
	saved := catalog.children[allocationsKey]["welcome_grant"]
	saved["credit_amount"], saved["threshold_credits"], saved["product_filter_code"] = "50.0", nil, nil
	if _, stderr, err = execute(t, "", "v2", "apply", dir); err != nil {
		t.Fatal(err)
	}
	if writes := catalog.takeWrites(); len(writes) != 0 || !strings.Contains(stderr, "Nothing to apply.") {
		t.Fatalf("second apply wrote %v, stderr %s", writes, stderr)
	}
}

// Wallets and credit allocations are updated in place with the changed fields only; the
// fields Lago freezes on a credit allocation are refused before any write.
func TestApplyUpdatesPlanWallets(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.server()
	dir := applyOnce(t, catalog, walletFiles())
	changed := strings.NewReplacer(`"50.00"`, `"60.00"`, "tax_on_purchase", "tax_on_consumption").Replace(catalogWalletPlan)
	rewriteCatalogFile(t, dir, "plans.yml", changed)
	stdout, stderr, err := execute(t, "", "v2", "apply", dir)
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	if got := strings.Join(catalog.takeWrites(), ","); got != "PUT /"+walletPath+",PUT /"+allocationsKey+"/welcome_grant" {
		t.Fatalf("writes = %v", got)
	}
	if got := fmt.Sprint(catalog.bodies["PUT /"+walletPath]); got != "map[plan_wallet:map[tax_application:tax_on_consumption]]" {
		t.Fatalf("wallet body = %v", got)
	}
	if got := fmt.Sprint(catalog.bodies["PUT /"+allocationsKey+"/welcome_grant"]); got != "map[credit_allocation:map[credit_amount:60.00]]" {
		t.Fatalf("credit allocation body = %v", got)
	}
	if !strings.Contains(stdout, "launch/free_credits") {
		t.Fatalf("the plan does not show the wallet of a credit allocation:\n%s", stdout)
	}

	catalog.children[allocationsKey]["welcome_grant"]["trigger"] = "ongoing_balance"
	_, _, err = execute(t, "", "v2", "apply", dir)
	if err == nil || !strings.Contains(err.Error(), `credit allocation "welcome_grant": trigger cannot change in place`) {
		t.Fatalf("err = %v", err)
	}
	if writes := catalog.takeWrites(); len(writes) != 0 {
		t.Fatalf("refused plan wrote %v", writes)
	}
}

// The taxes and metadata of a wallet are not in the list: they are read on the wallet.
func TestApplyComparesWalletTaxesAndMetadata(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.server()
	files := walletFiles()
	files["plans.yml"] += "        tax_codes: [vat]\n        metadata: {team: billing}\n"
	dir := applyOnce(t, catalog, files)
	if _, _, err := execute(t, "", "v2", "apply", dir); err != nil {
		t.Fatal(err)
	}
	if writes := catalog.takeWrites(); len(writes) != 0 {
		t.Fatalf("unchanged wallet wrote %v", writes)
	}
	stored := catalog.children["plans/launch/wallets"]["free_credits"]
	stored["tax_codes"], stored["metadata"] = []any{}, nil
	if _, _, err := execute(t, "", "v2", "apply", dir); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(catalog.bodies["PUT /"+walletPath]); got != "map[plan_wallet:map[metadata:map[team:billing] tax_codes:[vat]]]" {
		t.Fatalf("body = %v", got)
	}
}

// --prune deletes the wallets and credit allocations a declared list dropped, before the
// applied rate cards they depend on. Without the key, or without --prune, they stay.
func TestApplyPrunesPlanWallets(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.server()
	dir := applyOnce(t, catalog, walletFiles())
	catalog.putChild(walletPath[:len("plans/launch/wallets")], "free_credits", "credit_allocations", "extra", map[string]any{"trigger": "billing_cycle", "product_code": "billing_volume"})
	prune := func() string {
		t.Helper()
		if _, stderr, err := execute(t, "", "--confirm", "prune", "v2", "apply", dir, "--prune"); err != nil {
			t.Fatalf("%v\n%s", err, stderr)
		}
		return strings.Join(catalog.takeWrites(), ",")
	}
	if _, _, err := execute(t, "", "v2", "apply", dir); err != nil {
		t.Fatal(err)
	}
	if writes := catalog.takeWrites(); len(writes) != 0 {
		t.Fatalf("wrote %v without --prune", writes)
	}
	if got := prune(); got != "DELETE /"+allocationsKey+"/extra" {
		t.Fatalf("writes = %v", got)
	}
	rewriteCatalogFile(t, dir, "plans.yml", catalogPlans)
	if got := prune(); got != "" {
		t.Fatalf("a plan without the wallets key wrote %v", got)
	}
	rewriteCatalogFile(t, dir, "plans.yml", "plans:\n  - code: launch\n    name: Launch\n    currency: USD\n    applied_rate_cards: []\n    wallets: []\n")
	if got := prune(); got != "DELETE /"+walletPath+",DELETE /plans/launch/applied_rate_cards/billing_volume_usd" {
		t.Fatalf("writes = %v", got)
	}
}

// A wallet holds one ongoing_balance credit allocation: a second one is refused in the
// plan, and --prune deletes the replaced one first.
func TestApplyReplacesOngoingBalanceAllocation(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.server()
	ongoing := func(code string) string {
		return strings.SplitN(catalogWalletPlan, "          - code: welcome_grant", 2)[0] +
			"          - code: " + code + "\n            trigger: ongoing_balance\n            credit_amount: \"10\"\n            threshold_credits: \"1\"\n            purchase_amount_cents: 1000\n            invoice_requires_successful_payment: true\n            priority: 50\n"
	}
	files := walletFiles()
	files["plans.yml"] = ongoing("old")
	dir := applyOnce(t, catalog, files)
	rewriteCatalogFile(t, dir, "plans.yml", ongoing("new"))
	_, _, err := execute(t, "", "v2", "apply", dir)
	if err == nil || !strings.Contains(err.Error(), "2 ongoing_balance credit allocations, Lago accepts one") {
		t.Fatalf("err = %v", err)
	}
	if _, stderr, err := execute(t, "", "--confirm", "prune", "v2", "apply", dir, "--prune"); err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	if got := strings.Join(catalog.takeWrites(), ","); got != "DELETE /"+allocationsKey+"/old,POST /"+allocationsKey {
		t.Fatalf("writes = %v", got)
	}
}

func TestApplyRefusesInvalidPlanWallets(t *testing.T) {
	for name, test := range map[string]struct{ old, new, want string }{
		"unknown wallet field":      {"tax_application:", "tax_aplication:", `unknown field "tax_aplication"`},
		"unknown allocation field":  {"billing_cycles:", "cycles:", `unknown field "cycles"`},
		"wallet currency":           {"volume\"\n        currency: USD", "volume\"\n        currency: EUR", "currency EUR is not the currency of the plan, USD"},
		"unknown scope product":     {"type: contract\n            product_code: billing_volume", "type: contract\n            product_code: nope", `scope product_code "nope" is neither declared nor in Lago`},
		"unknown granting product":  {"billing_cycle\n            product_code: billing_volume", "billing_cycle\n            product_code: nope", `product_code "nope" is neither declared nor in Lago`},
		"unpriced granting product": {"      - rate_card_code: billing_volume_usd\n        units: \"1\"\n", "      []\n", `follows the billing cycles of product "billing_volume", which no rate card of the plan prices`},
	} {
		t.Run(name, func(t *testing.T) {
			catalog := newFakeCatalog(t)
			catalog.server()
			files := walletFiles()
			files["plans.yml"] = strings.Replace(catalogWalletPlan, test.old, test.new, 1)
			if files["plans.yml"] == catalogWalletPlan {
				t.Fatal("the case changes nothing")
			}
			_, _, err := execute(t, "", "v2", "apply", writeCatalogFiles(t, files))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v, want %q", err, test.want)
			}
			if writes := catalog.takeWrites(); len(writes) != 0 {
				t.Fatalf("refused plan wrote %v", writes)
			}
		})
	}
}

// Without the catalog_wallets flag a folder with wallets stops before any write, even
// when the plan does not exist yet; a folder without wallets does not read them.
func TestApplyPlanWalletsNeedTheFeatureFlag(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.walletsOff = true
	catalog.server()
	_, _, err := execute(t, "", "v2", "apply", writeCatalogFiles(t, walletFiles()))
	var appErr *apperr.Error
	if !errors.As(err, &appErr) || !strings.Contains(appErr.Suggestion, "catalog_wallets") {
		t.Fatalf("err = %v", err)
	}
	if writes := catalog.takeWrites(); len(writes) != 0 {
		t.Fatalf("wrote %v", writes)
	}
	dir := applyOnce(t, catalog, catalogFiles())
	if _, _, err := execute(t, "", "v2", "apply", dir); err != nil {
		t.Fatal(err)
	}
}

func TestApplyScopeTargets(t *testing.T) {
	entry := func(fields map[string]any) any { return fields }
	for name, test := range map[string]struct {
		lago, declared []any
		equal          bool
	}{
		"default with_product_filters": {[]any{entry(map[string]any{"product_code": "a", "with_product_filters": false})}, []any{entry(map[string]any{"product_code": "a"})}, true},
		"with_product_filters differs": {[]any{entry(map[string]any{"product_code": "a", "with_product_filters": false})}, []any{entry(map[string]any{"product_code": "a", "with_product_filters": true})}, false},
		"grouped filters in any order": {[]any{entry(map[string]any{"product_code": "a", "product_filter_codes": []any{"x", "y"}})}, []any{entry(map[string]any{"product_code": "a", "product_filter_codes": []any{"y"}}), entry(map[string]any{"product_code": "a", "product_filter_codes": []any{"x"}})}, true},
		"fee types":                    {[]any{entry(map[string]any{"fee_types": []any{"fixed", "metered"}})}, []any{entry(map[string]any{"fee_types": []any{"metered"}})}, false},
		"emptied scope":                {[]any{entry(map[string]any{"product_code": "a"})}, []any{}, false},
	} {
		if got := applyValuesEqual(applyComparable("scope", test.lago), applyComparable("scope", test.declared)); got != test.equal {
			t.Errorf("%s: equal = %v", name, got)
		}
	}
}

// An applied rate card that is in Lago but not in the files prices its product only when
// it has a rate, so its rates are read.
func TestApplyWalletPricedByUndeclaredRateCard(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.server()
	dir := applyOnce(t, catalog, catalogFiles())
	rewriteCatalogFile(t, dir, "plans.yml", catalogWalletPlan)
	rewriteCatalogFile(t, dir, filepath.Join("catalog", "rates.yml"), "")
	ratesKey := "rate_cards/billing_volume_usd/rates"
	rates := catalog.children[ratesKey]
	catalog.children[ratesKey] = map[string]map[string]any{}
	_, _, err := execute(t, "", "v2", "apply", dir)
	if err == nil || !strings.Contains(err.Error(), "which no rate card of the plan prices") {
		t.Fatalf("err = %v", err)
	}
	if writes := catalog.takeWrites(); len(writes) != 0 {
		t.Fatalf("refused plan wrote %v", writes)
	}
	catalog.children[ratesKey] = rates
	if _, stderr, err := execute(t, "", "v2", "apply", dir); err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	if got := strings.Join(catalog.takeWrites(), ","); got != "POST /plans/launch/wallets" {
		t.Fatalf("writes = %v", got)
	}
}

// A pending rate that --prune deletes in the same run prices nothing.
func TestApplyWalletNotPricedByPrunedRate(t *testing.T) {
	catalog := newFakeCatalog(t)
	catalog.server()
	dir := applyOnce(t, catalog, catalogFiles())
	catalog.children["rate_cards/billing_volume_usd/rates"]["bv_2026_11"]["status"] = "pending"
	rewriteCatalogFile(t, dir, "plans.yml", catalogWalletPlan)
	rewriteCatalogFile(t, dir, filepath.Join("catalog", "rates.yml"), strings.SplitN(catalogRateCards, "    rates:", 2)[0]+"    rates: []\n")
	_, _, err := execute(t, "", "--confirm", "prune", "v2", "apply", dir, "--prune")
	if err == nil || !strings.Contains(err.Error(), "which no rate card of the plan prices") {
		t.Fatalf("err = %v", err)
	}
	if writes := catalog.takeWrites(); len(writes) != 0 {
		t.Fatalf("refused plan wrote %v", writes)
	}
}
