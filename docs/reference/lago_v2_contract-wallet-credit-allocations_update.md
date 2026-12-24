## lago v2 contract-wallet-credit-allocations update

Update a credit allocation

### Synopsis

Updates a credit allocation of a contract wallet. Send only the fields to change. The contract must be in `draft`, `pending` or `active` status (403 `contract_not_live` otherwise), and the wallet not terminated (403 `wallet_terminated` otherwise).

Requires the product catalog and catalog wallets to be enabled for the organization, and `contract_wallet` write permission on the API key.

```
lago v2 contract-wallet-credit-allocations update <contract_external_id> <wallet_code> <code> [flags]
```

### Examples

```
  lago v2 contract-wallet-credit-allocations update <contract_external_id> <wallet_code> <code> --input @payload.json
  lago v2 contract-wallet-credit-allocations update <contract_external_id> <wallet_code> <code> --input @payload.json --output json  # full resource
```

### Options

```
      --billing-cycles string                        Number of billing cycles that grant the credit. When 'null', there is no limit. Refused for an 'ongoing_balance' allocation.
      --code string                                  Code of the credit allocation. On a plan wallet, it cannot change while the plan has a contract that is not canceled (422 'plan_locked'). On a contract wallet, a value other than the current one returns a 422 'value_cannot_be_changed' error.
      --contract-code string                         Code of the contract to use when several contracts share the external ID, counting contracts of every status. Required in that case, and optional otherwise. Without it, an ambiguous external ID returns a 422 'value_is_mandatory' error on 'contract_code'. A blank value returns a 422 'value_is_invalid' error.
      --credit-amount string                         Credit to add each time, in units of the wallet currency, sent as a decimal string. It must be above 0 and have no more decimals than the currency.
  -h, --help                                         help for update
      --input string                                 Complete JSON request body or @file.json
      --invoice-requires-successful-payment string   Whether the invoice of each purchase waits for its payment before it is finalized. In both cases, the credit is added only once the invoice is paid. Refused for a 'billing_cycle' allocation.
      --priority string                              Spending priority of the credit within the wallet, from 1 (highest) to 50 (lowest).
      --purchase-amount-cents string                 Price of the credit added each time, in cents of the wallet currency. When 0, the credit is free. Refused for a 'billing_cycle' allocation.
      --threshold-credits string                     Ongoing balance at which Lago adds the credit, in units of the wallet currency, sent as a decimal string of 0 or more. Refused for a 'billing_cycle' allocation.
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

* [lago v2 contract-wallet-credit-allocations](lago_v2_contract-wallet-credit-allocations)	 - Manage Lago contract wallet credit allocations
