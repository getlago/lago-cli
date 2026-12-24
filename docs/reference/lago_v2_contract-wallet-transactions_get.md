## lago v2 contract-wallet-transactions get

Retrieve a contract wallet transaction

### Synopsis

Retrieves a transaction of a contract wallet. A transaction of another wallet returns a 404 error. Request `expands[]=metadata` to include its metadata.

Requires the product catalog and catalog wallets to be enabled for the organization, and `contract_wallet` read permission on the API key.

```
lago v2 contract-wallet-transactions get <contract_external_id> <wallet_code> <id> [flags]
```

### Examples

```
  lago v2 contract-wallet-transactions get <contract_external_id> <wallet_code> <id>
```

### Options

```
      --contract-code string      Code of the contract to use when several contracts share the external ID, counting contracts of every status. Required in that case, and optional otherwise. Without it, an ambiguous external ID returns a 422 'value_is_mandatory' error on 'contract_code'. A blank value returns a 422 'value_is_invalid' error.
      --expands string            Related records to include in the response. Any other name returns a 400 error.
  -h, --help                      help for get
      --watch                     Poll and re-render when the response changes
      --watch-interval duration   Polling interval used with --watch (default 2s)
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
