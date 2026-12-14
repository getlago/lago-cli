## lago v2 contract-alerts create

Create a contract alert

### Synopsis

Creates a usage alert on the contract. The alert watches the usage of every metered product on the contract, of one product or of one product filter, and sends `alert.triggered` when the usage crosses one of its thresholds. Lago evaluates the usage of the active contract with this `external_id` only. A new alert is evaluated soon after its creation, so a usage already above a threshold triggers it without waiting for a new event.

The contract must be `draft`, `pending` or `active` (403 `contract_not_live`), and a rate card of the contract must price the product and the product filter of the scope (404 `resource_not_found`). A contract has one alert per type and scope: a second one returns 422 `alert_already_exists`. Validation errors name the field of the request, such as `scope[0].product_filter_codes` or `thresholds[1].value`.

Requires a premium license, the product catalog to be enabled, and `alert` write permission on the API key.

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
      --alert-type string   Type of the contract alert.

                            - 'usage_amount': usage amount, before taxes, in cents of the contract currency.
                            - 'usage_units': usage units of one product or product filter.; one of: usage_amount, usage_units
      --code string         Code of the alert, unique among the alerts of the contract. It cannot change after creation. The code of a deleted alert can be used again.
  -h, --help                help for create
      --input string        Complete JSON request body or @file.json
      --name string         Display name of the alert, sent as 'alert_name' in its webhooks. 'null' leaves it unnamed.
      --scope string        Part of the contract that the alert watches. Send an empty list to watch the usage of every metered product of the contract, which only 'usage_amount' alerts support. Send one entry to watch one product or one product filter, which 'usage_units' alerts require (422 'product_required_for_units' otherwise). A contract has one alert per type and scope (422 'alert_already_exists'). It cannot change after creation.
      --thresholds string   Thresholds of the alert, from 1 to 20, with at most one recurring threshold. The alert triggers when the usage crosses one of them.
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
