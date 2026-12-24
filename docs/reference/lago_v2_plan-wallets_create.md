## lago v2 plan-wallets create

Create a wallet

### Synopsis

Adds a wallet template to a catalog plan. Each contract created on the plan, or moved to it, gets its own wallet copied from the template, with its taxes, selectors, metadata and alerts. The wallet currency must be the plan currency.

Requires the product catalog and catalog wallets to be enabled for the organization, and `plan_wallet` write permission on the API key.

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
      --applies-to string                Selectors that limit the fees the wallet can pay. When 'null', omitted or empty, the wallet has no selector.
      --code string                      Code of the wallet template, unique within the plan. Contract wallets copied from it keep this code. Letters, digits, '_', '-' and '.' are allowed, and a code made only of dots is refused.
      --currency string                  Currency of the wallet, as a three-letter ISO 4217 code. Must be the currency of the plan.
  -h, --help                             help for create
      --input string                     Complete JSON request body or @file.json
      --invoice-display-name string      Name of the wallet on credit purchase invoices. When empty, invoices show 'name'.
      --metadata string                  Metadata of the wallet template, as key and value pairs. Up to 50 keys of at most 100 characters each. When 'null' or omitted, the template has no metadata.
      --name string                      Name of the wallet. Credit purchase invoices show it when 'invoice_display_name' is empty.
      --priority string                  Spending priority of the wallet, from 1 (highest) to 50 (lowest). When 'null' or omitted, defaults to 50.
      --tax-application string           When credit purchases are taxed. 'tax_on_purchase' taxes the invoice of each credit purchase. 'tax_on_consumption' bills credit purchases without tax. When 'null' or omitted, defaults to 'tax_on_consumption'.; one of: tax_on_consumption, tax_on_purchase,
      --tax-codes string                 Codes of the taxes for credit purchases of a 'tax_on_purchase' wallet. Without them, purchases use the taxes of the contract, then of the plan, then of the customer, then of the billing entity. An unknown code returns a 404 error.
      --top-up-max-amount-cents string   Maximum amount of a paid top-up, in cents of the wallet currency, or 'null' for no maximum. Must be at least 'top_up_min_amount_cents' when both are set.
      --top-up-min-amount-cents string   Minimum amount of a paid top-up, in cents of the wallet currency, or 'null' for no minimum.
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
