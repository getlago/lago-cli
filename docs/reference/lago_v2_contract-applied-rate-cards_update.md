## lago v2 contract-applied-rate-cards update

Update applied rate card

### Synopsis

Updates the units, billing anchor or billing scope of a rate card applied to a `draft` or `pending` contract. Send only the fields to change: omitted fields keep their value. PUT and PATCH behave the same. A new `billing_anchor_date` or `billing_scope` recomputes the billing schedule of the rate card. Other contracts return 422 `contract_locked`. Lago sends `contract_rate_card.updated`.

Requires the product catalog to be enabled and `contract_rate_card` write permission on the API key.

```
lago v2 contract-applied-rate-cards update <contract_external_id> <code> [flags]
```

### Examples

```
  lago v2 contract-applied-rate-cards update <contract_external_id> <code> --input @payload.json
  lago v2 contract-applied-rate-cards update <contract_external_id> <code> --input @payload.json --output json  # full resource
```

### Options

```
      --billing-anchor-date string   Date that the billing cycles of the rate card align to. A new date recomputes the billing schedule of the rate card. 'null' returns 422 'value_is_invalid': omit the field to keep the current anchor.
      --billing-scope string         How Lago bills a billing cycle during which the rate of the rate card changes: 'cycle' bills the whole cycle at once, 'segment' bills each part between two rate changes on its own date. A new scope recomputes the billing schedule of the rate card. Omit the field to keep the current scope.; one of: cycle, segment
      --contract-code string         Code of the contract to use when several contracts share the external ID, counting contracts of every status. Required in that case, and optional otherwise. Without it, an ambiguous external ID returns a 422 'value_is_mandatory' error on 'contract_code'. A blank value returns a 422 'value_is_invalid' error.
  -h, --help                         help for update
      --input string                 Complete JSON request body or @file.json
      --units string                 Quantity to bill for a fixed product, sent as a decimal string, 0 or more. 'null' removes the quantity, so the rate card bills 0 units. Metered products bill their usage instead.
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

* [lago v2 contract-applied-rate-cards](lago_v2_contract-applied-rate-cards)	 - Manage Lago contract applied rate cards
