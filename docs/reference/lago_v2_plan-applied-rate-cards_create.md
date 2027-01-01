## lago v2 plan-applied-rate-cards create

Create applied rate card

### Synopsis

Attaches a rate card to a catalog plan. The rate card must use the plan currency, and the plan can hold only one rate card for each product and product filter pair. Send `rate_phases` to set the pricing phases in the same request. Without it, the card starts with one indefinite phase coded `default`. Lago sends a `plan_rate_card.created` webhook.

Returns a 422 `plan_locked` error while a contract that is not canceled follows the plan (`sync_from_plan: true`). Contracts copy the rate cards of their plan when they are created on it or moved to it.

Requires the product catalog to be enabled and `plan_rate_card` write permission on the API key.

```
lago v2 plan-applied-rate-cards create <plan_code> [flags]
```

### Examples

```
  lago v2 plan-applied-rate-cards create <plan_code> --input @payload.json
  lago v2 plan-applied-rate-cards create <plan_code> --input @payload.json --output json  # full resource
```

### Options

```
  -h, --help                    help for create
      --input string            Complete JSON request body or @file.json
      --rate-card-code string   Code of the rate card to attach. The rate card must use the plan currency, and the plan must not already hold a rate card for the same product and product filter. An unknown code returns a 404 error.
      --rate-phases string      Complete list of pricing phases, with positions 1 to the number of phases. Every phase except the last needs a 'billing_interval_cycle_count', and the last one must have none. When 'null' or omitted, the card gets one indefinite phase coded 'default'. An empty list is rejected.
      --units string            Number of units of a fixed product that contracts on the plan bill, sent as a decimal string. Must be 0 or more. When 'null' or omitted, a fixed product bills 0 units until a quantity is set on the contract. Metered products ignore it.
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

* [lago v2 plan-applied-rate-cards](lago_v2_plan-applied-rate-cards)	 - Manage Lago plan applied rate cards
