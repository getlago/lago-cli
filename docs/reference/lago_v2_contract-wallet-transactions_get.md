## lago v2 contract-wallet-transactions get

Retrieve a contract wallet transaction

### Synopsis

Returns one transaction belonging to the wallet. Requires the product catalog to be enabled and wallet_transaction read or write permission on the API key, according to the HTTP method. Catalog wallets must also be enabled for the organization.

```
lago v2 contract-wallet-transactions get <contract_external_id> <wallet_code> <id> [flags]
```

### Examples

```
  lago v2 contract-wallet-transactions get <contract_external_id> <wallet_code> <id>
```

### Options

```
      --contract-code string      Code of the contract to select. Required when multiple contracts share the external ID, including canceled and terminated contracts. Otherwise, it can be omitted. Omitting it when the external ID is ambiguous returns 422 value_is_mandatory on contract_code; a blank value returns 422 value_is_invalid.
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
