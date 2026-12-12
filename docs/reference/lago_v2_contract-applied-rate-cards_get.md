## lago v2 contract-applied-rate-cards get

Retrieve applied rate card

### Synopsis

Returns the rate card applied to the contract, identified by its rate card code. Send `expands[]=rate_phases` to include its rate phases and their rate overrides.

Requires the product catalog to be enabled and `contract_rate_card` read permission on the API key.

```
lago v2 contract-applied-rate-cards get <contract_external_id> <code> [flags]
```

### Examples

```
  lago v2 contract-applied-rate-cards get <contract_external_id> <code>
```

### Options

```
      --contract-code string      Code of the contract to use when several contracts share the external ID, counting contracts of every status. Required in that case, and optional otherwise. Without it, an ambiguous external ID returns a 422 'value_is_mandatory' error on 'contract_code'. A blank value returns a 422 'value_is_invalid' error.
      --expands string            Related records to include in the response. Only 'rate_phases' is supported, one level deep. Any other name returns a 400 error.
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

* [lago v2 contract-applied-rate-cards](lago_v2_contract-applied-rate-cards)	 - Manage Lago contract applied rate cards
