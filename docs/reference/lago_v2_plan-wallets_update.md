## lago v2 plan-wallets update

Update a wallet

### Synopsis

Updates a wallet template of a catalog plan. Send only the fields to change. `tax_codes`, `scope` and `metadata` replace their current values. Contracts hold their own copy of the wallet, so the change reaches only contracts created on the plan or moved to it afterwards. The code cannot change while the plan has a contract that is not canceled. Lago sends the `plan_wallet.updated` webhook when a setting changes.

Requires the product catalog and catalog wallets to be enabled for the organization, and `plan_wallet` write permission on the API key.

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
      --code string                      Code of the wallet template, unique within the plan. Cannot change while the plan has a contract that is not canceled.
      --currency string                  Currency of the wallet, as a three-letter ISO 4217 code. Must be the currency of the plan.
  -h, --help                             help for update
      --input string                     Complete JSON request body or @file.json
      --invoice-display-name string      Name of the wallet on credit purchase invoices. When empty, invoices show 'name'.
      --metadata string                  Metadata of the wallet template, as key and value pairs. Up to 50 keys of at most 100 characters each. An object replaces all current keys, and 'null' removes the metadata. Omit it to keep the current keys.
      --name string                      Name of the wallet. Credit purchase invoices show it when 'invoice_display_name' is empty.
      --priority string                  Spending priority of the wallet, from 1 (highest) to 50 (lowest).
      --scope string                     Complete list of the fees that the wallet can pay. It replaces the current scope, and an empty list removes it. When 'null' or omitted, the scope stays.
      --tax-application string           When credit purchases are taxed. 'tax_on_purchase' taxes the invoice of each credit purchase. 'tax_on_consumption' bills credit purchases without tax.; one of: tax_on_consumption, tax_on_purchase
      --tax-codes string                 Complete list of tax codes for credit purchases of a 'tax_on_purchase' wallet. It replaces the current taxes, and an empty list removes them, so purchases use the taxes of the contract, then of the plan, then of the customer, then of the billing entity. When 'null' or omitted, the taxes stay. An unknown code returns a 404 error.
      --top-up-max-amount-cents string   Maximum 'purchase_amount_cents' of a top-up, in cents of the wallet currency, or 'null' for no maximum. Must be at least 'top_up_min_amount_cents' when both are set. Credit added by credit allocations is not limited.
      --top-up-min-amount-cents string   Minimum 'purchase_amount_cents' of a top-up, in cents of the wallet currency, or 'null' for no minimum. Free credit counts as 0, so a wallet with a minimum refuses it unless the top-up sets 'ignore_top_up_limits' to 'true'. Credit added by credit allocations is not limited.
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
