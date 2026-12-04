## lago v2 contracts update

Update contract

### Synopsis

PUT and PATCH both accept partial updates. Omitted fields are unchanged.
External ID, contract code, and customer are immutable. Lifecycle status determines which other fields can change: a draft is edited like a pending contract.
Requires the product catalog to be enabled and contract write permission on the API key.

```
lago v2 contracts update <external_id> [flags]
```

### Examples

```
  lago v2 contracts update <external_id> --input @payload.json
  lago v2 contracts update <external_id> --input @payload.json --output json  # full resource
```

### Options

```
      --billing-anchor-date string                                   Optional billing anchor.
      --consolidate-invoice string                                   Whether invoices can consolidate compatible contracts.
      --contract-code string                                         Code of the contract to select. Required when multiple contracts share the external ID, including canceled and terminated contracts. Otherwise, it can be omitted. Omitting it when the external ID is ambiguous returns 422 value_is_mandatory on contract_code; a blank value returns 422 value_is_invalid.
      --ended-at string                                              Optional end timestamp. Must be after the start and not already in the past.
  -h, --help                                                         help for update
      --input string                                                 Complete JSON request body or @file.json
      --invoice-custom-section-invoice-custom-section-codes string   Invoice custom section codes.
      --invoice-custom-section-skip-invoice-custom-sections string   Whether to skip invoice custom sections.
      --name string                                                  Contract name.
      --plan-code string                                             Optional plan code. Plan-less contracts use directly attached rate cards.
      --purchase-order-number string                                 Purchase order reference.
      --started-at string                                            Start timestamp. Editable on a draft or pending contract. On a pending contract, a start of today or earlier activates it; a draft stays a draft until it is published. An active contract accepts only its stored value.
      --status string                                                Accepted only when it equals the contract's current status, as when sending back a contract read from the API. Any other value answers 422 value_is_invalid, and so does null. A status changes only by publishing or deleting the contract. Since Lago v1.58.0; earlier servers ignore it.; one of: draft, pending, active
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

* [lago v2 contracts](lago_v2_contracts)	 - Manage Lago contracts
