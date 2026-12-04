## lago v2 contract-rate-phases list

List contract rate phases

### Synopsis

Returns the complete list without cursor metadata.
Phases are returned in position order.
Requires the product catalog to be enabled and contract_rate_card read permission on the API key.

```
lago v2 contract-rate-phases list <contract_external_id> <applied_rate_card_code> [flags]
```

### Examples

```
  lago v2 contract-rate-phases list <contract_external_id> <applied_rate_card_code>
```

### Options

```
      --contract-code string      Code of the contract to select. Required when multiple contracts share the external ID, including canceled and terminated contracts. Otherwise, it can be omitted. Omitting it when the external ID is ambiguous returns 422 value_is_mandatory on contract_code; a blank value returns 422 value_is_invalid.
  -h, --help                      help for list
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

* [lago v2 contract-rate-phases](lago_v2_contract-rate-phases)	 - Manage Lago contract rate phases
