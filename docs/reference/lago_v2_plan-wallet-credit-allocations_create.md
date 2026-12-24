## lago v2 plan-wallet-credit-allocations create

Create a credit allocation

### Synopsis

Adds a credit allocation to a plan wallet. Contract wallets already copied from the template do not change.

Requires the product catalog and catalog wallets to be enabled for the organization, and `plan_wallet` write permission on the API key.

```
lago v2 plan-wallet-credit-allocations create <plan_code> <wallet_code> [flags]
```

### Examples

```
  lago v2 plan-wallet-credit-allocations create <plan_code> <wallet_code> --input @payload.json
  lago v2 plan-wallet-credit-allocations create <plan_code> <wallet_code> --input @payload.json --output json  # full resource
```

### Options

```
      --billing-cycles string                        Number of billing cycles that grant the credit. When 'null' or omitted, there is no limit. Refused for an 'ongoing_balance' allocation.
      --code string                                  Code of the credit allocation, unique within the wallet. Letters, digits, '_', '-' and '.' are allowed, and a code made only of dots is refused.
      --credit-amount string                         Credit to add each time, in units of the wallet currency, sent as a decimal string. It must be above 0 and have no more decimals than the currency.
  -h, --help                                         help for create
      --input string                                 Complete JSON request body or @file.json
      --invoice-requires-successful-payment string   Whether the invoice of each purchase waits for its payment before it is finalized. In both cases, the credit is added only once the invoice is paid. Required for an 'ongoing_balance' allocation. Refused for a 'billing_cycle' allocation.
      --priority string                              Spending priority of the credit within the wallet, from 1 (highest) to 50 (lowest).
      --product-code string                          Code of the product whose billing cycles grant the credit. Required for a 'billing_cycle' allocation and refused for the other. A rate card of the plan or contract must price the product (422 'product_not_priced' otherwise). It cannot change later.
      --product-filter-code string                   Code of a filter of 'product_code', to follow the billing cycles of this filter. Accepted only for a 'billing_cycle' allocation. A rate card of the plan or contract must price the filter (422 'product_filter_not_priced' otherwise). It cannot change later.
      --purchase-amount-cents string                 Price of the credit added each time, in cents of the wallet currency. When 0, the credit is free. Required for an 'ongoing_balance' allocation. Refused for a 'billing_cycle' allocation.
      --threshold-credits string                     Ongoing balance at which Lago adds the credit, in units of the wallet currency, sent as a decimal string of 0 or more. Required for an 'ongoing_balance' allocation. Refused for a 'billing_cycle' allocation.
      --trigger string                               When Lago adds the credit. 'billing_cycle' grants free credit at each billing cycle of 'product_code', and 'ongoing_balance' adds credit when the ongoing balance falls to 'threshold_credits'. A wallet holds at most one 'ongoing_balance' allocation. It cannot change later.; one of: billing_cycle, ongoing_balance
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

* [lago v2 plan-wallet-credit-allocations](lago_v2_plan-wallet-credit-allocations)	 - Manage Lago plan wallet credit allocations
