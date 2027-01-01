## lago v2 contract-entitlements delete

Delete an entitlement

### Synopsis

Removes a feature from the contract and returns the entitlement as it applied before the removal. The contract's own values of the feature are dropped. A later grant of a plan feature starts again from the plan values, unless the contract does not follow its plan (`sync_from_plan: false`): it then gets only the values sent. When the plan grants the feature, the contract stops using it and the plan does not change. A feature that does not apply to the contract returns 404.

Only a `draft`, `pending` or `active` contract can change (422 `contract_not_editable` on `base`). A `contract_code` that is not a non-empty string returns a 422 `value_is_invalid` error on `contract_code`. Several contracts that share the `external_id` without `contract_code` return a 422 `value_is_mandatory` error on `contract_code`. Pagination and `expands[]` parameters are rejected. Lago sends `contract_entitlement.deleted` to the webhook endpoints of the organization. Two concurrent deletes of the same item return a 404 error for the second one.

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
