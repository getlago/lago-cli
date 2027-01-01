## lago v2 plan-applied-rate-cards update

Update applied rate card

### Synopsis

Updates the `units` of a rate card attached to a catalog plan. Use the rate phase endpoints to change its phases. Lago sends a `plan_rate_card.updated` webhook.

Returns a 422 `plan_locked` error while a contract that is not canceled follows the plan (`sync_from_plan: true`).

Requires the product catalog to be enabled and `plan_rate_card` write permission on the API key.

```
lago v2 plan-applied-rate-cards update <plan_code> <code> [flags]
```

### Examples

```
  lago v2 plan-applied-rate-cards update <plan_code> <code> --input @payload.json
  lago v2 plan-applied-rate-cards update <plan_code> <code> --input @payload.json --output json  # full resource
```

### Options

```
  -h, --help           help for update
      --input string   Complete JSON request body or @file.json
      --units string   Number of units of a fixed product that contracts on the plan bill, sent as a decimal string. Must be 0 or more. 'null' removes the quantity, and a fixed product without a quantity bills 0 units. Metered products ignore it.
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
