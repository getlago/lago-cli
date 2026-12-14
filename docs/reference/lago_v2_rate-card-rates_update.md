## lago v2 rate-card-rates update

Update rate

### Synopsis

Updates the supplied fields. For a pending rate, you can change pricing, the billing interval, or the start date. You can edit an active rate only if no non-canceled contract uses its card directly or through its plan. For that active rate, send only `code`, `rate_properties`, or `applied_pricing_unit_conversion_rate`. Once a card is attached to any plan or contract, its rate codes are fixed. Terminated rates are read-only. Lago sends the `rate_card_rate.updated` webhook and updates affected billing schedules in the background.

Requires the product catalog to be enabled and `rate_card` write permission on the API key.

```
lago v2 rate-card-rates update <rate_card_code> <code> [flags]
```

### Examples

```
  lago v2 rate-card-rates update <rate_card_code> <code> --input @payload.json
  lago v2 rate-card-rates update <rate_card_code> <code> --input @payload.json --output json  # full resource
```

### Options

```
      --applied-pricing-unit-conversion-rate string   Value in the card currency of one pricing unit, sent as a decimal string. Required when the card has an 'applied_pricing_unit_code'.
      --billing-interval-count string                 Number of 'billing_interval_unit' units in one billing period of the rate, at least 1. For example, 3 with 'month' bills every quarter. Defaults to 1 on creation.
      --billing-interval-unit string                  Unit of the billing period of the rate. Combine it with 'billing_interval_count'. Required on creation.; one of: day, week, month, year
      --code string                                   Unique code of the rate within its rate card. The rate endpoints refer to the rate by this code. Letters, digits, '_', '-' and '.' are allowed. Required on creation. On update, it cannot change once the card is applied to a plan or a contract.
      --effective-from string                         New start of a 'pending' rate, as a date or a time. It must be today or later in the organization's timezone and after the rate in effect. Two rates of a card cannot start at the same time. Lago moves the start of a rate on an 'arrears' card to the beginning of its day.
  -h, --help                                          help for update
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
