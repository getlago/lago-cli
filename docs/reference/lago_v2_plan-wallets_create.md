## lago v2 plan-wallets create

Create a wallet

### Synopsis

Creates a wallet template copied to new contracts. Catalog wallets must also be enabled for the organization. Requires the product catalog to be enabled and plan_wallet read or write permission on the API key, according to the HTTP method.

```
lago v2 plan-wallets create <plan_code> [flags]
```

### Examples

```
  lago v2 plan-wallets create <plan_code> --input @payload.json
  lago v2 plan-wallets create <plan_code> --input @payload.json --output json  # full resource
```

### Options

```
      --applies-to string                Fee selectors that limit which fees the wallet pays. Omitted, null, an empty object or an empty include list allows every fee.
      --code string                      Wallet code, unique within its plan or contract.
      --currency string                  Currency as an ISO 4217 code. Must match the plan or contract currency.
  -h, --help                             help for create
      --input string                     Complete JSON request body or @file.json
      --invoice-display-name string      Wallet name displayed on invoices.
      --metadata string                  Metadata keys and values. Omitted or null creates the wallet without metadata.
      --name string                      Wallet name.
      --priority string                  Spending priority, from 1 (highest) to 50 (lowest). Omitted or null defaults to 50.
      --tax-application string           Whether tax applies when credits are purchased or consumed. Omitted or null defaults to tax_on_consumption.; one of: tax_on_consumption, tax_on_purchase,
      --tax-codes string                 Tax codes attached to the wallet, used only by tax_on_purchase wallets. Omitted, null or an empty array attaches no wallet-specific taxes. For tax_on_purchase, taxes fall back to the plan, then the customer, then the billing entity.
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
