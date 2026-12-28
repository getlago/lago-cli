package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/getlago/lago-cli/internal/apperr"
	"github.com/getlago/lago-cli/internal/output"
	"github.com/getlago/lago-cli/internal/transport"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

// `lago v2 apply DIR` reconciles the product catalog of one organization with a folder
// of YAML files: billable metrics, product categories, products, rate cards with their
// rates, and plans with their applied rate cards and wallets. Every object is identified
// by its code. See DECISIONS.md, "lago v2 apply".

// applyKind describes one top-level catalog collection. The field lists mirror the
// strong parameters of the lago-api v2 controllers, not the OpenAPI document: the
// document leaves `description` out of several update bodies that the API accepts.
type applyKind struct {
	key     string // YAML key, list response key and state key
	label   string // human name used in the plan and in errors
	wrapper string // request and response envelope
	path    string
	// createFields are the fields a file may declare. updateFields are the ones the API
	// lets apply change in place; a difference on any other field is refused.
	createFields []string
	updateFields []string
	// deletable is false when the API has no DELETE route for the kind.
	deletable bool
	// children are the nested collections reconciled with each object. They are written
	// in this order and deleted in reverse.
	children []*applyChildKind
}

// applyChildKind is a collection that lives under one parent object: the rates of a
// rate card, the applied rate cards and wallets of a plan, the credit allocations of a
// wallet.
type applyChildKind struct {
	key          string // YAML key inside the parent
	listKey      string // list response key, when it is not key
	label        string
	wrapper      string
	segment      string // path segment under the parent
	identity     string // field that identifies the child within its parent
	createFields []string
	updateFields []string
	// nullIgnored are the fields a declared null leaves undeclared, as applyNullIgnored.
	nullIgnored []string
	// expands maps the fields the list leaves out to the expands[] name that returns them.
	expands map[string]string
	// onlyWhenDeclared skips reading the collection of a parent that does not declare it.
	onlyWhenDeclared bool
	// deleteFirst runs the --prune deletes before the writes, for a collection where the
	// API refuses the replacement while the replaced child exists.
	deleteFirst bool
	// children are the collections under each child.
	children []*applyChildKind
	// sentWithParent is true when the children are part of the parent's create body,
	// as rates are part of POST /rate_cards.
	sentWithParent bool
	// deletable reports whether an existing, undeclared child may be deleted. Rates are
	// an append-only timeline: only a pending rate can go; active and terminated rates
	// are history and are left alone.
	deletable func(existing map[string]any) bool
	// paginated is false for a list the API returns whole and refuses to page.
	paginated bool
}

var (
	applyRates = &applyChildKind{
		key: "rates", label: "rate", wrapper: "rate", segment: "rates", identity: "code",
		createFields:   []string{"code", "effective_from", "rate_model", "rate_properties", "min_amount_cents", "billing_interval_count", "billing_interval_unit", "applied_pricing_unit_conversion_rate"},
		updateFields:   []string{"effective_from", "rate_model", "rate_properties", "min_amount_cents", "billing_interval_count", "billing_interval_unit", "applied_pricing_unit_conversion_rate"},
		sentWithParent: true,
		// lago-api refuses a second rate on the same effective_from (value_already_exist).
		deleteFirst: true,
		deletable: func(existing map[string]any) bool {
			status, _ := existing["status"].(string)
			return status == "pending"
		},
		// GET /rate_cards/{code}/rates is a timeline returned whole: lago-api answers
		// 400 invalid_pagination_parameter to limit, after or before.
		paginated: false,
	}
	applyAppliedRateCards = &applyChildKind{
		key: "applied_rate_cards", label: "applied rate card", wrapper: "applied_rate_card", segment: "applied_rate_cards", identity: "rate_card_code",
		createFields: []string{"rate_card_code", "units"},
		updateFields: []string{"units"},
		deletable:    func(map[string]any) bool { return true },
		paginated:    true,
	}
	applyCreditAllocations = &applyChildKind{
		key: "credit_allocations", label: "credit allocation", wrapper: "credit_allocation", segment: "credit_allocations", identity: "code",
		createFields:   []string{"code", "trigger", "product_code", "product_filter_code", "credit_amount", "threshold_credits", "purchase_amount_cents", "invoice_requires_successful_payment", "billing_cycles", "priority"},
		updateFields:   []string{"credit_amount", "threshold_credits", "purchase_amount_cents", "invoice_requires_successful_payment", "billing_cycles", "priority"},
		sentWithParent: true,
		// A wallet holds one ongoing_balance allocation at most.
		deleteFirst: true,
		deletable:   func(map[string]any) bool { return true },
		// lago-api returns the list whole and refuses pagination parameters.
		paginated: false,
	}
	applyWallets = &applyChildKind{
		key: "wallets", listKey: "plan_wallets", label: "wallet", wrapper: "plan_wallet", segment: "wallets", identity: "code",
		createFields: []string{"code", "name", "invoice_display_name", "currency", "tax_application", "priority", "top_up_min_amount_cents", "top_up_max_amount_cents", "tax_codes", "scope", "metadata"},
		updateFields: []string{"name", "invoice_display_name", "currency", "tax_application", "priority", "top_up_min_amount_cents", "top_up_max_amount_cents", "tax_codes", "scope", "metadata"},
		// On create a null takes the default; on update lago-api skips or refuses it.
		nullIgnored: []string{"tax_codes", "scope", "tax_application", "priority"},
		expands:     map[string]string{"tax_codes": "taxes", "metadata": "metadata"},
		// The endpoints answer 403 without the catalog_wallets feature flag: a folder
		// without wallets must not need it.
		onlyWhenDeclared: true,
		deletable:        func(map[string]any) bool { return true },
		paginated:        true,
		children:         []*applyChildKind{applyCreditAllocations},
	}

	// applyKinds is in dependency order: an object only references objects of an
	// earlier kind. Creates and updates run in this order, deletes in reverse.
	applyKinds = []*applyKind{
		{
			key: "billable_metrics", label: "billable metric", wrapper: "billable_metric", path: "/billable_metrics",
			createFields: []string{"code", "name", "description", "aggregation_type", "weighted_interval", "recurring", "field_name", "expression", "rounding_function", "rounding_precision", "filters"},
			updateFields: []string{"name", "description", "aggregation_type", "weighted_interval", "recurring", "field_name", "expression", "rounding_function", "rounding_precision", "filters"},
			deletable:    true,
		},
		{
			key: "product_categories", label: "product category", wrapper: "product_category", path: "/product_categories",
			createFields: []string{"code", "name", "description", "invoice_display_name"},
			updateFields: []string{"name", "description", "invoice_display_name"},
			deletable:    true,
		},
		{
			key: "products", label: "product", wrapper: "product", path: "/products",
			createFields: []string{"code", "name", "description", "invoice_display_name", "product_type", "product_category_code", "billable_metric_code"},
			updateFields: []string{"name", "description", "invoice_display_name", "product_category_code"},
			deletable:    true,
		},
		{
			key: "rate_cards", label: "rate card", wrapper: "rate_card", path: "/rate_cards",
			createFields: []string{"code", "product_code", "product_filter_code", "name", "description", "currency", "billing_timing", "proration", "display_on_invoice", "regroup_paid_fees", "applied_pricing_unit_code", "tax_codes"},
			updateFields: []string{"name", "description", "currency", "billing_timing", "proration", "display_on_invoice", "regroup_paid_fees", "applied_pricing_unit_code", "tax_codes"},
			deletable:    true,
			children:     []*applyChildKind{applyRates},
		},
		{
			key: "plans", label: "plan", wrapper: "plan", path: "/plans",
			createFields: []string{"code", "name", "description", "invoice_display_name", "currency", "tax_codes"},
			updateFields: []string{"name", "description", "invoice_display_name", "currency", "tax_codes"},
			deletable:    false,
			children:     []*applyChildKind{applyAppliedRateCards, applyWallets},
		},
	}
)

// applyReferences lists, per kind, the fields that name an object of another kind, so a
// typo fails in the plan instead of halfway through the apply.
var applyReferences = map[string]map[string]string{
	"products":   {"product_category_code": "product_categories", "billable_metric_code": "billable_metrics"},
	"rate_cards": {"product_code": "products"},
	"plans":      {},
}

// Fields lago-api refuses to change once the object is in use, mirrored from its update
// services so the plan refuses them before any write instead of failing mid-run.
var (
	// BillableMetrics::UpdateService::LOCKED_FIELDS, while a plan charge uses the metric.
	applyMetricLockedFields = []string{"aggregation_type", "weighted_interval", "field_name", "recurring", "rounding_function", "rounding_precision", "expression"}
	// RateCards::UpdateService::LOCKED_WITH_RATES, once the card has a rate.
	applyRateCardLockedWithRates = []string{"currency", "applied_pricing_unit_code", "billing_timing", "proration", "regroup_paid_fees", "display_on_invoice"}
	// RateCardRates::UpdateService::FROZEN_ON_ACTIVE. A terminated rate refuses every field.
	applyRateFrozenOnActive = []string{"effective_from", "rate_model", "min_amount_cents", "billing_interval_count", "billing_interval_unit"}
)

const applyStateVersion = 1

// applyState records which objects a folder manages in one organization, so --prune
// deletes what the folder created and removed, never an object someone else made.
// Managed maps kind -> code -> lago_id: an object deleted outside apply and recreated
// under the same code by someone else has another lago_id and is not pruned.
type applyState struct {
	Version        int                          `json:"version"`
	OrganizationID string                       `json:"organization_id"`
	Organization   string                       `json:"organization,omitempty"`
	Managed        map[string]map[string]string `json:"managed"`
}

type applyObject struct {
	code     string
	fields   map[string]any
	children applyChildren
	source   string
}

// applyChildren holds the declared children by YAML key. A key is present when the files
// list it, even empty. Only then do the children match the files: an object declared
// without the key keeps the applied rate cards, wallets or pending rates it has.
type applyChildren map[string][]applyChild

type applyChild struct {
	identity string
	fields   map[string]any
	children applyChildren
}

type applyDesired map[string][]*applyObject

type applyRemote struct {
	objects  map[string]map[string]map[string]any            // kind -> code -> object
	children map[string]map[string]map[string]map[string]any // child key -> parent -> identity -> child; see applyChildParent
	// expanded holds the fields the lists leave out, read with expands[] on the
	// declared objects that declare them: tax_codes and billable metric filters.
	expanded map[string]map[string]map[string]any // kind -> code -> field -> value
	// Read for --prune only, on the objects it would delete.
	planUsers      map[string][]string // rate card code -> codes of the plans applying it
	productFilters map[string]int      // product code -> number of product filters
	// metricCharges maps a billable metric code to the v1 plans with a charge on it. It
	// is read only when a metric would be deleted or one of its locked fields changed.
	metricCharges map[string][]string
}

// applyPruneSet is what --prune would delete: per kind, the managed objects the files
// dropped that are still the same object in Lago.
type applyPruneSet map[string]map[string]bool

// applyChange is one line of the plan. The exported fields are what --output json shows.
type applyChange struct {
	Action string   `json:"action"`
	Kind   string   `json:"kind"`
	Code   string   `json:"code"`
	Parent string   `json:"parent,omitempty"`
	Fields []string `json:"fields,omitempty"`
	Note   string   `json:"note,omitempty"`

	kind    *applyKind
	child   *applyChildKind
	method  string
	path    string
	body    map[string]any
	skipped bool
	// createdID is the lago_id the API answered for a create, recorded in the state.
	createdID string
}

const (
	applyCreate    = "create"
	applyUpdate    = "update"
	applyUnchanged = "unchanged"
	applyDelete    = "delete"
	applyRelease   = "release"
)

func newV2ApplyCommand(app *App) *cobra.Command {
	var prune bool
	var statePath string
	command := &cobra.Command{
		Use:   "apply DIR",
		Short: "Reconcile the product catalog with a folder of YAML files",
		Long: "Read every .yml and .yaml file under DIR and make the organization's product catalog match it: " +
			"billable metrics, product categories, products, rate cards with their rates, and plans with their applied rate cards and wallets. " +
			"Objects are matched by code. apply prints the plan first, then creates and updates in dependency order.\n\n" +
			"Pass --dry-run to print the plan without changing anything.\n\n" +
			"Nothing is deleted unless you pass --prune. apply records the objects it manages in a state file, " +
			"DIR/.lago-state/ORG_ID.json by default, where ORG_ID is the organization's lago_id (a single file FILE gets its own, ORG_ID.FILE.json, beside it); " +
			"commit it with the YAML. A run holds a .lock file next to the state while it writes. --prune deletes the managed objects " +
			"the files no longer declare, and never touches an object the folder did not create or adopt. " +
			"When a declared plan lists applied_rate_cards or wallets, a declared wallet lists credit_allocations, or a declared rate card lists rates (even empty), they belong to that object, " +
			"so --prune also removes the ones the files dropped; without the key, they are left alone. Active and terminated rates are history and are kept. " +
			"--prune refuses, before any write, a delete that Lago would cascade to objects the run keeps: the products of a category, " +
			"the rate cards and filters of a product, the v1 charges on a billable metric, or a rate card a plan still applies. " +
			"Deleting asks for confirmation; pass --confirm prune in scripts.\n\n" +
			"A change Lago refuses in the object's current state is refused in the plan too: the fields locked on a rate card that has rates, " +
			"on an active or terminated rate, on the currency of a plan with applied rate cards or wallets, and on a billable metric a v1 plan charges.",
		Example: "  lago v2 apply billing/ --dry-run\n  lago v2 apply billing/\n  lago v2 apply billing/ --prune --confirm prune",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runApply(cmd.Context(), app, args[0], statePath, prune)
		},
	}
	command.Flags().BoolVar(&prune, "prune", false, "Delete managed objects the files no longer declare")
	command.Flags().StringVar(&statePath, "state", "", "State file path (default DIR/.lago-state/ORG_ID.json)")
	return command
}

func runApply(ctx context.Context, app *App, dir, statePath string, prune bool) error {
	desired, err := loadApplyDir(dir)
	if err != nil {
		return err
	}
	client, err := app.Client(true)
	if err != nil {
		return err
	}
	organization, err := applyGet(ctx, client, "/organizations")
	if err != nil {
		return err
	}
	org := unwrapNamedObject(organization, "organization")
	orgID, _ := org["lago_id"].(string)
	orgName, _ := org["name"].(string)
	if orgID == "" {
		return apperr.New(apperr.ExitGeneral, "the organization response has no lago_id", "Check that the profile points at a Lago API that serves /api/v2/organizations.")
	}
	if statePath == "" {
		statePath = defaultApplyStatePath(dir, orgID)
	}
	if !app.dryRun {
		// Held from reading the state to writing it, so two runs cannot each record
		// only their own objects and drop the other's.
		unlock, err := lockApplyState(statePath)
		if err != nil {
			return err
		}
		defer unlock()
	}
	state, err := readApplyState(statePath, orgID)
	if err != nil {
		return err
	}
	state.Organization = orgName

	remote, err := fetchApplyRemote(ctx, client, desired, state, prune)
	if err != nil {
		return err
	}
	changes, err := planApply(desired, remote, state, prune)
	if err != nil {
		return err
	}
	if err := checkApplyPlanContracts(ctx, client, changes); err != nil {
		return err
	}
	if err := renderApplyPlan(app, changes, prune); err != nil {
		return err
	}
	if app.dryRun {
		fmt.Fprintln(app.Err, "Dry run: no request was sent.")
		return nil
	}
	pending := 0
	deletes := 0
	for _, change := range changes {
		if change.method == "" || change.skipped {
			continue
		}
		pending++
		if change.Action == applyDelete {
			deletes++
		}
	}
	if pending == 0 {
		fmt.Fprintln(app.Err, "Nothing to apply.")
		return writeApplyState(statePath, state, desired, remote, nil)
	}
	if deletes > 0 {
		if err := app.Confirm("prune"); err != nil {
			return err
		}
	}
	applied, applyErr := executeApply(ctx, app, changes)
	if err := writeApplyState(statePath, state, desired, remote, applied); err != nil && applyErr == nil {
		applyErr = err
	}
	if applyErr != nil {
		return applyErr
	}
	fmt.Fprintf(app.Err, "Applied %d change(s). State saved to %s.\n", len(applied), statePath)
	return nil
}

// defaultApplyStatePath puts the state next to the catalog: DIR/.lago-state/<org>.json.
// A single file gets its own state beside it, <org>.<file name>.json: sharing the
// folder's state would count everything the other files declare as dropped.
func defaultApplyStatePath(dir, orgID string) string {
	if info, err := os.Stat(dir); err == nil && !info.IsDir() {
		return filepath.Join(filepath.Dir(dir), ".lago-state", orgID+"."+filepath.Base(dir)+".json")
	}
	return filepath.Join(dir, ".lago-state", orgID+".json")
}

// lockApplyState creates path.lock exclusively for the run. A lock file rather than
// flock works the same on every platform the CLI ships for; a crashed run leaves it
// behind, and the error says to remove it.
func lockApplyState(path string) (func(), error) {
	lock := path + ".lock"
	if err := os.MkdirAll(filepath.Dir(lock), 0o750); err != nil {
		return nil, apperr.Wrap(apperr.ExitGeneral, "lock apply state", err)
	}
	file, err := os.OpenFile(filepath.Clean(lock), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return nil, apperr.New(apperr.ExitUsage, fmt.Sprintf("%s exists: another apply is running on this state", lock),
			"Wait for it to finish. If no apply is running, a previous one crashed: delete the lock file and rerun.")
	}
	if err != nil {
		return nil, apperr.Wrap(apperr.ExitGeneral, "lock apply state", err)
	}
	_, _ = fmt.Fprintf(file, "%d\n", os.Getpid())
	_ = file.Close()
	return func() { _ = os.Remove(lock) }, nil
}

// checkApplyPlanContracts refuses, before any write, a change to the applied rate cards
// of a plan with a contract that is not canceled: lago-api answers plan_locked to every
// create, update and delete of them (PlanRateCards services).
func checkApplyPlanContracts(ctx context.Context, client *transport.Client, changes []*applyChange) error {
	plans := map[string]bool{}
	for _, change := range changes {
		if change.child == applyAppliedRateCards && change.method != "" && !change.skipped {
			plans[change.Parent] = true
		}
	}
	for _, plan := range sortedStrings(plans) {
		contracts, err := applyList(ctx, client, "/contracts", url.Values{"plan_code": {plan}}, true, "contracts", "external_id")
		if err != nil {
			return fmt.Errorf("list the contracts of plan %q: %w", plan, err)
		}
		var live []string
		for _, id := range sortedKeysOf(contracts) {
			if status, _ := contracts[id]["status"].(string); status != "canceled" {
				live = append(live, id)
			}
		}
		if len(live) > 0 {
			return apperr.New(apperr.ExitUsage,
				fmt.Sprintf("plan %q: its applied rate cards cannot change while contract(s) %s use it", plan, strings.Join(live, ", ")),
				"Lago locks a plan with contracts: declare a new plan and migrate the contracts, or restore its applied rate cards in the files.")
		}
	}
	return nil
}

// --- loading ---------------------------------------------------------------------

func loadApplyDir(dir string) (applyDesired, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return nil, apperr.Wrap(apperr.ExitUsage, fmt.Sprintf("read %s", dir), err)
	}
	var files []string
	if !info.IsDir() {
		files = []string{dir}
	} else {
		walkErr := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				if path != dir && strings.HasPrefix(entry.Name(), ".") {
					return filepath.SkipDir
				}
				return nil
			}
			if extension := filepath.Ext(path); extension == ".yml" || extension == ".yaml" {
				files = append(files, path)
			}
			return nil
		})
		if walkErr != nil {
			return nil, apperr.Wrap(apperr.ExitUsage, fmt.Sprintf("read %s", dir), walkErr)
		}
		sort.Strings(files)
	}
	if len(files) == 0 {
		return nil, apperr.New(apperr.ExitUsage, fmt.Sprintf("no .yml or .yaml file in %s", dir), "Point apply at the folder that holds the catalog files.")
	}
	desired := applyDesired{}
	seen := map[string]string{} // kind/code -> file
	for _, file := range files {
		if err := loadApplyFile(file, desired, seen); err != nil {
			return nil, err
		}
	}
	return desired, nil
}

func loadApplyFile(file string, desired applyDesired, seen map[string]string) error {
	data, err := os.ReadFile(filepath.Clean(file))
	if err != nil {
		return apperr.Wrap(apperr.ExitUsage, fmt.Sprintf("read %s", file), err)
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	for {
		var node yaml.Node
		if err := decoder.Decode(&node); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return apperr.New(apperr.ExitUsage, fmt.Sprintf("%s: %v", file, err), "Fix the YAML syntax.")
		}
		value, err := yamlNodeValue(&node)
		if err != nil {
			return apperr.New(apperr.ExitUsage, fmt.Sprintf("%s: %v", file, err), "")
		}
		if value == nil {
			continue
		}
		document, ok := value.(map[string]any)
		if !ok {
			return apperr.New(apperr.ExitUsage, fmt.Sprintf("%s: the document is not a map", file), applyKeysSuggestion())
		}
		for key, raw := range document {
			kind := findApplyKind(key)
			if kind == nil {
				return apperr.New(apperr.ExitUsage, fmt.Sprintf("%s: unknown key %q", file, key), applyKeysSuggestion())
			}
			items, ok := raw.([]any)
			if !ok {
				return apperr.New(apperr.ExitUsage, fmt.Sprintf("%s: %s must be a list", file, key), "")
			}
			for index, item := range items {
				object, err := parseApplyObject(kind, item)
				if err != nil {
					return apperr.New(apperr.ExitUsage, fmt.Sprintf("%s: %s[%d]: %v", file, key, index, err), "")
				}
				object.source = file
				id := key + "/" + object.code
				if previous, exists := seen[id]; exists {
					return apperr.New(apperr.ExitUsage, fmt.Sprintf("%s %q is declared twice: in %s and in %s", kind.label, object.code, previous, file), "Keep one declaration per code.")
				}
				seen[id] = file
				desired[key] = append(desired[key], object)
			}
		}
	}
}

func applyKeysSuggestion() string {
	keys := make([]string, 0, len(applyKinds))
	for _, kind := range applyKinds {
		keys = append(keys, kind.key)
	}
	return "A catalog file is a map whose keys are among: " + strings.Join(keys, ", ") + "."
}

func findApplyKind(key string) *applyKind {
	for _, kind := range applyKinds {
		if kind.key == key {
			return kind
		}
	}
	return nil
}

func parseApplyObject(kind *applyKind, raw any) (*applyObject, error) {
	fields, ok := raw.(map[string]any)
	if !ok {
		return nil, errors.New("not a map")
	}
	code, _ := fields["code"].(string)
	if code == "" {
		return nil, errors.New("code is required and must be a string")
	}
	object := &applyObject{code: code, fields: map[string]any{}, children: applyChildren{}}
	for key, value := range fields {
		if child := findApplyChildKind(kind.children, key); child != nil {
			children, err := parseApplyChildren(child, value)
			if err != nil {
				return nil, fmt.Errorf("%s %q: %w", kind.label, code, err)
			}
			object.children[key] = children
			continue
		}
		if !contains(kind.createFields, key) {
			return nil, fmt.Errorf("%s %q: unknown field %q (allowed: %s)", kind.label, code, key, strings.Join(allowedApplyFields(kind.createFields, kind.children), ", "))
		}
		if value == nil && applyNullIgnored[key] {
			continue
		}
		object.fields[key] = value
	}
	return object, nil
}

// applyNullIgnored are the fields lago-api skips when they are null (tax_codes) or
// cannot take null (filters). A declared null means "not declared": comparing it with
// the [] Lago returns would plan the same update on every run.
var applyNullIgnored = map[string]bool{"tax_codes": true, "filters": true}

func allowedApplyFields(createFields []string, children []*applyChildKind) []string {
	fields := append([]string{}, createFields...)
	for _, child := range children {
		fields = append(fields, child.key)
	}
	return fields
}

func findApplyChildKind(children []*applyChildKind, key string) *applyChildKind {
	for _, child := range children {
		if child.key == key {
			return child
		}
	}
	return nil
}

func parseApplyChildren(child *applyChildKind, raw any) ([]applyChild, error) {
	items, ok := raw.([]any)
	if !ok {
		return nil, fmt.Errorf("%s must be a list", child.key)
	}
	children := make([]applyChild, 0, len(items))
	seen := map[string]bool{}
	for index, item := range items {
		fields, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%s[%d] is not a map", child.key, index)
		}
		identity, _ := fields[child.identity].(string)
		if identity == "" {
			return nil, fmt.Errorf("%s[%d]: %s is required and must be a string", child.key, index, child.identity)
		}
		if seen[identity] {
			return nil, fmt.Errorf("%s %q is declared twice", child.label, identity)
		}
		seen[identity] = true
		declared := applyChild{identity: identity, fields: map[string]any{}, children: applyChildren{}}
		for key, value := range fields {
			if nested := findApplyChildKind(child.children, key); nested != nil {
				items, err := parseApplyChildren(nested, value)
				if err != nil {
					return nil, fmt.Errorf("%s %q: %w", child.label, identity, err)
				}
				declared.children[key] = items
				continue
			}
			if !contains(child.createFields, key) {
				return nil, fmt.Errorf("%s %q: unknown field %q (allowed: %s)", child.label, identity, key, strings.Join(allowedApplyFields(child.createFields, child.children), ", "))
			}
			if value == nil && contains(child.nullIgnored, key) {
				continue
			}
			declared.fields[key] = value
		}
		if value, declared := fields["effective_from"]; declared {
			if _, ok := applyTime(value); !ok {
				return nil, fmt.Errorf("%s %q: effective_from %s is not a timestamp (use 2026-12-01, 2026-12-01T00:00:00Z or 2026-12-01T00:00:00, read as UTC)", child.label, identity, applyValueText(value))
			}
		}
		children = append(children, declared)
	}
	return children, nil
}

// jsonNumber matches what encoding/json accepts as a number, so a YAML scalar such as
// 1_000 or 0x10 is refused rather than sent as text the API would misread.
var jsonNumber = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)

// yamlNodeValue converts a YAML node to the values encoding/json produces with
// UseNumber. Numbers keep their literal text as json.Number, so 0.00002 is sent as
// written and never goes through a float64.
func yamlNodeValue(node *yaml.Node) (any, error) {
	switch node.Kind {
	case yaml.DocumentNode:
		if len(node.Content) == 0 {
			return nil, nil
		}
		return yamlNodeValue(node.Content[0])
	case yaml.AliasNode:
		return yamlNodeValue(node.Alias)
	case yaml.MappingNode:
		object := make(map[string]any, len(node.Content)/2)
		for index := 0; index+1 < len(node.Content); index += 2 {
			keyNode := node.Content[index]
			if keyNode.Kind != yaml.ScalarNode {
				return nil, fmt.Errorf("line %d: map keys must be strings", keyNode.Line)
			}
			if _, exists := object[keyNode.Value]; exists {
				return nil, fmt.Errorf("line %d: key %q is repeated", keyNode.Line, keyNode.Value)
			}
			value, err := yamlNodeValue(node.Content[index+1])
			if err != nil {
				return nil, err
			}
			object[keyNode.Value] = value
		}
		return object, nil
	case yaml.SequenceNode:
		items := make([]any, 0, len(node.Content))
		for _, item := range node.Content {
			value, err := yamlNodeValue(item)
			if err != nil {
				return nil, err
			}
			items = append(items, value)
		}
		return items, nil
	case yaml.ScalarNode:
		switch node.ShortTag() {
		case "!!null":
			return nil, nil
		case "!!bool":
			var value bool
			if err := node.Decode(&value); err != nil {
				return nil, fmt.Errorf("line %d: %w", node.Line, err)
			}
			return value, nil
		case "!!int", "!!float":
			if !jsonNumber.MatchString(node.Value) {
				return nil, fmt.Errorf("line %d: %q is not a plain decimal number; write it as one or quote it", node.Line, node.Value)
			}
			return json.Number(node.Value), nil
		default:
			// Strings, and timestamps kept exactly as written.
			return node.Value, nil
		}
	}
	return nil, fmt.Errorf("line %d: unsupported YAML node", node.Line)
}

// --- remote state ------------------------------------------------------------------

func applyGet(ctx context.Context, client *transport.Client, path string) (any, error) {
	response, err := client.Do(ctx, transport.Request{Method: http.MethodGet, Path: path, Idempotent: true, APIVersion: "v2"})
	if err != nil {
		return nil, err
	}
	value, err := transport.DecodeJSON(response.Body)
	if err != nil {
		return nil, apperr.Wrap(apperr.ExitGeneral, "decode Lago API response", err)
	}
	return value, nil
}

// applyList reads a v2 list and returns its items keyed by field. A paginated list is
// walked with the cursor; an unpaginated one is a single GET with no pagination
// parameter, which lago-api would refuse.
func applyList(ctx context.Context, client *transport.Client, path string, query url.Values, paginated bool, key, field string) (map[string]map[string]any, error) {
	items := map[string]map[string]any{}
	after := ""
	for {
		pageQuery := url.Values{}
		for name, values := range query {
			pageQuery[name] = values
		}
		if paginated {
			pageQuery.Set("limit", fmt.Sprint(maxCursorPageSize))
			if after != "" {
				pageQuery.Set("after", after)
			}
		}
		response, err := client.Do(ctx, transport.Request{Method: http.MethodGet, Path: path, Query: pageQuery, Idempotent: true, APIVersion: "v2"})
		if err != nil {
			return nil, err
		}
		value, err := transport.DecodeJSON(response.Body)
		if err != nil {
			return nil, apperr.Wrap(apperr.ExitGeneral, "decode Lago API response", err)
		}
		object, _ := value.(map[string]any)
		list, _ := object[key].([]any)
		for _, raw := range list {
			if item, ok := raw.(map[string]any); ok {
				if identity, _ := item[field].(string); identity != "" {
					items[identity] = item
				}
			}
		}
		if !paginated {
			return items, nil
		}
		next := nextCursor(value)
		if next == "" || next == after {
			return items, nil
		}
		after = next
	}
}

func fetchApplyRemote(ctx context.Context, client *transport.Client, desired applyDesired, state *applyState, prune bool) (*applyRemote, error) {
	remote := &applyRemote{
		objects:        map[string]map[string]map[string]any{},
		children:       map[string]map[string]map[string]map[string]any{},
		expanded:       map[string]map[string]map[string]any{},
		planUsers:      map[string][]string{},
		productFilters: map[string]int{},
	}
	for _, kind := range applyKinds {
		objects, err := applyList(ctx, client, kind.path, nil, true, kind.key, "code")
		if err != nil {
			return nil, fmt.Errorf("list %s: %w", kind.key, err)
		}
		remote.objects[kind.key] = objects
		remote.expanded[kind.key] = map[string]map[string]any{}
		for _, object := range desired[kind.key] {
			if _, exists := objects[object.code]; !exists {
				continue
			}
			expanded, err := fetchApplyExpanded(ctx, client, kind, object)
			if err != nil {
				return nil, err
			}
			if expanded != nil {
				remote.expanded[kind.key][object.code] = expanded
			}
		}
		for _, object := range desired[kind.key] {
			_, exists := objects[object.code]
			path := kind.path + "/" + url.PathEscape(object.code)
			if err := fetchApplyChildren(ctx, client, remote, kind.children, object.children, path, "", object.code, exists); err != nil {
				return nil, fmt.Errorf("%s %q: %w", kind.label, object.code, err)
			}
		}
	}

	if err := fetchApplyPricingRates(ctx, client, desired, remote); err != nil {
		return nil, err
	}

	pruned := applyPruneSet{}
	if prune {
		pruned = applyPruneCandidates(desired, remote, state)
	}
	for _, code := range sortedStrings(pruned["rate_cards"]) {
		id, _ := remote.objects["rate_cards"][code]["lago_id"].(string)
		if id == "" {
			continue
		}
		plans, err := applyList(ctx, client, "/plans", url.Values{"rate_card_id": {id}}, true, "plans", "code")
		if err != nil {
			return nil, fmt.Errorf("list the plans applying rate card %q: %w", code, err)
		}
		remote.planUsers[code] = sortedKeysOf(plans)
	}
	for _, code := range sortedStrings(pruned["products"]) {
		filters, err := applyList(ctx, client, "/products/"+url.PathEscape(code)+"/filters", nil, true, "filters", "code")
		if err != nil {
			return nil, fmt.Errorf("list the filters of product %q: %w", code, err)
		}
		remote.productFilters[code] = len(filters)
	}
	if len(pruned["billable_metrics"]) > 0 || applyMetricLockedChange(desired, remote) {
		charges, err := fetchApplyMetricCharges(ctx, client)
		if err != nil {
			return nil, err
		}
		remote.metricCharges = charges
	}
	return remote, nil
}

// applyChildParent is the parent a nested child is keyed by in applyRemote.children and
// shown under in the plan: the code of the object, then of the child that holds it. Two
// parents cannot share a key: lago-api refuses a / in a catalog code (CatalogCodeFormat).
func applyChildParent(parent, identity string) string {
	if parent == "" {
		return identity
	}
	return parent + "/" + identity
}

// fetchApplyChildren reads the child collections of one declared object, and the
// collections under each of its declared children.
func fetchApplyChildren(ctx context.Context, client *transport.Client, remote *applyRemote, kinds []*applyChildKind, declared applyChildren, path, grandparent, identity string, exists bool) error {
	parent := applyChildParent(grandparent, identity)
	for _, child := range kinds {
		items, isDeclared := declared[child.key]
		if child.onlyWhenDeclared && !isDeclared {
			continue
		}
		if !exists && child != applyWallets {
			continue
		}
		base := path + "/" + child.segment
		listKey := child.listKey
		if listKey == "" {
			listKey = child.key
		}
		children, err := applyList(ctx, client, base, nil, child.paginated, listKey, child.identity)
		if err != nil {
			var appErr *apperr.Error
			if child == applyWallets && errors.As(err, &appErr) {
				// The wallets of a plan this run creates are read too: lago-api checks the
				// feature flag first, so a 404 means wallets can be written, and a 403
				// stops the run before the plan is created.
				if !exists && appErr.ExitCode == apperr.ExitNotFound {
					continue
				}
				if appErr.ExitCode == apperr.ExitAuth {
					copied := *appErr
					copied.Message = "list wallets: " + appErr.Message
					copied.Suggestion = "Plan wallets need the catalog_wallets feature flag on the organization, and an API key that can read plans."
					return &copied
				}
			}
			return fmt.Errorf("list %s: %w", child.key, err)
		}
		if remote.children[child.key] == nil {
			remote.children[child.key] = map[string]map[string]map[string]any{}
		}
		remote.children[child.key][parent] = children
		for _, item := range items {
			current, itemExists := children[item.identity]
			if !itemExists {
				continue
			}
			itemPath := base + "/" + url.PathEscape(item.identity)
			var expands []string
			for _, field := range sortedKeysOf(child.expands) {
				if _, isSet := item.fields[field]; isSet {
					expands = append(expands, child.expands[field])
				}
			}
			expanded, err := readApplyExpands(ctx, client, itemPath, child.wrapper, expands)
			if err != nil {
				return fmt.Errorf("read %s %q: %w", child.label, item.identity, err)
			}
			for field, value := range expanded {
				current[field] = value
			}
			if err := fetchApplyChildren(ctx, client, remote, child.children, item.children, itemPath, parent, item.identity, true); err != nil {
				return fmt.Errorf("%s %q: %w", child.label, item.identity, err)
			}
		}
	}
	return nil
}

// fetchApplyPricingRates reads the rates of the rate cards that a plan with declared
// wallets applies and the files do not declare: a credit allocation needs a rate card with
// a rate, and only the rates of declared rate cards are read otherwise.
func fetchApplyPricingRates(ctx context.Context, client *transport.Client, desired applyDesired, remote *applyRemote) error {
	declared := map[string]bool{}
	for _, object := range desired["rate_cards"] {
		declared[object.code] = true
	}
	cards := map[string]bool{}
	for _, plan := range desired["plans"] {
		if len(plan.children[applyWallets.key]) == 0 {
			continue
		}
		for card := range applyChildrenAfterRun(remote, applyAppliedRateCards, plan.code, plan.children, false) {
			if _, exists := remote.objects["rate_cards"][card]; exists && !declared[card] {
				cards[card] = true
			}
		}
	}
	for _, card := range sortedStrings(cards) {
		rates, err := applyList(ctx, client, "/rate_cards/"+url.PathEscape(card)+"/"+applyRates.segment, nil, applyRates.paginated, applyRates.key, applyRates.identity)
		if err != nil {
			return fmt.Errorf("list the rates of rate card %q: %w", card, err)
		}
		if remote.children[applyRates.key] == nil {
			remote.children[applyRates.key] = map[string]map[string]map[string]any{}
		}
		remote.children[applyRates.key][card] = rates
	}
	return nil
}

// fetchApplyExpanded reads the fields of a declared object that the lists leave out:
// the taxes of rate cards and plans, the filters of billable metrics. The lists cannot
// expand them, so this is one GET per object, and only when the files declare the field.
func fetchApplyExpanded(ctx context.Context, client *transport.Client, kind *applyKind, object *applyObject) (map[string]any, error) {
	var expands []string
	if _, declared := object.fields["tax_codes"]; declared {
		expands = append(expands, "taxes")
	}
	if _, declared := object.fields["filters"]; declared && kind.key == "billable_metrics" {
		expands = append(expands, "filters")
	}
	expanded, err := readApplyExpands(ctx, client, kind.path+"/"+url.PathEscape(object.code), kind.wrapper, expands)
	if err != nil {
		return nil, fmt.Errorf("read %s %q: %w", kind.label, object.code, err)
	}
	return expanded, nil
}

// readApplyExpands reads one object with expands[] and returns the expanded values under
// the names the files declare them.
func readApplyExpands(ctx context.Context, client *transport.Client, path, wrapper string, expands []string) (map[string]any, error) {
	if len(expands) == 0 {
		return nil, nil
	}
	response, err := client.Do(ctx, transport.Request{Method: http.MethodGet, Path: path, Query: url.Values{"expands[]": expands}, Idempotent: true, APIVersion: "v2"})
	if err != nil {
		return nil, err
	}
	value, err := transport.DecodeJSON(response.Body)
	if err != nil {
		return nil, apperr.Wrap(apperr.ExitGeneral, "decode Lago API response", err)
	}
	current := unwrapNamedObject(value, wrapper)
	expanded := map[string]any{}
	for _, name := range expands {
		if name == "metadata" {
			if metadata, returned := current[name]; returned {
				expanded[name] = metadata // null without metadata
			}
			continue
		}
		list, ok := current[name].([]any)
		if !ok {
			continue // not returned: left uncompared, as before
		}
		switch name {
		case "taxes":
			codes := make([]any, 0, len(list))
			for _, raw := range list {
				if tax, ok := raw.(map[string]any); ok {
					codes = append(codes, tax["code"])
				}
			}
			expanded["tax_codes"] = codes
		case "filters":
			expanded["filters"] = list
		}
	}
	return expanded, nil
}

// fetchApplyMetricCharges maps each billable metric code to the v1 plans with a charge
// on it. v2 does not expose this, and a charge both locks the metric's aggregation
// fields and is discarded with the metric.
func fetchApplyMetricCharges(ctx context.Context, client *transport.Client) (map[string][]string, error) {
	users := map[string]map[string]bool{}
	for page := 1; ; page++ {
		// No per_page: an instance can cap the page size below any value sent, and
		// answers 422 above it.
		query := url.Values{"page": {fmt.Sprint(page)}}
		response, err := client.Do(ctx, transport.Request{Method: http.MethodGet, Path: "/plans", Query: query, Idempotent: true, APIVersion: "v1"})
		if err != nil {
			return nil, fmt.Errorf("list the v1 plans charging billable metrics: %w", err)
		}
		value, err := transport.DecodeJSON(response.Body)
		if err != nil {
			return nil, apperr.Wrap(apperr.ExitGeneral, "decode Lago API response", err)
		}
		object, _ := value.(map[string]any)
		plans, _ := object["plans"].([]any)
		for _, raw := range plans {
			plan, _ := raw.(map[string]any)
			planCode, _ := plan["code"].(string)
			charges, _ := plan["charges"].([]any)
			for _, rawCharge := range charges {
				charge, _ := rawCharge.(map[string]any)
				if metric, _ := charge["billable_metric_code"].(string); metric != "" {
					if users[metric] == nil {
						users[metric] = map[string]bool{}
					}
					users[metric][planCode] = true
				}
			}
		}
		meta, _ := object["meta"].(map[string]any)
		next, ok := jsonInteger(meta["next_page"])
		if !ok || next <= int64(page) {
			break
		}
	}
	charges := make(map[string][]string, len(users))
	for metric, plans := range users {
		charges[metric] = sortedStrings(plans)
	}
	return charges, nil
}

// applyMetricLockedChange reports whether a declared billable metric differs from Lago
// on a field that a plan charge locks, so the plan has to know whether it is charged.
func applyMetricLockedChange(desired applyDesired, remote *applyRemote) bool {
	for _, object := range desired["billable_metrics"] {
		current, exists := remote.objects["billable_metrics"][object.code]
		if !exists {
			continue
		}
		for _, field := range applyMetricLockedFields {
			value, declared := object.fields[field]
			existing, observable := current[field]
			if declared && observable && !applyValuesEqual(existing, value) {
				return true
			}
		}
	}
	return false
}

// applyPruneCandidates lists the managed objects the files dropped that are still in
// Lago under the lago_id the state recorded.
func applyPruneCandidates(desired applyDesired, remote *applyRemote, state *applyState) applyPruneSet {
	pruned := applyPruneSet{}
	for _, kind := range applyKinds {
		if !kind.deletable {
			continue
		}
		declared := map[string]bool{}
		for _, object := range desired[kind.key] {
			declared[object.code] = true
		}
		pruned[kind.key] = map[string]bool{}
		for code, id := range state.Managed[kind.key] {
			if !declared[code] && applySameObject(remote.objects[kind.key][code], id) {
				pruned[kind.key][code] = true
			}
		}
	}
	return pruned
}

// applySameObject reports whether a Lago object is the one the state recorded.
func applySameObject(object map[string]any, id string) bool {
	if object == nil {
		return false
	}
	current, _ := object["lago_id"].(string)
	return id != "" && current == id
}

// --- planning ----------------------------------------------------------------------

func planApply(desired applyDesired, remote *applyRemote, state *applyState, prune bool) ([]*applyChange, error) {
	if err := checkApplyReferences(desired, remote); err != nil {
		return nil, err
	}
	pruned := applyPruneSet{}
	if prune {
		pruned = applyPruneCandidates(desired, remote, state)
		if err := checkApplyPrune(desired, remote, pruned); err != nil {
			return nil, err
		}
	}
	if err := checkApplyWallets(desired, remote, pruned, prune); err != nil {
		return nil, err
	}
	var upserts, childUpserts, childDeletes, deletes []*applyChange
	for _, kind := range applyKinds {
		var kindChildDeletes []*applyChange
		existing := remote.objects[kind.key]
		managed := state.Managed[kind.key]
		declared := map[string]bool{}
		for _, object := range desired[kind.key] {
			declared[object.code] = true
			current, exists := existing[object.code]
			path := kind.path + "/" + url.PathEscape(object.code)
			if !exists {
				if findApplyChildKind(kind.children, applyRates.key) != nil {
					if err := checkApplyRateDates(object, nil, applyArrears(object, nil), prune); err != nil {
						return nil, err
					}
				}
				body, note := applyCreateBody(object.fields, kind.children, object.children)
				change := &applyChange{Action: applyCreate, Kind: kind.label, Code: object.code, Note: note, kind: kind, method: http.MethodPost, path: kind.path, body: body}
				upserts = append(upserts, change)
			} else {
				observed := copyFields(current)
				for field, value := range remote.expanded[kind.key][object.code] {
					observed[field] = value
				}
				fields, err := diffApplyFields(kind.label, object.code, observed, object.fields, kind.updateFields, applyLockedFields(kind, object.code, remote))
				if err != nil {
					return nil, err
				}
				change := &applyChange{Kind: kind.label, Code: object.code, kind: kind, Fields: fields}
				if len(fields) == 0 {
					change.Action = applyUnchanged
				} else {
					change.Action, change.method, change.path, change.body = applyUpdate, http.MethodPut, path, pickFields(object.fields, fields)
				}
				if _, isManaged := managed[object.code]; !isManaged {
					change.Note = "adopted: already in Lago, now managed"
				}
				upserts = append(upserts, change)
			}
			var objectDeletes []*applyChange
			for _, child := range kind.children {
				if !exists && child.sentWithParent {
					continue
				}
				items, isDeclared := object.children[child.key]
				arrears := child == applyRates && applyArrears(object, current)
				if child == applyRates {
					if err := checkApplyRateDates(object, remote.children[child.key][object.code], arrears, prune); err != nil {
						return nil, err
					}
				}
				created, removed, err := planApplyChildren(remote, child, object.code, path+"/"+child.segment, items, isDeclared, arrears, prune)
				if err != nil {
					return nil, err
				}
				childUpserts = append(childUpserts, created...)
				// Reverse order: an applied rate card can only go once no credit
				// allocation names its product.
				objectDeletes = append(removed, objectDeletes...)
			}
			kindChildDeletes = append(kindChildDeletes, objectDeletes...)
		}
		// Children go in reverse kind order too: applied rate cards before rates.
		childDeletes = append(kindChildDeletes, childDeletes...)
		for _, code := range sortedKeysOf(managed) {
			if declared[code] {
				continue
			}
			object, exists := existing[code]
			if !exists {
				continue // already gone; the state forgets it
			}
			if !applySameObject(object, managed[code]) {
				deletes = append(deletes, &applyChange{Action: applyRelease, Kind: kind.label, Code: code, kind: kind, Note: "replaced outside apply (another lago_id); left in Lago and no longer managed"})
				continue
			}
			if !kind.deletable {
				deletes = append(deletes, &applyChange{Action: applyRelease, Kind: kind.label, Code: code, kind: kind, Note: "the API cannot delete a " + kind.label + "; left in Lago and no longer managed"})
				continue
			}
			change := &applyChange{Action: applyDelete, Kind: kind.label, Code: code, kind: kind, method: http.MethodDelete, path: kind.path + "/" + url.PathEscape(code)}
			if !prune {
				change.skipped, change.Note = true, "skipped: pass --prune to delete"
			}
			deletes = append(deletes, change)
		}
	}
	// Reverse the top-level deletes so dependants go before what they reference.
	for left, right := 0, len(deletes)-1; left < right; left, right = left+1, right-1 {
		deletes[left], deletes[right] = deletes[right], deletes[left]
	}
	// Writes run in plan order: objects by kind, then children (applied rate cards
	// after the rate cards they name), then deletes.
	plan := append([]*applyChange{}, upserts...)
	plan = append(plan, childUpserts...)
	plan = append(plan, childDeletes...)
	plan = append(plan, deletes...)
	return plan, nil
}

// applyLockedFields returns the update fields lago-api refuses for this object in its
// current state, with the reason, so diffApplyFields refuses them in the plan.
func applyLockedFields(kind *applyKind, code string, remote *applyRemote) map[string]string {
	locked := map[string]string{}
	switch kind.key {
	case "billable_metrics":
		if plans := remote.metricCharges[code]; len(plans) > 0 {
			for _, field := range applyMetricLockedFields {
				locked[field] = "it is charged by v1 plan(s) " + strings.Join(plans, ", ")
			}
		}
	case "rate_cards":
		if len(remote.children["rates"][code]) > 0 {
			for _, field := range applyRateCardLockedWithRates {
				locked[field] = "the rate card has rates"
			}
		}
		for _, plan := range sortedKeysOf(remote.children["applied_rate_cards"]) {
			if _, applied := remote.children["applied_rate_cards"][plan][code]; applied && locked["currency"] == "" {
				locked["currency"] = fmt.Sprintf("plan %q applies the rate card", plan)
			}
		}
	case "plans":
		if len(remote.children["applied_rate_cards"][code]) > 0 {
			locked["currency"] = "the plan has applied rate cards"
		} else if len(remote.children["wallets"][code]) > 0 {
			locked["currency"] = "the plan has wallets"
		}
	}
	return locked
}

// applyRateLockedFields mirrors RateCardRates::UpdateService: a terminated rate is
// frozen, an active rate only takes new pricing values.
func applyRateLockedFields(current map[string]any) map[string]string {
	locked := map[string]string{}
	switch status, _ := current["status"].(string); status {
	case "terminated":
		for _, field := range applyRates.updateFields {
			locked[field] = "the rate is terminated"
		}
	case "active":
		for _, field := range applyRateFrozenOnActive {
			locked[field] = "the rate is active"
		}
	}
	return locked
}

// applyCreateBody is the body that creates an object with the children sent along, and
// the note that counts them in the plan.
func applyCreateBody(fields map[string]any, kinds []*applyChildKind, children applyChildren) (map[string]any, string) {
	body := copyFields(fields)
	note := ""
	for _, child := range kinds {
		if !child.sentWithParent {
			continue
		}
		items := make([]any, 0, len(children[child.key]))
		for _, item := range children[child.key] {
			items = append(items, item.fields)
		}
		body[child.key] = items
		if len(items) > 0 {
			note = fmt.Sprintf("with %d %s(s)", len(items), child.label)
		}
	}
	return body, note
}

// planApplyChildren reconciles one collection under parent, then the collections under
// each child that already exists. It returns the writes and, apart, the deletes that run
// after every write.
func planApplyChildren(remote *applyRemote, child *applyChildKind, parent, base string, items []applyChild, isDeclared, arrears, prune bool) ([]*applyChange, []*applyChange, error) {
	existing := remote.children[child.key][parent]
	var updates, creates, deletes, nestedDeletes []*applyChange
	declared := map[string]bool{}
	for _, item := range items {
		declared[item.identity] = true
		compared := item.fields
		if arrears {
			compared = applyStartOfDay(item.fields)
		}
		current, exists := existing[item.identity]
		if !exists {
			body, note := applyCreateBody(item.fields, child.children, item.children)
			creates = append(creates, &applyChange{Action: applyCreate, Kind: child.label, Code: item.identity, Parent: parent, Note: note, child: child, method: http.MethodPost, path: base, body: body})
			continue
		}
		var locked map[string]string
		if child == applyRates {
			locked = applyRateLockedFields(current)
		}
		fields, err := diffApplyFields(child.label, item.identity, current, compared, child.updateFields, locked)
		if err != nil {
			return nil, nil, err
		}
		path := base + "/" + url.PathEscape(item.identity)
		change := &applyChange{Kind: child.label, Code: item.identity, Parent: parent, child: child, Fields: fields}
		if len(fields) == 0 {
			change.Action = applyUnchanged
		} else {
			change.Action, change.method, change.path, change.body = applyUpdate, http.MethodPut, path, pickFields(item.fields, fields)
		}
		updates = append(updates, change)
		for _, nested := range child.children {
			nestedItems, nestedDeclared := item.children[nested.key]
			written, removed, err := planApplyChildren(remote, nested, applyChildParent(parent, item.identity), path+"/"+nested.segment, nestedItems, nestedDeclared, false, prune)
			if err != nil {
				return nil, nil, err
			}
			updates = append(updates, written...)
			nestedDeletes = append(nestedDeletes, removed...)
		}
	}
	// Updates before creates: a pending rate moved off a date frees it for a new one.
	upserts := append(updates, creates...)
	if !isDeclared {
		return upserts, nestedDeletes, nil
	}
	for _, identity := range sortedKeysOf(existing) {
		if declared[identity] || !child.deletable(existing[identity]) {
			continue
		}
		change := &applyChange{Action: applyDelete, Kind: child.label, Code: identity, Parent: parent, child: child, method: http.MethodDelete, path: base + "/" + url.PathEscape(identity)}
		if !prune {
			change.skipped, change.Note = true, "skipped: pass --prune to delete"
		}
		deletes = append(deletes, change)
	}
	if child.deleteFirst && prune {
		return append(deletes, upserts...), nestedDeletes, nil
	}
	return upserts, append(nestedDeletes, deletes...), nil
}

// applyChildrenAfterRun returns a collection as it will be once the run is over: the
// declared children over what Lago has, without those --prune deletes.
func applyChildrenAfterRun(remote *applyRemote, child *applyChildKind, parent string, declared applyChildren, prune bool) map[string]map[string]any {
	items, isDeclared := declared[child.key]
	after := map[string]map[string]any{}
	for identity, current := range remote.children[child.key][parent] {
		if !isDeclared || !prune || !child.deletable(current) {
			after[identity] = current
		}
	}
	for _, item := range items {
		merged := copyFields(remote.children[child.key][parent][item.identity])
		for field, value := range item.fields {
			merged[field] = value
		}
		after[item.identity] = merged
	}
	return after
}

// checkApplyWallets checks the wallets of the declared plans against the rules lago-api
// enforces on write, so a run cannot fail on them after earlier writes:
//   - a wallet has the currency of its plan (currency_does_not_match);
//   - a scope or a credit allocation names a product that exists (product_not_found);
//   - the product, or product filter, of a credit allocation is priced by a rate card the
//     plan applies (product_not_priced), which also covers removing that rate card
//     (attached_to_credit_allocations);
//   - a wallet holds one ongoing_balance credit allocation at most.
//
// Product filter codes are not read, so an unknown one in a scope still fails on write.
func checkApplyWallets(desired applyDesired, remote *applyRemote, pruned applyPruneSet, prune bool) error {
	declared := map[string]map[string]*applyObject{}
	for _, key := range []string{"products", "rate_cards"} {
		declared[key] = map[string]*applyObject{}
		for _, object := range desired[key] {
			declared[key][object.code] = object
		}
	}
	productExists := func(code string) bool {
		return declared["products"][code] != nil || (remote.objects["products"][code] != nil && !pruned["products"][code])
	}
	// field is a rate card field as declared, or as in Lago.
	field := func(card, name string) string {
		if object := declared["rate_cards"][card]; object != nil {
			if value, isSet := object.fields[name]; isSet {
				text, _ := value.(string)
				return text
			}
		}
		text, _ := remote.objects["rate_cards"][card][name].(string)
		return text
	}
	for _, plan := range desired["plans"] {
		wallets, isDeclared := plan.children[applyWallets.key]
		if !isDeclared {
			continue
		}
		currency, isSet := plan.fields["currency"].(string)
		if !isSet {
			currency, _ = remote.objects["plans"][plan.code]["currency"].(string)
		}
		priced := map[[2]string]bool{}
		for card := range applyChildrenAfterRun(remote, applyAppliedRateCards, plan.code, plan.children, prune) {
			var rates applyChildren
			if object := declared["rate_cards"][card]; object != nil {
				rates = object.children
			}
			if len(applyChildrenAfterRun(remote, applyRates, card, rates, prune)) == 0 {
				continue // a rate card without a rate prices nothing
			}
			priced[[2]string{field(card, "product_code"), field(card, "product_filter_code")}] = true
		}
		for _, wallet := range wallets {
			where := fmt.Sprintf("wallet %q of plan %q (%s)", wallet.identity, plan.code, plan.source)
			if declaredCurrency, isSet := wallet.fields["currency"].(string); isSet && currency != "" && declaredCurrency != currency {
				return apperr.New(apperr.ExitUsage, fmt.Sprintf("%s: currency %s is not the currency of the plan, %s", where, declaredCurrency, currency), "A wallet has the currency of its plan.")
			}
			scope, _ := wallet.fields["scope"].([]any)
			for _, raw := range scope {
				entry, _ := raw.(map[string]any)
				if product, _ := entry["product_code"].(string); product != "" && !productExists(product) {
					return apperr.New(apperr.ExitUsage, fmt.Sprintf("%s: scope product_code %q is neither declared nor in Lago", where, product), "Declare it in the folder or fix the code.")
				}
			}
			ongoing := 0
			allocations := applyChildrenAfterRun(remote, applyCreditAllocations, applyChildParent(plan.code, wallet.identity), wallet.children, prune)
			for _, code := range sortedKeysOf(allocations) {
				allocation := allocations[code]
				if allocation["trigger"] == "ongoing_balance" {
					ongoing++
				}
				product, _ := allocation["product_code"].(string)
				if product == "" {
					continue
				}
				if !productExists(product) {
					return apperr.New(apperr.ExitUsage, fmt.Sprintf("%s: credit allocation %q: product_code %q is neither declared nor in Lago", where, code, product), "Declare it in the folder or fix the code.")
				}
				filter, _ := allocation["product_filter_code"].(string)
				if !priced[[2]string{product, filter}] {
					target := fmt.Sprintf("product %q", product)
					if filter != "" {
						target = fmt.Sprintf("filter %q of product %q", filter, product)
					}
					return apperr.New(apperr.ExitUsage, fmt.Sprintf("%s: credit allocation %q follows the billing cycles of %s, which no rate card of the plan prices", where, code, target), "Apply a rate card with a rate for it to the plan, or change the credit allocation.")
				}
			}
			if ongoing > 1 {
				return apperr.New(apperr.ExitUsage, fmt.Sprintf("%s: %d ongoing_balance credit allocations, Lago accepts one", where, ongoing), "Keep one, or pass --prune to replace the one in Lago.")
			}
		}
	}
	return nil
}

// applyNow is the clock the rate checks read; tests replace it.
var applyNow = time.Now

// checkApplyRateDates checks the effective_from of a card's rates as they will be once
// the run is over, against the rules RateCardRate and RateCardRates::CreateService
// enforce, so a run cannot fail on them after earlier writes:
//   - no two rates of a card share an effective_from (value_already_exist);
//   - a new or moved date is not before today (must_not_be_before_today). lago-api reads
//     today in the organization's timezone, which the v2 API does not return, so only a
//     date before today in every timezone is refused here;
//   - a new or moved date is after the latest rate already in effect
//     (must_be_after_active_rate).
//
// existing is nil for a card created in this run.
func checkApplyRateDates(object *applyObject, existing map[string]map[string]any, arrears, prune bool) error {
	rates, ratesDeclared := object.children[applyRates.key]
	declared := map[string]bool{}
	for _, item := range rates {
		declared[item.identity] = true
	}
	now := applyNow()
	var boundary time.Time
	for _, current := range existing {
		if start, ok := applyTime(current["effective_from"]); ok && !start.After(now) && start.After(boundary) {
			boundary = start
		}
	}
	type slot struct {
		code  string
		start time.Time
	}
	var slots []slot
	for _, identity := range sortedKeysOf(existing) {
		if declared[identity] || (prune && ratesDeclared && applyRates.deletable(existing[identity])) {
			continue // declared: counted below; pending and pruned: deleted first
		}
		if start, ok := applyTime(existing[identity]["effective_from"]); ok {
			slots = append(slots, slot{identity, start})
		}
	}
	for _, item := range rates {
		fields := item.fields
		if arrears {
			fields = applyStartOfDay(fields)
		}
		start, ok := applyTime(fields["effective_from"])
		current, exists := existing[item.identity]
		if !ok {
			if !exists {
				continue
			}
			if start, ok = applyTime(current["effective_from"]); !ok {
				continue
			}
		}
		slots = append(slots, slot{item.identity, start})
		if exists {
			if previous, ok := applyTime(current["effective_from"]); ok && previous.Equal(start) {
				continue // unchanged date: the rules apply to new dates only
			}
		}
		where := fmt.Sprintf("rate %q of rate card %q", item.identity, object.code)
		if start.Before(now.Add(-24 * time.Hour)) {
			return apperr.New(apperr.ExitUsage, fmt.Sprintf("%s: effective_from %s is before today", where, start.UTC().Format(time.RFC3339)), "Lago only accepts a new rate from today on.")
		}
		if !boundary.IsZero() && !start.After(boundary) {
			return apperr.New(apperr.ExitUsage, fmt.Sprintf("%s: effective_from %s is not after the rate in effect since %s", where, start.UTC().Format(time.RFC3339), boundary.UTC().Format(time.RFC3339)), "Rates are a timeline: a new rate starts after the one in effect.")
		}
	}
	for index, current := range slots {
		for _, other := range slots[:index] {
			if !current.start.Equal(other.start) {
				continue
			}
			suggestion := "Give one of them another effective_from."
			if _, exists := existing[other.code]; exists && !declared[other.code] && applyRates.deletable(existing[other.code]) {
				suggestion = "Pass --prune to replace the pending rate, or give the new rate another effective_from."
			}
			return apperr.New(apperr.ExitUsage, fmt.Sprintf("rate card %q: rates %q and %q both start at %s", object.code, other.code, current.code, current.start.UTC().Format(time.RFC3339)), suggestion)
		}
	}
	return nil
}

// applyArrears reports whether a rate card bills in arrears, as declared or as in Lago.
// arrears is the API default.
func applyArrears(object *applyObject, current map[string]any) bool {
	timing, declared := object.fields["billing_timing"].(string)
	if !declared {
		timing, _ = current["billing_timing"].(string)
	}
	return timing == "" || timing == "arrears"
}

// applyStartOfDay mirrors RateCardRate#normalize_effective_from: on an arrears card the
// API moves effective_from to the start of its UTC day, so the files are compared with
// the value Lago stores.
func applyStartOfDay(fields map[string]any) map[string]any {
	start, ok := applyTime(fields["effective_from"])
	if !ok {
		return fields
	}
	normalized := copyFields(fields)
	start = start.UTC()
	normalized["effective_from"] = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, time.UTC).Format(time.RFC3339)
	return normalized
}

// diffApplyFields returns the declared fields whose value differs from Lago's. A field
// the API does not return cannot be compared and is only sent on create. A difference
// on a field the API will not update, or will not update in the object's current state
// (locked, with the reason), is an error raised before any write.
func diffApplyFields(label, code string, current, desired map[string]any, updatable []string, locked map[string]string) ([]string, error) {
	var changed []string
	for _, key := range sortedKeysOf(desired) {
		if key == "code" {
			continue
		}
		existing, observable := current[key]
		if !observable || applyValuesEqual(applyComparable(key, existing), applyComparable(key, desired[key])) {
			continue
		}
		if !contains(updatable, key) {
			return nil, apperr.New(apperr.ExitUsage,
				fmt.Sprintf("%s %q: %s cannot change in place (Lago has %s, the files declare %s)", label, code, key, applyValueText(existing), applyValueText(desired[key])),
				"Declare a new object under a new code, or restore the current value.")
		}
		if reason := locked[key]; reason != "" {
			suggestion := "Declare a new object under a new code, or restore the current value."
			if label == applyRates.label {
				suggestion = "Add a new rate with a later effective_from, or restore the current value."
			}
			return nil, apperr.New(apperr.ExitUsage,
				fmt.Sprintf("%s %q: %s cannot change because %s (Lago has %s, the files declare %s)", label, code, key, reason, applyValueText(existing), applyValueText(desired[key])),
				suggestion)
		}
		changed = append(changed, key)
	}
	return changed, nil
}

// applyComparable puts the fields Lago returns in another shape than the files declare
// into one shape: tax codes as a sorted list, metric filters as key -> sorted values.
func applyComparable(key string, value any) any {
	switch key {
	case "tax_codes":
		list, ok := value.([]any)
		if !ok {
			return value
		}
		codes := make([]string, 0, len(list))
		for _, item := range list {
			codes = append(codes, fmt.Sprint(item))
		}
		sort.Strings(codes)
		sorted := make([]any, 0, len(codes))
		for _, code := range codes {
			sorted = append(sorted, code)
		}
		return sorted
	case "scope":
		list, ok := value.([]any)
		if !ok {
			return value
		}
		return applyScopeTargets(list)
	case "filters":
		list, ok := value.([]any)
		if !ok {
			return value
		}
		filters := make(map[string]any, len(list))
		for _, raw := range list {
			filter, _ := raw.(map[string]any)
			name := fmt.Sprint(filter["key"])
			values, _ := filter["values"].([]any)
			filters[name] = applyComparable("tax_codes", values)
		}
		return filters
	}
	return value
}

// applyScopeTargets turns a wallet scope into the set of targets lago-api stores
// (CatalogWalletSelectors): it fills in with_product_filters, merges the entries that name
// the same target and groups product filters and fee types in one entry, so the entries it
// returns can differ from the declared ones that produced them.
func applyScopeTargets(scope []any) map[string]any {
	targets := map[string]any{}
	for _, raw := range scope {
		entry, _ := raw.(map[string]any)
		product := fmt.Sprint(entry["product_code"])
		filters, _ := entry["product_filter_codes"].([]any)
		feeTypes, _ := entry["fee_types"].([]any)
		switch {
		case len(feeTypes) > 0:
			for _, feeType := range feeTypes {
				targets[fmt.Sprintf("fee type %v", feeType)] = true
			}
		case len(filters) > 0:
			for _, filter := range filters {
				targets[fmt.Sprintf("product %q filter %q", product, fmt.Sprint(filter))] = true
			}
		default:
			target := fmt.Sprintf("product %q", product)
			withFilters, _ := entry["with_product_filters"].(bool)
			covered, _ := targets[target].(bool)
			targets[target] = withFilters || covered
		}
	}
	return targets
}

// checkApplyPrune refuses a --prune whose deletes would take more with them than the
// plan shows. lago-api cascades: a product category deletes its products, a product its
// rate cards, rates and filters, a billable metric discards the v1 charges on it. And it
// refuses to delete a rate card a plan still applies. Each dependent has to be pruned
// in the same run, or the delete is refused before any write.
func checkApplyPrune(desired applyDesired, remote *applyRemote, pruned applyPruneSet) error {
	declaredObject := map[string]map[string]*applyObject{}
	for key, objects := range desired {
		declaredObject[key] = map[string]*applyObject{}
		for _, object := range objects {
			declaredObject[key][object.code] = object
		}
	}
	// reference is the code an object names in field once the run is over: the
	// declared value when the files set it, otherwise Lago's.
	reference := func(kind, code, field string) string {
		if object := declaredObject[kind][code]; object != nil {
			if value, declared := object.fields[field]; declared {
				text, _ := value.(string)
				return text
			}
		}
		text, _ := remote.objects[kind][code][field].(string)
		return text
	}
	codes := func(kind string) []string {
		set := map[string]bool{}
		for code := range remote.objects[kind] {
			set[code] = true
		}
		for code := range declaredObject[kind] {
			set[code] = true
		}
		return sortedStrings(set)
	}
	var problems []string
	dependents := func(parentKind, parentLabel, childKind, childLabel, field, verb string) {
		for _, parent := range sortedStrings(pruned[parentKind]) {
			var kept []string
			for _, code := range codes(childKind) {
				if reference(childKind, code, field) == parent && !pruned[childKind][code] {
					kept = append(kept, code)
				}
			}
			if len(kept) > 0 {
				problems = append(problems, fmt.Sprintf("%s %q would %s %s(s) %s, which this run does not prune", parentLabel, parent, verb, childLabel, strings.Join(kept, ", ")))
			}
		}
	}
	dependents("product_categories", "product category", "products", "product", "product_category_code", "also delete")
	dependents("products", "product", "rate_cards", "rate card", "product_code", "also delete")
	dependents("billable_metrics", "billable metric", "products", "product", "billable_metric_code", "orphan")
	for _, code := range sortedStrings(pruned["products"]) {
		if count := remote.productFilters[code]; count > 0 {
			problems = append(problems, fmt.Sprintf("product %q would also delete its %d product filter(s), which apply does not manage", code, count))
		}
	}
	for _, code := range sortedStrings(pruned["billable_metrics"]) {
		if plans := remote.metricCharges[code]; len(plans) > 0 {
			problems = append(problems, fmt.Sprintf("billable metric %q would also discard the charges of v1 plan(s) %s", code, strings.Join(plans, ", ")))
		}
	}
	for _, code := range sortedStrings(pruned["rate_cards"]) {
		users := map[string]bool{}
		for _, plan := range remote.planUsers[code] {
			users[plan] = true
		}
		for plan, object := range declaredObject["plans"] {
			for _, child := range object.children[applyAppliedRateCards.key] {
				if child.identity == code {
					users[plan] = true
				}
			}
		}
		var kept []string
		for _, plan := range sortedStrings(users) {
			object := declaredObject["plans"][plan]
			removed := object != nil
			if object != nil {
				for _, child := range object.children[applyAppliedRateCards.key] {
					if child.identity == code {
						removed = false
					}
				}
			}
			// A declared plan that dropped the card loses it before the delete runs.
			if !removed {
				kept = append(kept, plan)
			}
		}
		if len(kept) > 0 {
			problems = append(problems, fmt.Sprintf("rate card %q is still applied by plan(s) %s", code, strings.Join(kept, ", ")))
		}
	}
	if len(problems) == 0 {
		return nil
	}
	return apperr.New(apperr.ExitUsage, "--prune refused, nothing was changed:\n  "+strings.Join(problems, "\n  "),
		"Drop the dependents from the files as well when the folder manages them, or keep declaring these objects.")
}

func checkApplyReferences(desired applyDesired, remote *applyRemote) error {
	declared := map[string]map[string]bool{}
	for key, objects := range desired {
		declared[key] = map[string]bool{}
		for _, object := range objects {
			declared[key][object.code] = true
		}
	}
	known := func(kind, code string) bool {
		if declared[kind][code] {
			return true
		}
		_, exists := remote.objects[kind][code]
		return exists
	}
	for _, kind := range applyKinds {
		for _, object := range desired[kind.key] {
			for field, target := range applyReferences[kind.key] {
				code, _ := object.fields[field].(string)
				if code != "" && !known(target, code) {
					return apperr.New(apperr.ExitUsage, fmt.Sprintf("%s %q (%s): %s %q is neither declared nor in Lago", kind.label, object.code, object.source, field, code), "Declare it in the folder or fix the code.")
				}
			}
			for _, child := range object.children[applyAppliedRateCards.key] {
				if !known("rate_cards", child.identity) {
					return apperr.New(apperr.ExitUsage, fmt.Sprintf("plan %q (%s): rate card %q is neither declared nor in Lago", object.code, object.source, child.identity), "Declare it in the folder or fix the code.")
				}
			}
		}
	}
	return nil
}

// applyValuesEqual compares a value read from Lago with a declared one. Numbers compare
// as exact decimals whether they arrive as JSON numbers or strings ("0.7" and 0.70 are
// equal; the API returns rate amounts as strings). A declared map is complete: a key
// Lago has and the files dropped is a difference, unless its value is empty (null, "",
// [] or {}), as the defaulted pricing_group_keys the API adds.
func applyValuesEqual(existing, desired any) bool {
	// Timestamps compare as instants: the API answers 2026-11-01T00:00:00.000000Z for a
	// declared 2026-11-01T00:00:00Z.
	if left, ok := applyTime(existing); ok {
		if right, ok := applyTime(desired); ok {
			return left.Equal(right)
		}
	}
	if left, ok := applyDecimal(existing); ok {
		if right, ok := applyDecimal(desired); ok {
			return left.Cmp(right) == 0
		}
	}
	switch typed := desired.(type) {
	case map[string]any:
		current, ok := existing.(map[string]any)
		if !ok {
			return false
		}
		for key, value := range typed {
			if !applyValuesEqual(current[key], value) {
				return false
			}
		}
		for key, value := range current {
			if _, declared := typed[key]; !declared && !applyEmpty(value) {
				return false
			}
		}
		return true
	case []any:
		current, ok := existing.([]any)
		if !ok || len(current) != len(typed) {
			return false
		}
		for index := range typed {
			if !applyValuesEqual(current[index], typed[index]) {
				return false
			}
		}
		return true
	case nil:
		return existing == nil
	case json.Number:
		return false // existing is not a number, or applyDecimal above would have matched
	default:
		return fmt.Sprint(existing) == fmt.Sprint(desired) && sameScalarKind(existing, desired)
	}
}

func applyEmpty(value any) bool {
	switch typed := value.(type) {
	case nil:
		return true
	case string:
		return typed == ""
	case []any:
		return len(typed) == 0
	case map[string]any:
		return len(typed) == 0
	}
	return false
}

func sameScalarKind(left, right any) bool {
	switch left.(type) {
	case bool:
		_, ok := right.(bool)
		return ok
	case string:
		_, ok := right.(string)
		return ok
	}
	return false
}

// applyTimeLayouts are the timestamp forms a file may use: RFC 3339, as the API
// answers, the YAML timestamp forms (a space instead of the T), and the date-only form
// an unquoted YAML date keeps. A value without a zone is UTC, as lago-api reads it.
var applyTimeLayouts = []string{
	time.RFC3339Nano,
	"2006-01-02 15:04:05.999999999Z07:00",
	"2006-01-02T15:04:05.999999999",
	"2006-01-02 15:04:05.999999999",
	"2006-01-02",
}

func applyTime(value any) (time.Time, bool) {
	text, ok := value.(string)
	if !ok {
		return time.Time{}, false
	}
	for _, layout := range applyTimeLayouts {
		if parsed, err := time.ParseInLocation(layout, text, time.UTC); err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}

func applyDecimal(value any) (*big.Rat, bool) {
	var text string
	switch typed := value.(type) {
	case json.Number:
		text = typed.String()
	case string:
		text = typed
	default:
		return nil, false
	}
	if !jsonNumber.MatchString(text) {
		return nil, false
	}
	rat, ok := new(big.Rat).SetString(text)
	return rat, ok
}

func applyValueText(value any) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprint(value)
	}
	return string(encoded)
}

// --- output ------------------------------------------------------------------------

func renderApplyPlan(app *App, changes []*applyChange, prune bool) error {
	counts := map[string]int{}
	for _, change := range changes {
		if change.skipped {
			counts["skipped"]++
			continue
		}
		counts[change.Action]++
	}
	summary := fmt.Sprintf("Plan: %d to create, %d to update, %d to delete, %d unchanged.", counts[applyCreate], counts[applyUpdate], counts[applyDelete], counts[applyUnchanged])
	if counts["skipped"] > 0 {
		summary += fmt.Sprintf(" %d deletion(s) skipped without --prune.", counts["skipped"])
	}
	if counts[applyRelease] > 0 {
		summary += fmt.Sprintf(" %d object(s) released.", counts[applyRelease])
	}
	mode := app.outputMode()
	if mode != output.Table {
		rows := make([]any, 0, len(changes))
		for _, change := range changes {
			rows = append(rows, change)
		}
		encoded, err := json.Marshal(map[string]any{"changes": rows, "dry_run": app.dryRun, "prune": prune})
		if err != nil {
			return apperr.Wrap(apperr.ExitGeneral, "encode plan", err)
		}
		value, err := transport.DecodeJSON(encoded)
		if err != nil {
			return apperr.Wrap(apperr.ExitGeneral, "encode plan", err)
		}
		if err := app.Renderer().Render(value); err != nil {
			return err
		}
		fmt.Fprintln(app.Err, summary)
		return nil
	}
	writer := tabwriter.NewWriter(app.Out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(writer, "ACTION\tKIND\tCODE\tPARENT\tCHANGES\tNOTE")
	for _, change := range changes {
		action := change.Action
		if change.skipped {
			action = "(" + action + ")"
		}
		fmt.Fprintf(writer, "%s\t%s\t%s\t%s\t%s\t%s\n",
			output.Sanitize(action), output.Sanitize(change.Kind), output.Sanitize(change.Code),
			output.Sanitize(change.Parent), output.Sanitize(strings.Join(change.Fields, ",")), output.Sanitize(change.Note))
	}
	if err := writer.Flush(); err != nil {
		return err
	}
	fmt.Fprintln(app.Out, summary)
	return nil
}

// --- execution ---------------------------------------------------------------------

// executeApply sends the planned writes in order and stops at the first failure,
// returning the changes that went through so the state can record them.
func executeApply(ctx context.Context, app *App, changes []*applyChange) ([]*applyChange, error) {
	var applied []*applyChange
	for _, change := range changes {
		if change.method == "" || change.skipped {
			continue
		}
		request := transport.Request{Method: change.method, Path: change.path, APIVersion: "v2"}
		if change.body != nil {
			wrapper := ""
			if change.kind != nil {
				wrapper = change.kind.wrapper
			} else {
				wrapper = change.child.wrapper
			}
			body, err := json.Marshal(map[string]any{wrapper: change.body})
			if err != nil {
				return applied, apperr.Wrap(apperr.ExitGeneral, "encode request", err)
			}
			request.Body = body
		}
		// Catalog writes are not replayed: lago-api reads no Idempotency-Key, so a
		// retried create could duplicate and a retried delete could hit a new object.
		value, _, err := app.Request(ctx, request)
		if err != nil {
			return applied, applyWriteError(change, err, len(applied))
		}
		if change.Action == applyCreate && change.kind != nil {
			change.createdID, _ = unwrapNamedObject(value, change.kind.wrapper)["lago_id"].(string)
		}
		applied = append(applied, change)
	}
	return applied, nil
}

func applyWriteError(change *applyChange, err error, done int) error {
	subject := fmt.Sprintf("%s %s %q", change.Action, change.Kind, change.Code)
	if change.Parent != "" {
		subject += fmt.Sprintf(" of %q", change.Parent)
	}
	prefix := fmt.Sprintf("%s failed after %d applied change(s)", subject, done)
	var appErr *apperr.Error
	if errors.As(err, &appErr) {
		copied := *appErr
		copied.Message = prefix + ": " + appErr.Message
		copied.Suggestion = "Fix the cause and rerun apply: the changes already made show as unchanged."
		return &copied
	}
	return apperr.Wrap(apperr.ExitGeneral, prefix, err)
}

// --- state -------------------------------------------------------------------------

func readApplyState(path, orgID string) (*applyState, error) {
	state := &applyState{Version: applyStateVersion, OrganizationID: orgID, Managed: map[string]map[string]string{}}
	data, err := os.ReadFile(filepath.Clean(path))
	if errors.Is(err, fs.ErrNotExist) {
		return state, nil
	}
	if err != nil {
		return nil, apperr.Wrap(apperr.ExitGeneral, "read apply state", err)
	}
	if err := json.Unmarshal(data, state); err != nil {
		return nil, apperr.New(apperr.ExitUsage, fmt.Sprintf("%s is not a valid apply state: %v", path, err), "Restore it from version control, or delete it to start over: apply then adopts the declared objects and prunes nothing.")
	}
	if state.Version != applyStateVersion {
		return nil, apperr.New(apperr.ExitUsage, fmt.Sprintf("%s has state version %d; this CLI reads version %d", path, state.Version, applyStateVersion), "Upgrade the Lago CLI.")
	}
	if state.OrganizationID != orgID {
		return nil, apperr.New(apperr.ExitUsage, fmt.Sprintf("%s belongs to organization %s, not %s", path, state.OrganizationID, orgID), "Check the profile, or pass --state for this organization.")
	}
	if state.Managed == nil {
		state.Managed = map[string]map[string]string{}
	}
	return state, nil
}

// writeApplyState records what the folder manages after a run, with each object's
// lago_id: the previously managed objects that are still the same object in Lago and
// were not released or deleted, every declared object that exists in Lago, and every
// object this run created.
func writeApplyState(path string, state *applyState, desired applyDesired, remote *applyRemote, applied []*applyChange) error {
	removed := map[string]bool{}
	created := map[string]map[string]string{}
	for _, change := range applied {
		if change.kind == nil {
			continue
		}
		switch change.Action {
		case applyDelete:
			removed[change.kind.key+"/"+change.Code] = true
		case applyCreate:
			if created[change.kind.key] == nil {
				created[change.kind.key] = map[string]string{}
			}
			created[change.kind.key][change.Code] = change.createdID
		}
	}
	managed := map[string]map[string]string{}
	for _, kind := range applyKinds {
		set := map[string]string{}
		for code, id := range state.Managed[kind.key] {
			if applySameObject(remote.objects[kind.key][code], id) {
				set[code] = id
			}
		}
		declared := map[string]bool{}
		for _, object := range desired[kind.key] {
			declared[object.code] = true
			if current, exists := remote.objects[kind.key][object.code]; exists {
				set[object.code], _ = current["lago_id"].(string)
			}
		}
		for code := range set {
			if removed[kind.key+"/"+code] || (!kind.deletable && !declared[code]) {
				delete(set, code)
			}
		}
		for code, id := range created[kind.key] {
			set[code] = id
		}
		if len(set) > 0 {
			managed[kind.key] = set
		}
	}
	state.Managed = managed
	encoded, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return apperr.Wrap(apperr.ExitGeneral, "encode apply state", err)
	}
	if err := writeFileAtomic(path, append(encoded, '\n')); err != nil {
		return apperr.Wrap(apperr.ExitGeneral, "write apply state", err)
	}
	return nil
}

// writeFileAtomic writes to a temporary file in the same folder and renames it over
// path, so a crash or a full disk never leaves a truncated state behind.
func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	name := temporary.Name()
	defer func() { _ = os.Remove(name) }() // a no-op once the rename succeeded
	if _, err := temporary.Write(data); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	if err := os.Rename(name, path); err != nil {
		return err
	}
	// Persist the rename itself. Best effort: Windows cannot sync a directory.
	if folder, err := os.Open(filepath.Clean(dir)); err == nil {
		_ = folder.Sync()
		_ = folder.Close()
	}
	return nil
}

// --- helpers -----------------------------------------------------------------------

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

func copyFields(fields map[string]any) map[string]any {
	copied := make(map[string]any, len(fields))
	for key, value := range fields {
		copied[key] = value
	}
	return copied
}

func pickFields(fields map[string]any, keys []string) map[string]any {
	picked := make(map[string]any, len(keys))
	for _, key := range keys {
		picked[key] = fields[key]
	}
	return picked
}

func sortedStrings(set map[string]bool) []string {
	values := make([]string, 0, len(set))
	for value := range set {
		values = append(values, value)
	}
	sort.Strings(values)
	return values
}

func sortedKeysOf[V any](object map[string]V) []string {
	keys := make([]string, 0, len(object))
	for key := range object {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
