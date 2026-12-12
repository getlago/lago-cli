## lago v2 contract-alerts update

Update a contract alert

### Synopsis

Updates the usage alert. Send only the fields to change: omitted fields keep their value. PUT and PATCH behave the same. Only `name` and `thresholds` can change: sending `code`, `alert_type` or `scope` returns 422 `value_cannot_be_changed`.

`thresholds` replaces all the thresholds of the alert. A threshold sent without `notify_on` keeps the `notify_on` of the previous threshold with the same code. Lago sends `alert.resolved` when the change removes a crossed threshold that has `resolved` in its `notify_on`, or moves it above the current usage.

A `draft`, `pending` or `active` contract must use the `external_id`, otherwise the request returns 403 `contract_not_live`.

Requires the product catalog to be enabled and `alert` write permission on the API key.

```
lago v2 contract-alerts update <contract_external_id> <code> [flags]
```

### Examples

```
  lago v2 contract-alerts update <contract_external_id> <code> --input @payload.json
  lago v2 contract-alerts update <contract_external_id> <code> --input @payload.json --output json  # full resource
```

### Options

```
  -h, --help                help for update
      --input string        Complete JSON request body or @file.json
      --name string         Display name of the alert, sent as 'alert_name' in its webhooks. 'null' removes it.
      --thresholds string   Thresholds of the alert, from 1 to 20, with at most one recurring threshold. The list replaces all the thresholds of the alert. Omitted or null keeps the current thresholds.
```

### Options inherited from parent commands

```
      --api-key string     Override the Lago API key
      --api-url string     Override the Lago API URL
      --confirm string     Confirm a dangerous operation with its resource identifier
      --dry-run            Print mutating requests without sending them
      --insecure           Allow insecure HTTP or TLS for self-hosted Lago
      --mode string        Environment mode: live or test
      --no-retry           Disable automatic retries
  -o, --output string      Output format: table, json, or yaml (default "table")
      --profile string     Named profile to use
      --query string       JMESPath expression applied to the response
      --timeout duration   Total request timeout (default 30s)
      --timing             Print request latency breakdown
      --verbose            Print redacted request and response details
```

### SEE ALSO

* [lago v2 contract-alerts](lago_v2_contract-alerts)	 - Manage Lago contract alerts
