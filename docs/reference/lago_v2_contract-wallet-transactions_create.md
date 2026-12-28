## lago v2 contract-wallet-transactions create

Create a top-up

### Synopsis

Adds credit to a contract wallet. With a `purchase_amount_cents` above 0, Lago invoices the purchase, and the transaction stays `pending` until the invoice is paid. Otherwise the credit is free and available at once. Lago sends the `contract_wallet_transaction.created` webhook. It also sends `contract_wallet.updated` when the credit reaches the balance: at once for free credit, or after payment for a purchase.

`external_id` makes the request safe to retry: the same request returns the first transaction, and another request with the same `external_id` returns a 422 `value_already_exists` error.

The contract must be active and not past its end, or the request returns a 403 `contract_not_active` error.

Requires the product catalog and catalog wallets to be enabled for the organization, and `contract_wallet` write permission on the API key.

```
lago v2 contract-wallet-transactions create <contract_external_id> <wallet_code> [flags]
```

### Examples

```
  lago v2 contract-wallet-transactions create <contract_external_id> <wallet_code> --input @payload.json
  lago v2 contract-wallet-transactions create <contract_external_id> <wallet_code> --input @payload.json --output json  # full resource
```

### Options

```
      --contract-code string                         Code of the contract to use when several contracts share the external ID, counting contracts of every status. Required in that case, and optional otherwise. Without it, an ambiguous external ID returns a 422 'value_is_mandatory' error on 'contract_code'. A blank value returns a 422 'value_is_invalid' error.
      --credit-amount string                         Credit to add, in units of the wallet currency, sent as a decimal string. It must be above 0 and have no more decimals than the currency.
      --external-id string                           Your ID for the top-up, unique among the transactions of the wallet. Send the same value to retry a request safely.
  -h, --help                                         help for create
      --ignore-top-up-limits string                  Whether to accept an amount outside the top-up limits of the wallet. Defaults to 'false'.
      --input string                                 Complete JSON request body or @file.json
      --invoice-requires-successful-payment string   Whether the invoice of the purchase waits for its payment before it is finalized. In both cases, the credit is added only once the invoice is paid. Defaults to 'false', and has no effect on free credit.
      --metadata string                              Metadata of the transaction, as key and value pairs. Up to 50 keys of at most 100 characters each. When 'null' or omitted, the transaction has no metadata.
      --priority string                              Spending priority of the credit within the wallet, from 1 (highest) to 50 (lowest). When 'null' or omitted, defaults to 50.
      --purchase-amount-cents string                 Price of the credit, in cents of the wallet currency. When 0 or omitted, the credit is free. It must respect 'top_up_min_amount_cents' and 'top_up_max_amount_cents' of the wallet, free credit included, unless 'ignore_top_up_limits' is 'true'.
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

* [lago v2 contract-wallet-transactions](lago_v2_contract-wallet-transactions)	 - Manage Lago contract wallet transactions
