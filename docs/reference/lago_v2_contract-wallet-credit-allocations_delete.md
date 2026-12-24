## lago v2 contract-wallet-credit-allocations delete

Delete a credit allocation

### Synopsis

Deletes a credit allocation of a contract wallet. Returns it with its `deleted_at`. The credit already added stays in the wallet. The contract must be in `draft`, `pending` or `active` status (403 `contract_not_live` otherwise), and the wallet not terminated (403 `wallet_terminated` otherwise).

Requires the product catalog and catalog wallets to be enabled for the organization, and `contract_wallet` write permission on the API key.

```
lago v2 contract-wallet-credit-allocations delete <contract_external_id> <wallet_code> <code> [flags]
```

### Examples

```
  lago v2 contract-wallet-credit-allocations delete <contract_external_id> <wallet_code> <code>
  lago v2 contract-wallet-credit-allocations delete <contract_external_id> <wallet_code> <code> --output json  # full resource
```

### Options

```
      --contract-code string   Code of the contract to use when several contracts share the external ID, counting contracts of every status. Required in that case, and optional otherwise. Without it, an ambiguous external ID returns a 422 'value_is_mandatory' error on 'contract_code'. A blank value returns a 422 'value_is_invalid' error.
  -h, --help                   help for delete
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
