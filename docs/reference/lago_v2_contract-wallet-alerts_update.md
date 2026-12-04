## lago v2 contract-wallet-alerts update

Update a wallet alert

### Synopsis

PUT and PATCH accept partial updates to the name and thresholds. Sending code or alert_type is rejected. A supplied threshold list replaces the existing list. The contract must be live and the wallet must not be terminated. Requires the product catalog to be enabled and alert read or write permission on the API key, according to the HTTP method. Catalog wallets must also be enabled for the organization.

```
lago v2 contract-wallet-alerts update <contract_external_id> <wallet_code> <code> [flags]
```

### Examples

```
  lago v2 contract-wallet-alerts update <contract_external_id> <wallet_code> <code> --input @payload.json
  lago v2 contract-wallet-alerts update <contract_external_id> <wallet_code> <code> --input @payload.json --output json  # full resource
```

### Options

```
      --contract-code string   Code of the contract to select. Required when multiple contracts share the external ID, including canceled and terminated contracts. Otherwise, it can be omitted. Omitting it when the external ID is ambiguous returns 422 value_is_mandatory on contract_code; a blank value returns 422 value_is_invalid.
  -h, --help                   help for update
      --input string           Complete JSON request body or @file.json
      --name string            Alert name.
      --thresholds string      Complete threshold list, in whole cents. balance alerts cannot have negative threshold lines. Ongoing balance thresholds can be negative.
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

* [lago v2 contract-wallet-alerts](lago_v2_contract-wallet-alerts)	 - Manage Lago contract wallet alerts
