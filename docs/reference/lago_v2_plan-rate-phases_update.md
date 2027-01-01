## lago v2 plan-rate-phases update

Update rate phase

### Synopsis

Updates a pricing phase of a rate card attached to a catalog plan. Send only the fields to change. A new `position` moves the phase and shifts the phases in between. The last, indefinite phase stays last. A `rate_override` object replaces the current override, and `null` removes it. Lago sends a `plan_rate_card.updated` webhook.

Returns a 422 `plan_locked` error while a contract that is not canceled follows the plan (`sync_from_plan: true`).

Requires the product catalog to be enabled and `plan_rate_card` write permission on the API key.

```
lago v2 plan-rate-phases update <plan_code> <applied_rate_card_code> <code> [flags]
```

### Examples

```
  lago v2 plan-rate-phases update <plan_code> <applied_rate_card_code> <code> --input @payload.json
  lago v2 plan-rate-phases update <plan_code> <applied_rate_card_code> <code> --input @payload.json --output json  # full resource
```

### Options

```
      --billing-interval-cycle-count string   Number of billing cycles the phase lasts, at the billing interval of its rate override or of the rate. Every phase needs a count except the last one, which has 'null' and lasts indefinitely.
      --code string                           Code of the phase, unique within the applied rate card. It identifies the phase in API paths. Letters, digits, '_', '-' and '.' are allowed, and a code made only of dots is refused.
  -h, --help                                  help for update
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

* [lago v2 plan-rate-phases](lago_v2_plan-rate-phases)	 - Manage Lago plan rate phases
