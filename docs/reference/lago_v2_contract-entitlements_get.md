## lago v2 contract-entitlements get

Retrieve a contract entitlement

### Synopsis

Retrieves the entitlement of one feature as it applies to the contract, with the privilege values in effect. A feature that does not apply to the contract (unknown, never granted, or removed from the contract) returns a 404 error. A `contract_code` that is not a non-empty string returns a 422 `value_is_invalid` error on `contract_code`, and several contracts sharing the `external_id` without `contract_code` a 422 `value_is_mandatory` error on `contract_code`. Pagination and `expands[]` parameters are rejected.

Requires the product catalog to be enabled and `contract` read permission on the API key.

```
lago v2 contract-entitlements get <contract_external_id> <feature_code> [flags]
```

### Examples

```
  lago v2 contract-entitlements get <contract_external_id> <feature_code>
```

### Options

```
      --contract-code string      Code of the contract to use when several contracts share the external ID, counting contracts of every status. Required in that case, and optional otherwise. Without it, an ambiguous external ID returns a 422 'value_is_mandatory' error on 'contract_code'. A blank value returns a 422 'value_is_invalid' error.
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

* [lago v2 contract-entitlements](lago_v2_contract-entitlements)	 - Manage Lago contract entitlements
