package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/getlago/lago-cli/internal/config"
	"github.com/getlago/lago-cli/internal/generated"
)

// The five deepObject query params of the two specs, as the command that runs each.
var (
	attributedUsage = []string{"customers", "attributed-usage", "acme", "--external-subscription-id", "sub"}
	currentUsage    = []string{"customers", "current-usage", "acme", "--external-subscription-id", "sub"}
	projectedUsage  = []string{"customers", "projected-usage", "acme", "--external-subscription-id", "sub"}
	v2CustomerList  = []string{"v2", "customers", "list"}
)

func runDeepObject(t *testing.T, apiURL string, dryRun bool, command []string, flags ...string) (int, string, string) {
	t.Helper()
	setCleanEnvironment(t)
	t.Setenv("LAGO_CONFIG_FILE", filepath.Join(t.TempDir(), "missing.toml"))
	args := []string{"--api-url", apiURL, "--api-key", "lago_test_FAKEabcdefghijklmnopqrstuv", "--mode", "test", "--output", "json"}
	if strings.HasPrefix(apiURL, "http://") {
		args = append(args, "--insecure")
	}
	if dryRun {
		args = append(args, "--dry-run")
	}
	args = append(append(args, command...), flags...)
	var stdout, stderr bytes.Buffer
	code := ExecuteArgs(args, strings.NewReader(""), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

// dryRunQuery returns the decoded query of the dry-run request, so brackets read as
// name[key]=value.
func dryRunQuery(t *testing.T, command []string, flags ...string) string {
	t.Helper()
	code, stdout, stderr := runDeepObject(t, "https://api.getlago.com", true, command, flags...)
	if code != 0 {
		t.Fatalf("exit %d, stderr=%s", code, stderr)
	}
	var request struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal([]byte(stdout), &request); err != nil {
		t.Fatalf("decode dry run %q: %v", stdout, err)
	}
	parsed, err := url.Parse(request.URL)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := url.QueryUnescape(parsed.RawQuery)
	if err != nil {
		t.Fatal(err)
	}
	return decoded
}

func TestDeepObjectFlagsEncodeAsNameKeyValue(t *testing.T) {
	for _, test := range []struct {
		name    string
		command []string
		flags   []string
		want    string
	}{
		{"JSON object", currentUsage, []string{"--group", `{"cloud":"aws"}`}, "external_subscription_id=sub&group[cloud]=aws"},
		{"JSON object with spaces before it", currentUsage, []string{"--group", ` {"cloud":"aws"}`}, "external_subscription_id=sub&group[cloud]=aws"},
		{"JSON filters", attributedUsage, []string{"--filters", `{"github_org":"acme-ml"}`}, "external_subscription_id=sub&filters[github_org]=acme-ml"},
		{"JSON empty value is kept", v2CustomerList, []string{"--metadata", `{"reference":""}`}, "metadata[reference]="},
		{"JSON list on --filters keeps order", attributedUsage, []string{"--filters", `{"model":["opus","haiku"]}`}, "external_subscription_id=sub&filters[model][]=opus&filters[model][]=haiku"},
		{"JSON number and boolean as text", currentUsage, []string{"--group", `{"tier":1.50,"on":true}`}, "external_subscription_id=sub&group[on]=true&group[tier]=1.50"},
		{"JSON empty object sends nothing", currentUsage, []string{"--group", `{}`}, "external_subscription_id=sub"},
		{"JSON keys sorted", currentUsage, []string{"--group", `{"b":"2","a":"1"}`}, "external_subscription_id=sub&group[a]=1&group[b]=2"},
		{"pair", currentUsage, []string{"--group", "cloud=aws"}, "external_subscription_id=sub&group[cloud]=aws"},
		{"spec form", currentUsage, []string{"--group", "group[cloud]=aws"}, "external_subscription_id=sub&group[cloud]=aws"},
		{"spec form list", attributedUsage, []string{"--filters", "filters[model][]=opus"}, "external_subscription_id=sub&filters[model][]=opus"},
		{"pair empty value is kept", v2CustomerList, []string{"--metadata", "reference="}, "metadata[reference]="},
		{"pair key is trimmed", currentUsage, []string{"--group", " cloud =aws"}, "external_subscription_id=sub&group[cloud]=aws"},
		{"pair key ends at the first =", v2CustomerList, []string{"--metadata", "note=a=b"}, "metadata[note]=a=b"},
		{"repeated pair on --filters is a list", attributedUsage, []string{"--filters", "model=opus", "--filters", "model=haiku"}, "external_subscription_id=sub&filters[model][]=opus&filters[model][]=haiku"},
		{"pairs with different keys", currentUsage, []string{"--group", "region=eu", "--group", "cloud=aws"}, "external_subscription_id=sub&group[cloud]=aws&group[region]=eu"},
		{"pair values as text", currentUsage, []string{"--group", "tier=1", "--group", "on=true"}, "external_subscription_id=sub&group[on]=true&group[tier]=1"},
		{"--filter-by-group", currentUsage, []string{"--filter-by-group", "cloud=aws"}, "external_subscription_id=sub&filter_by_group[cloud]=aws"},
		{"projected usage --group", projectedUsage, []string{"--group", `{"cloud":"aws"}`}, "external_subscription_id=sub&group[cloud]=aws"},
		{"--charge-codes stays an array", attributedUsage, []string{"--charge-codes", "storage,compute"}, "charge_codes[]=storage&charge_codes[]=compute&external_subscription_id=sub"},
	} {
		t.Run(test.name, func(t *testing.T) {
			// Run twice: the query must be the same on each run.
			for range 2 {
				if got := dryRunQuery(t, test.command, test.flags...); got != test.want {
					t.Fatalf("query = %q, want %q", got, test.want)
				}
			}
		})
	}
}

func TestDeepObjectFlagsRefuseInvalidInputWithoutARequest(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	for _, test := range []struct {
		name    string
		command []string
		flags   []string
		problem string
	}{
		{"JSON list on --group", currentUsage, []string{"--group", `{"cloud":["aws"]}`}, "one string per key"},
		{"JSON list on --filter-by-group", currentUsage, []string{"--filter-by-group", `{"cloud":["aws"]}`}, "one string per key"},
		{"JSON list on --metadata", v2CustomerList, []string{"--metadata", `{"reference":["a"]}`}, "one string per key"},
		{"JSON empty list", attributedUsage, []string{"--filters", `{"model":[]}`}, "empty list"},
		{"JSON null", currentUsage, []string{"--group", `{"cloud":null}`}, "null"},
		{"JSON nested object", currentUsage, []string{"--group", `{"cloud":{"name":"aws"}}`}, "nested object"},
		{"JSON null in a list", attributedUsage, []string{"--filters", `{"model":[null]}`}, "null"},
		{"JSON empty key", currentUsage, []string{"--group", `{"":"aws"}`}, "key is empty"},
		{"JSON key with brackets", currentUsage, []string{"--group", `{"cloud[x]":"aws"}`}, "contains [ or ]"},
		{"JSON duplicate key", v2CustomerList, []string{"--metadata", `{"a":"1","a":"2"}`}, "given twice in the JSON object"},
		{"JSON duplicate key on --filters", attributedUsage, []string{"--filters", `{"model":"opus","model":"haiku"}`}, "given twice in the JSON object"},
		{"JSON trailing data", currentUsage, []string{"--group", `{"cloud":"aws"} x`}, "invalid JSON object"},
		{"invalid JSON", currentUsage, []string{"--group", `{"cloud":`}, "invalid JSON object"},
		{"JSON list at the top level", currentUsage, []string{"--group", `["aws"]`}, "neither a JSON object nor a key=value pair"},
		{"pair key twice on --group", currentUsage, []string{"--group", "cloud=aws", "--group", "cloud=gcp"}, "given twice"},
		{"pair key twice on --filter-by-group", currentUsage, []string{"--filter-by-group", "cloud=aws", "--filter-by-group", "cloud=gcp"}, "given twice"},
		{"pair key twice on --metadata", v2CustomerList, []string{"--metadata", "a=1", "--metadata", "a=2"}, "given twice"},
		{"spec form list on --group", currentUsage, []string{"--group", "group[cloud][]=aws"}, "one string per key"},
		{"pair empty key", currentUsage, []string{"--group", "=aws"}, "key is empty"},
		{"pair key with brackets", currentUsage, []string{"--group", "[cloud]=aws"}, "contains [ or ]"},
		{"pair key with a closing bracket", currentUsage, []string{"--group", "cloud]=aws"}, "contains [ or ]"},
		{"spec form with another name", currentUsage, []string{"--group", "filters[cloud]=aws"}, "expected group[key]=value"},
		{"spec form with an empty key", currentUsage, []string{"--group", "group[]=aws"}, "is not in the form group[key]=value"},
		{"JSON object and pair", currentUsage, []string{"--group", `{"cloud":"aws"}`, "--group", "region=eu"}, "cannot be combined"},
		{"pair and JSON object", currentUsage, []string{"--group", "region=eu", "--group", `{"cloud":"aws"}`}, "cannot be combined"},
		{"two JSON objects", currentUsage, []string{"--group", `{"cloud":"aws"}`, "--group", `{"region":"eu"}`}, "cannot be combined"},
		{"pairs joined with &", attributedUsage, []string{"--filters", "filters[department]=rnd&filters[model][]=opus"}, "holds several pairs joined with"},
		{"neither form", currentUsage, []string{"--group", "aws"}, "neither a JSON object nor a key=value pair"},
	} {
		t.Run(test.name, func(t *testing.T) {
			flag := test.flags[0]
			for _, dryRun := range []bool{true, false} {
				code, stdout, stderr := runDeepObject(t, server.URL, dryRun, test.command, test.flags...)
				if code != 2 {
					t.Fatalf("dry-run=%v exit = %d, want 2; stderr=%s", dryRun, code, stderr)
				}
				if stdout != "" {
					t.Fatalf("dry-run=%v printed a request: %s", dryRun, stdout)
				}
				for _, want := range []string{flag + ": ", test.problem, "Pass a JSON object, such as " + flag + " '{", "key=value pairs, such as " + flag + " "} {
					if !strings.Contains(stderr, want) {
						t.Fatalf("dry-run=%v stderr %q lacks %q", dryRun, stderr, want)
					}
				}
			}
			if got := requests.Load(); got != 0 {
				t.Fatalf("%d requests sent", got)
			}
		})
	}
}

func TestDeepObjectFlagHelpShowsBothForms(t *testing.T) {
	for _, test := range []struct {
		command []string
		flag    string
		forms   []string
	}{
		{attributedUsage[:2], "filters", []string{`--filters '{"department":"rnd"}'`, "--filters department=rnd", "more values of one key"}},
		{currentUsage[:2], "group", []string{`--group '{"cloud":"aws"}'`, "--group cloud=aws"}},
		{currentUsage[:2], "filter-by-group", []string{`--filter-by-group '{"cloud":"aws"}'`, "--filter-by-group cloud=aws"}},
		{projectedUsage[:2], "group", []string{`--group '{"cloud":"aws"}'`, "--group cloud=aws"}},
		{v2CustomerList, "metadata", []string{`--metadata '{"key":"value"}'`, "--metadata key=value"}},
	} {
		setCleanEnvironment(t)
		var stdout bytes.Buffer
		app := NewApp(strings.NewReader(""), &stdout, &stdout, "test")
		root := NewRoot(app)
		cmd, _, err := root.Find(test.command)
		if err != nil {
			t.Fatal(err)
		}
		usage := cmd.Flags().Lookup(test.flag).Usage
		for _, form := range test.forms {
			if !strings.Contains(usage, form) {
				t.Errorf("%v --%s help %q lacks %q", test.command, test.flag, usage, form)
			}
		}
	}
}

// A deepObject query param and a body field with the same flag name, and a deepObject
// param whose name reads as an identifier, must neither redefine the flag (pflag
// panics) nor reach identifierSubjects, which reads only string flags.
func TestDeepObjectFlagSharesNameWithBodyFieldAndIdentifier(t *testing.T) {
	var query string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query, _ = url.QueryUnescape(r.URL.RawQuery)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()
	operation := generated.Operation{
		Resource: "things", Action: "create", OperationID: "createThing", Method: http.MethodPost, Path: "/things",
		Parameters: []generated.Parameter{{Name: "code", Flag: "code", In: "query", Type: "object", Style: deepObjectStyle}},
		Body:       &generated.Body{Fields: []generated.Field{{Path: []string{"code"}, Flag: "code", Type: "string"}}},
	}
	app := NewApp(strings.NewReader(""), io.Discard, io.Discard, "test")
	app.loaded = true
	app.resolved = config.Resolved{Name: "deep", Profile: config.Profile{Region: config.RegionSelf, APIURL: server.URL, APIKey: "fake-key", Mode: config.ModeTest, Insecure: true}}
	command := newGeneratedCommand(app, operation)
	command.SetArgs([]string{"--code", "cloud=aws"})
	if err := command.Execute(); err != nil {
		t.Fatal(err)
	}
	if query != "code[cloud]=aws" {
		t.Fatalf("query = %q", query)
	}
}

func TestDeepObjectHelpExampleIsShellSafe(t *testing.T) {
	for _, test := range []struct {
		example            string
		jsonForm, pairForm string
	}{
		{`{"model":["opus","haiku"]}`, `--filters '{"model":"opus"}'`, "--filters model=opus"},
		{`{"note":"a b"}`, `--filters '{"note":"a b"}'`, "--filters 'note=a b'"},
		{`{"tier":1}`, `--filters '{"tier":"1"}'`, "--filters tier=1"},
	} {
		jsonForm, pairForm := deepObjectExamples(generated.Parameter{Name: "filters", Flag: "filters", Example: test.example})
		if jsonForm != test.jsonForm || pairForm != test.pairForm {
			t.Errorf("%s: got %s and %s", test.example, jsonForm, pairForm)
		}
	}
}
