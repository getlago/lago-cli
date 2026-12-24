## lago v2 contract-wallets get

Retrieve a wallet

### Synopsis

Retrieves a wallet of a contract, with its balances. Request `expands[]=taxes` to include its taxes, `expands[]=metadata` its metadata and `expands[]=credit_allocations` its credit allocations.

Requires the product catalog and catalog wallets to be enabled for the organization, and `contract_wallet` read permission on the API key.

```
lago v2 contract-wallets get <contract_external_id> <code> [flags]
```

### Examples

```
  lago v2 contract-wallets get <contract_external_id> <code>
```

### Options

```
      --contract-code string      Code of the contract to use when several contracts share the external ID, counting contracts of every status. Required in that case, and optional otherwise. Without it, an ambiguous external ID returns a 422 'value_is_mandatory' error on 'contract_code'. A blank value returns a 422 'value_is_invalid' error.
      --expands string            Related records to include in the response, one level deep. Repeat 'expands[]' to request several. Any other name returns a 400 error.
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

* [lago v2 contract-wallets](lago_v2_contract-wallets)	 - Manage Lago contract wallets
