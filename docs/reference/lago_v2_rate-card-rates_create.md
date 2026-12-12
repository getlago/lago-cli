## lago v2 rate-card-rates create

Create rate

### Synopsis

Adds a rate to the card. Only the first rate can start in the past, and only if no non-canceled contract uses the card directly or through its plan. For this first rate, omitting `effective_from` sets it to January 1, 1970 UTC. Otherwise supply a unique start date of today or later, after any active rate. You can insert a rate before a scheduled rate. Lago updates billing schedules in the background and sends the `rate_card_rate.created` webhook.

Requires the product catalog to be enabled and `rate_card` write permission on the API key.

```
lago v2 rate-card-rates create <rate_card_code> [flags]
```

### Examples

```
  lago v2 rate-card-rates create <rate_card_code> --input @payload.json
  lago v2 rate-card-rates create <rate_card_code> --input @payload.json --output json  # full resource
```

### Options

```
      --applied-pricing-unit-conversion-rate string   Value in the card currency of one pricing unit, sent as a decimal string. Required when the card has an 'applied_pricing_unit_code'.
      --billing-interval-count string                 Number of 'billing_interval_unit' units in one billing period of the rate, at least 1. For example, 3 with 'month' bills every quarter. Defaults to 1 on creation.
      --billing-interval-unit string                  Unit of the billing period of the rate. Combine it with 'billing_interval_count'. Required on creation.; one of: day, week, month, year
      --code string                                   Unique code of the rate within its rate card. The rate endpoints refer to the rate by this code. Letters, digits, '_', '-' and '.' are allowed. Required on creation. On update, it cannot change once the card is applied to a plan or a contract.
      --effective-from string                         Date or timestamp when the rate starts. For the first rate, if no non-canceled contract uses the card directly or through its plan, the earliest start is January 1, 1970 UTC. Omitting the value or sending null or an empty string sets it to that date. Otherwise, supply a start of today or later in the organization’s timezone, after any active rate. Each start must be unique on the card. For arrears billing, Lago uses the start of the day.
  -h, --help                                          help for create
      --input string                                  Complete JSON request body or @file.json
      --min-amount-cents string                       Minimum amount, in cents, that the rate bills per billing period. When the fees fall short, Lago bills the difference. A positive value requires 'arrears' billing. Defaults to 0 on creation.
      --rate-model string                             Pricing model of the rate, configured by 'rate_properties'. 'standard' prices each unit, 'package' prices groups of units, 'graduated' prices each tier of units at its own price, 'volume' prices all units at the price of the tier the total falls in, 'percentage' and 'graduated_percentage' bill a percentage of the amount, 'custom' bills the result of a custom aggregation, and 'dynamic' bills the amount sent on each event. A 'fixed' product accepts 'standard', 'graduated' and 'volume' only. 'volume' is refused with 'advance' billing, and 'dynamic' needs a 'sum_agg' metric. With proration, only 'standard' is allowed in 'advance', and 'standard', 'graduated' or 'volume' in 'arrears'.; one of: standard, graduated, package, percentage, volume, graduated_percentage, custom, dynamic
      --rate-properties string                        Price settings of the rate, read according to 'rate_model'. 'standard' needs 'amount'. 'package' needs 'amount', 'package_size' and 'free_units'. 'percentage' needs 'rate' and accepts the other percentage fields. 'graduated', 'volume' and 'graduated_percentage' need their matching list of tiers. 'custom' and 'dynamic' need no field. Each tier list gives upper bounds only, and Lago derives the lower bounds. Sending 'pricing_group_keys' on a rate returns 422 with 'not_allowed_on_rate' on that field.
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

* [lago v2 rate-card-rates](lago_v2_rate-card-rates)	 - Manage Lago rate card rates
