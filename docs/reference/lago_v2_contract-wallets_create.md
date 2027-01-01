## lago v2 contract-wallets create

Create a wallet

### Synopsis

Adds a wallet to a contract. The wallet currency must be the contract currency. The contract must be in `draft`, `pending` or `active` status, or the request returns a 403 `contract_not_live` error. Lago already copies the wallet templates of the contract plan when the contract is created, so use this endpoint for additional wallets. Lago sends the `contract_wallet.created` webhook.

Requires the product catalog and catalog wallets to be enabled for the organization, and `contract_wallet` write permission on the API key.

```
lago v2 contract-wallets create <contract_external_id> [flags]
```

### Examples

```
  lago v2 contract-wallets create <contract_external_id> --input @payload.json
  lago v2 contract-wallets create <contract_external_id> --input @payload.json --output json  # full resource
```

### Options

```
      --code string                      Code of the wallet, unique within the contract. It identifies the wallet in API paths and cannot change later. Letters, digits, '_', '-' and '.' are allowed, and a code made only of dots is refused.
      --contract-code string             Code of the contract to use when several contracts share the external ID, counting contracts of every status. Required in that case, and optional otherwise. Without it, an ambiguous external ID returns a 422 'value_is_mandatory' error on 'contract_code'. A blank value returns a 422 'value_is_invalid' error.
      --credit-allocations string        Credit allocations to create with the wallet. When one is invalid, neither the wallet nor any allocation is created. When 'null' or omitted, the wallet has none.
      --currency string                  Currency of the wallet, as a three-letter ISO 4217 code. Must be the currency of the contract, and cannot change later.
  -h, --help                             help for create
      --input string                     Complete JSON request body or @file.json
      --invoice-display-name string      Name of the wallet on credit purchase invoices. When empty, invoices show 'name'.
      --metadata string                  Metadata of the wallet, as key and value pairs. Up to 50 keys of at most 100 characters each. When 'null' or omitted, the wallet has no metadata.
      --name string                      Name of the wallet. Credit purchase invoices show it when 'invoice_display_name' is empty.
      --priority string                  Spending priority of the wallet, from 1 (highest) to 50 (lowest). When 'null' or omitted, defaults to 50.
      --scope string                     Fees that the wallet can pay. When 'null', omitted or empty, the wallet is not limited to some fees. Two entries for the same target are saved once.
      --tax-application string           When credit purchases are taxed. 'tax_on_purchase' taxes the invoice of each credit purchase. 'tax_on_consumption' bills credit purchases without tax. When 'null' or omitted, defaults to 'tax_on_consumption'. Cannot change later.; one of: tax_on_consumption, tax_on_purchase,
      --tax-codes string                 Codes of the taxes for credit purchases of a 'tax_on_purchase' wallet. Without them, purchases use the taxes of the contract, then of its plan if the contract follows it, then of the customer, then of the billing entity. An unknown code returns a 404 error.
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

* [lago v2 contract-wallets](lago_v2_contract-wallets)	 - Manage Lago contract wallets
