## lago v2 contract-entitlements delete-value

Reset an entitlement value

### Synopsis

Drops the contract's own value of one privilege, or its removal of the plan value, so the value follows the plan again. Returns the entitlement as it now applies to the contract. A feature that does not apply to the contract, an unknown privilege, or a privilege without a contract value or removal returns a 404 error. For a feature that only the contract grants, the value is dropped and the feature stays on the contract. The same applies to every feature of a contract that does not follow its plan (`sync_from_plan: false`): no value comes back from the plan.

Only a `draft`, `pending` or `active` contract can change (422 `contract_not_editable` on `base`). A `contract_code` that is not a non-empty string returns a 422 `value_is_invalid` error on `contract_code`, and several contracts sharing the `external_id` without `contract_code` a 422 `value_is_mandatory` error on `contract_code`. Pagination and `expands[]` parameters are rejected. Lago sends `contract_entitlement.updated` to the webhook endpoints of the organization.

Requires the product catalog to be enabled and `contract` write permission on the API key.

```
lago v2 contract-entitlements delete-value <contract_external_id> <feature_code> <privilege_code> [flags]
```

### Examples

```
  lago v2 contract-entitlements delete-value <contract_external_id> <feature_code> <privilege_code>
  lago v2 contract-entitlements delete-value <contract_external_id> <feature_code> <privilege_code> --output json  # full resource
```

### Options

```
      --contract-code string   Code of the contract to use when several contracts share the external ID, counting contracts of every status. Required in that case, and optional otherwise. Without it, an ambiguous external ID returns a 422 'value_is_mandatory' error on 'contract_code'. A blank value returns a 422 'value_is_invalid' error.
  -h, --help                   help for delete-value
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
