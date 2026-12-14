## lago v2 contract-wallet-alerts update

Update a wallet alert

### Synopsis

Updates the name or the thresholds of a contract wallet alert. Send only the fields to change. `thresholds` replaces the whole list. Sending `code` or `alert_type` returns a 422 `value_cannot_be_changed` error.

The contract must be in `draft`, `pending` or `active` status, or the request returns a 403 `contract_not_live` error. A terminated wallet returns a 403 `wallet_alerts_read_only` error.

Requires the product catalog and catalog wallets to be enabled for the organization, and `alert` write permission on the API key.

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
      --contract-code string   Code of the contract to use when several contracts share the external ID, counting contracts of every status. Required in that case, and optional otherwise. Without it, an ambiguous external ID returns a 422 'value_is_mandatory' error on 'contract_code'. A blank value returns a 422 'value_is_invalid' error.
  -h, --help                   help for update
      --input string           Complete JSON request body or @file.json
      --name string            Name of the alert.
      --thresholds string      Complete list of thresholds, from 1 to 20, which replaces the current list. Values are in whole cents of the wallet currency. A 'balance' alert cannot have a threshold below 0, including the first step of a recurring threshold. An 'ongoing_balance' alert accepts negative values.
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
