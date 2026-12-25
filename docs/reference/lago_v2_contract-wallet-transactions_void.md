## lago v2 contract-wallet-transactions void

Void a contract wallet transaction

### Synopsis

Removes the credit that an inbound transaction has left, or the part of it set by `credit_amount`. Returns the new outbound transaction with the reason `void`. Lago sends the `contract_wallet_transaction.created` webhook for the new outbound transaction, and `contract_wallet.updated` for the new balance.

`external_id` makes the request safe to retry: the same request returns the first void, and another request with the same `external_id` returns a 422 `value_already_exists` error.

A transaction that is not inbound and settled returns a 403 `wallet_transaction_not_spendable` error, one with no credit left a 403 `wallet_transaction_empty` error, and a terminated wallet a 403 `wallet_terminated` error. A `credit_amount` above the credit left returns a 422 `exceeds_remaining_credit` error.

Requires the product catalog and catalog wallets to be enabled for the organization, and `contract_wallet` write permission on the API key.

```
lago v2 contract-wallet-transactions void <contract_external_id> <wallet_code> <id> [flags]
```

### Examples

```
  lago v2 contract-wallet-transactions void <contract_external_id> <wallet_code> <id> --input @payload.json
  lago v2 contract-wallet-transactions void <contract_external_id> <wallet_code> <id> --input @payload.json --output json  # full resource
```

### Options

```
      --contract-code string   Code of the contract to use when several contracts share the external ID, counting contracts of every status. Required in that case, and optional otherwise. Without it, an ambiguous external ID returns a 422 'value_is_mandatory' error on 'contract_code'. A blank value returns a 422 'value_is_invalid' error.
      --credit-amount string   Credit to remove, in units of the wallet currency, sent as a decimal string. It must be above 0 and have no more decimals than the currency. When omitted, all the credit left is removed.
      --external-id string     Your ID for the void, unique among the transactions of the wallet. Send the same value to retry a request safely.
  -h, --help                   help for void
      --input string           Complete JSON request body or @file.json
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
