## lago v2 contract-alerts create

Create a contract alert

### Synopsis

Creates an alert for a live contract. Requires a premium license and the contract alerts feature. Use an empty scope array to monitor all metered products for a usage_amount alert. Requires the product catalog to be enabled and alert read or write permission on the API key, according to the HTTP method.

```
lago v2 contract-alerts create <contract_external_id> [flags]
```

### Examples

```
  lago v2 contract-alerts create <contract_external_id> --input @payload.json
  lago v2 contract-alerts create <contract_external_id> --input @payload.json --output json  # full resource
```

### Options

```
      --alert-type string   Metric to monitor. usage_units requires a metered product scope.; one of: usage_amount, usage_units
      --code string         Unique alert code for the external contract identifier.
  -h, --help                help for create
      --input string        Complete JSON request body or @file.json
      --name string         Alert name.
      --scope string        Alert scope. An empty array monitors all metered products for usage_amount; usage_units requires one product scope.
      --thresholds string   Complete threshold list, in cents for usage_amount or product units for usage_units. At most one recurring threshold is allowed.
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
