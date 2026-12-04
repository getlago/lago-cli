## lago v2 contract-applied-rate-cards update

Update applied rate card

### Synopsis

PUT and PATCH both accept partial updates. Omitted fields are unchanged.
Only pending contracts can be edited.
Requires the product catalog to be enabled and contract_rate_card write permission on the API key.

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
      --billing-anchor-date string   Billing anchor for this applied card. Null is rejected. Omit the field to keep the current anchor.
      --billing-scope string         Groups priced segments within a billing cycle or bills each segment separately. Omit the field to keep the current scope.; one of: cycle, segment
      --contract-code string         Code of the contract to select. Required when multiple contracts share the external ID, including canceled and terminated contracts. Otherwise, it can be omitted. Omitting it when the external ID is ambiguous returns 422 value_is_mandatory on contract_code; a blank value returns 422 value_is_invalid.
  -h, --help                         help for update
      --input string                 Complete JSON request body or @file.json
      --units string                 Quantity for fixed pricing. Null uses the default quantity. Sent as a decimal string.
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
