## lago v2 contract-entitlements list

List all entitlements

### Synopsis

Returns the feature entitlements that apply to the contract: those of its plan, merged with the overrides and additions of the contract, minus the features and values removed from the contract. The list is not paginated and has no `meta`: pagination parameters return a 400 error. A `contract_code` that is not a non-empty string returns a 422 `value_is_invalid` error on `contract_code`. Several contracts that share the `external_id` without `contract_code` return a 422 `value_is_mandatory` error on `contract_code`.

Entitlements are listed newest first, by the creation time of the plan or contract entitlement that grants them. The values of each entitlement are listed newest privilege first. Ties are broken by Lago ID.

Requires the product catalog to be enabled and `contract` read permission on the API key.

```
lago v2 contract-entitlements list <contract_external_id> [flags]
```

### Examples

```
  lago v2 contract-entitlements list <contract_external_id>
```

### Options

```
      --contract-code string      Code of the contract to use when several contracts share the external ID, counting contracts of every status. Required in that case, and optional otherwise. Without it, an ambiguous external ID returns a 422 'value_is_mandatory' error on 'contract_code'. A blank value returns a 422 'value_is_invalid' error.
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

* [lago v2 contract-entitlements](lago_v2_contract-entitlements)	 - Manage Lago contract entitlements
