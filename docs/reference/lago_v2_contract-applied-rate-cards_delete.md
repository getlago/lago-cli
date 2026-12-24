## lago v2 contract-applied-rate-cards delete

Delete applied rate card

### Synopsis

Removes the rate card from a `draft` or `pending` contract, with its rate phases and their rate overrides. The response returns the removed applied rate card, with `deleted_at` set. Other contracts return 422 `contract_locked`. A rate card whose product or product filter is used by a `billing_cycle` credit allocation of the contract's wallets returns 422 `attached_to_credit_allocations`: delete the allocation first. Lago sends `contract_rate_card.deleted`.

Requires the product catalog to be enabled and `contract_rate_card` write permission on the API key.

```
lago v2 contract-applied-rate-cards delete <contract_external_id> <code> [flags]
```

### Examples

```
  lago v2 contract-applied-rate-cards delete <contract_external_id> <code>
  lago v2 contract-applied-rate-cards delete <contract_external_id> <code> --output json  # full resource
```

### Options

```
      --contract-code string   Code of the contract to use when several contracts share the external ID, counting contracts of every status. Required in that case, and optional otherwise. Without it, an ambiguous external ID returns a 422 'value_is_mandatory' error on 'contract_code'. A blank value returns a 422 'value_is_invalid' error.
  -h, --help                   help for delete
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
