## lago v2 plan-wallets update

Update a wallet

### Synopsis

PUT and PATCH accept partial updates. Changes affect new contracts only. The code cannot change after the plan is attached to a contract. Supplied taxes, metadata and selectors replace their corresponding values. Catalog wallets must also be enabled for the organization. Requires the product catalog to be enabled and plan_wallet read or write permission on the API key, according to the HTTP method.

```
lago v2 plan-wallets update <plan_code> <code> [flags]
```

### Examples

```
  lago v2 plan-wallets update <plan_code> <code> --input @payload.json
  lago v2 plan-wallets update <plan_code> <code> --input @payload.json --output json  # full resource
```

### Options

```
      --applies-to string                Complete fee selector set. An empty object or empty include list clears selectors and allows every fee. Null or omission preserves existing selectors.
      --code string                      Wallet code, unique within its plan or contract.
      --currency string                  Currency as an ISO 4217 code. Must match the plan or contract currency.
  -h, --help                             help for update
      --input string                     Complete JSON request body or @file.json
      --invoice-display-name string      Wallet name displayed on invoices.
      --metadata string                  Metadata keys and values. Replaces existing metadata; null clears it. Omission preserves it.
      --name string                      Wallet name.
      --priority string                  Spending priority, from 1 (highest) to 50 (lowest).
      --tax-application string           Whether tax applies when credits are purchased or consumed.; one of: tax_on_consumption, tax_on_purchase
      --tax-codes string                 Complete set of tax codes attached to the wallet, used only by tax_on_purchase wallets. An empty array removes the wallet-specific taxes, so taxes fall back to the plan, then the customer, then the billing entity. Null or omission keeps the current taxes.
      --top-up-max-amount-cents string   Maximum top-up amount in cents, or null for no maximum. Must be at least the minimum when both are set.
      --top-up-min-amount-cents string   Minimum top-up amount in cents, or null for no minimum.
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

* [lago v2 plan-wallets](lago_v2_plan-wallets)	 - Manage Lago plan wallets
