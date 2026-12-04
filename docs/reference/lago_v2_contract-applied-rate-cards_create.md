## lago v2 contract-applied-rate-cards create

Create applied rate card

### Synopsis

Attaches a rate card in the same currency. Only one rate card may price each product/filter combination. Only pending contracts can be edited.
Requires the product catalog to be enabled and contract_rate_card write permission on the API key.

```
lago v2 contract-applied-rate-cards create <contract_external_id> [flags]
```

### Examples

```
  lago v2 contract-applied-rate-cards create <contract_external_id> --input @payload.json
  lago v2 contract-applied-rate-cards create <contract_external_id> --input @payload.json --output json  # full resource
```

### Options

```
      --billing-anchor-date string   Billing anchor for this applied card. Defaults to the contract anchor.
      --billing-scope string         Groups priced segments within a billing cycle or bills each segment separately. Defaults to cycle.; one of: cycle, segment
      --contract-code string         Code of the contract to select. Required when multiple contracts share the external ID, including canceled and terminated contracts. Otherwise, it can be omitted. Omitting it when the external ID is ambiguous returns 422 value_is_mandatory on contract_code; a blank value returns 422 value_is_invalid.
  -h, --help                         help for create
      --input string                 Complete JSON request body or @file.json
      --rate-card-code string        Code of the rate card to attach.
      --rate-phases string           Complete phase sequence with positions exactly 1 through the number of phases. Omitted or null creates one default indefinite phase. An explicit empty list is rejected.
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
