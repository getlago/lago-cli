## lago v2 contract-wallet-alerts create

Create a wallet alert

### Synopsis

Adds a balance alert to a contract wallet. A wallet holds at most one alert of each `alert_type`, and a second one returns a 422 `alert_already_exists` error. Thresholds that the balance has already crossed when Lago starts watching the alert do not notify.

The contract must be in `draft`, `pending` or `active` status, or the request returns a 403 `contract_not_live` error. A terminated wallet returns a 403 `wallet_alerts_read_only` error.

Requires the product catalog and catalog wallets to be enabled for the organization, and `alert` write permission on the API key.

```
lago v2 contract-wallet-alerts create <contract_external_id> <wallet_code> [flags]
```

### Examples

```
  lago v2 contract-wallet-alerts create <contract_external_id> <wallet_code> --input @payload.json
  lago v2 contract-wallet-alerts create <contract_external_id> <wallet_code> --input @payload.json --output json  # full resource
```

### Options

```
      --alert-type string      Balance to watch. 'balance' watches 'balance_cents' and 'ongoing_balance' watches 'ongoing_balance_cents'. A wallet holds at most one alert of each type, and the type cannot change later.; one of: balance, ongoing_balance
      --code string            Code of the alert, unique within the wallet. It identifies the alert in API paths and cannot change later. Letters, digits, '_', '-' and '.' are allowed, and a code made only of dots is refused.
      --contract-code string   Code of the contract to use when several contracts share the external ID, counting contracts of every status. Required in that case, and optional otherwise. Without it, an ambiguous external ID returns a 422 'value_is_mandatory' error on 'contract_code'. A blank value returns a 422 'value_is_invalid' error.
  -h, --help                   help for create
      --input string           Complete JSON request body or @file.json
      --name string            Name of the alert.
      --thresholds string      Thresholds of the alert, from 1 to 20, with values in whole cents of the wallet currency. A 'balance' alert cannot have a threshold below 0, including the first step of a recurring threshold. An 'ongoing_balance' alert accepts negative values.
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
