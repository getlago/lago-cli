## lago v2 contract-alerts update

Update a contract alert

### Synopsis

PUT and PATCH accept partial updates to name and thresholds. Sending code, alert_type or scope is rejected. Requires at least one live contract with the external identifier. Requires the product catalog to be enabled and alert read or write permission on the API key, according to the HTTP method.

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
      --name string         Alert name.
      --thresholds string   Complete threshold list. Omitted or null preserves existing thresholds; an empty list is rejected.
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
