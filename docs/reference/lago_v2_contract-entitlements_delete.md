## lago v2 contract-entitlements delete

Delete an entitlement

### Synopsis

Removes a feature from the contract and returns the entitlement as it applied before the removal. When the plan grants the feature, the contract stops using it and the plan does not change. A feature that does not apply to the contract returns 404.

Only a `draft`, `pending` or `active` contract can change (422 `contract_not_editable`). Pagination and `expands[]` parameters are rejected. Lago sends `contract_entitlement.deleted` when entitlement events are enabled for the organization.

Requires the product catalog to be enabled and `contract` write permission on the API key.

```
lago v2 contract-entitlements delete <contract_external_id> <feature_code> [flags]
```

### Examples

```
  lago v2 contract-entitlements delete <contract_external_id> <feature_code>
  lago v2 contract-entitlements delete <contract_external_id> <feature_code> --output json  # full resource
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

* [lago v2 contract-entitlements](lago_v2_contract-entitlements)	 - Manage Lago contract entitlements
