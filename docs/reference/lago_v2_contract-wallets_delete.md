## lago v2 contract-wallets delete

Delete a wallet

### Synopsis

Soft-deletes a wallet of a live contract only when it has no positive balance, unsettled inbound transactions or credit allocations. Catalog wallets must also be enabled for the organization. Requires the product catalog to be enabled and contract_wallet read or write permission on the API key, according to the HTTP method.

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
      --contract-code string   Code of the contract to select. Required when multiple contracts share the external ID, including canceled and terminated contracts. Otherwise, it can be omitted. Omitting it when the external ID is ambiguous returns 422 value_is_mandatory on contract_code; a blank value returns 422 value_is_invalid.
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
