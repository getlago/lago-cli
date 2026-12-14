## lago v2 contract-wallets delete

Delete a wallet

### Synopsis

Deletes a wallet of a contract, with its alerts. Returns the deleted wallet with its `deleted_at`.

The contract must be in `draft`, `pending` or `active` status, or the request returns a 403 `contract_not_live` error. A wallet with a positive balance, or with an inbound transaction that is not settled, returns a 403 `wallet_holds_credit` error. A wallet with credit allocations returns a 403 `wallet_has_credit_allocations` error.

Requires the product catalog and catalog wallets to be enabled for the organization, and `contract_wallet` write permission on the API key.

```
lago v2 contract-wallets delete <contract_external_id> <code> [flags]
```

### Examples

```
  lago v2 contract-wallets delete <contract_external_id> <code>
  lago v2 contract-wallets delete <contract_external_id> <code> --output json  # full resource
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

* [lago v2 contract-wallets](lago_v2_contract-wallets)	 - Manage Lago contract wallets
