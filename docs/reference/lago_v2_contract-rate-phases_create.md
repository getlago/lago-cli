## lago v2 contract-rate-phases create

Create rate phase

### Synopsis

Adds a rate phase to a rate card applied to a `draft` or `pending` contract. Other contracts return 422 `contract_locked`. A phase lasts `billing_interval_cycle_count` billing cycles, and its `rate_override`, when set, replaces the price of the rate card during those cycles.

The phase is inserted at `position`, and the later phases move down by one. Without `position`, it is added last, or just before the last phase when it has a `billing_interval_cycle_count`. Only the last phase is indefinite, without `billing_interval_cycle_count`: a request that breaks this returns 422 `indefinite_phase_must_be_last` or `last_phase_must_be_indefinite`. Lago sends `contract_rate_card.updated`.

Requires the product catalog to be enabled and `contract_rate_card` write permission on the API key.

```
lago v2 contract-rate-phases create <contract_external_id> <applied_rate_card_code> [flags]
```

### Examples

```
  lago v2 contract-rate-phases create <contract_external_id> <applied_rate_card_code> --input @payload.json
  lago v2 contract-rate-phases create <contract_external_id> <applied_rate_card_code> --input @payload.json --output json  # full resource
```

### Options

```
      --billing-interval-cycle-count string   Number of billing cycles the phase lasts, at the billing interval of its rate override or of the rate. Every phase needs a count except the last one, which has 'null' and lasts indefinitely.
      --code string                           Code of the phase, unique within the applied rate card. It identifies the phase in API paths. Letters, digits, '_', '-' and '.' are allowed, and a code made only of dots is refused.
      --contract-code string                  Code of the contract to use when several contracts share the external ID, counting contracts of every status. Required in that case, and optional otherwise. Without it, an ambiguous external ID returns a 422 'value_is_mandatory' error on 'contract_code'. A blank value returns a 422 'value_is_invalid' error.
  -h, --help                                  help for create
      --input string                          Complete JSON request body or @file.json
      --name string                           Name of the phase. Current usage reports it as 'rate_phase_name'.
      --position string                       Place of the phase in the sequence, starting at 1. Phases run one after the other in position order, and positions have no gaps.
      --rate-override string                  Pricing that replaces the rate of the rate card during this phase. When 'null' or omitted on create, the phase uses the rate of the rate card. On update, an object replaces the current override and 'null' removes it.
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
