## lago v2 contract-rate-phases delete

Delete rate phase

### Synopsis

Deletes a rate phase of a rate card applied to a `draft` or `pending` contract, with its rate override. The later phases move up by one. Other contracts return 422 `contract_locked`. The last, indefinite phase cannot be deleted (422 `indefinite_phase_not_deletable`), nor the only phase (422 `cannot_delete_last_phase`). Lago sends `contract_rate_card.updated`.

Requires the product catalog to be enabled and `contract_rate_card` write permission on the API key.

```
lago v2 contract-rate-phases delete <contract_external_id> <applied_rate_card_code> <code> [flags]
```

### Examples

```
  lago v2 contract-rate-phases delete <contract_external_id> <applied_rate_card_code> <code>
  lago v2 contract-rate-phases delete <contract_external_id> <applied_rate_card_code> <code> --output json  # full resource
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

* [lago v2 contract-rate-phases](lago_v2_contract-rate-phases)	 - Manage Lago contract rate phases
