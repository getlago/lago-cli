## lago v2 contract-entitlements create

Create a contract entitlement

### Synopsis

Grants one feature to the contract, with the values of its privileges, and returns the entitlement as it now applies to the contract. Use it to add a feature that the plan does not grant, or to restore a plan feature removed from the contract: a restored feature gets its plan values back. The values sent are pinned. The privileges left out of the request take their plan values again, and they follow later plan changes. `values` is optional. A feature that the plan does not grant can be granted without values. The values sent are pinned on the contract, even when they equal the plan value. When the contract does not follow its plan (`sync_from_plan: false`), nothing comes back from the plan: the feature gets only the values sent. Each call grants one feature: to grant several features, send one call per feature.

A feature that already applies to the contract, from the plan or from an earlier grant, returns a 422 `value_already_exist` error on `feature_code`. A missing or empty `feature_code` returns a 422 `value_is_mandatory` error on `feature_code`, and a `values` that is not a list of objects a 422 `value_is_invalid` error on `values`. A repeated `privilege_code` returns a 422 `value_already_exist` error on `values[n].privilege_code`. An item without `privilege_code` or with a `null` value returns a 422 `value_is_mandatory` error on that field, and a value of the wrong type a 422 `value_is_invalid` error on `values[n].value`. A value outside the options of a `select` privilege returns a 422 `value_not_in_select_options` error on `values[n].value`, with the allowed options in `meta.allowed_values`. An unknown feature or privilege code returns a 404 error. A contract has at most 200 entitlements, and a feature at most 50 values: more entitlements return a 422 `too_many_entitlements` error on `base`, and more values a 422 `too_many_values` error on `values`.

Only a `draft`, `pending` or `active` contract can change (422 `contract_not_editable` on `base`). A `contract_code` that is not a non-empty string returns a 422 `value_is_invalid` error on `contract_code`, and several contracts sharing the `external_id` without `contract_code` a 422 `value_is_mandatory` error on `contract_code`. Pagination and `expands[]` parameters are rejected. Lago sends `contract_entitlement.created` to the webhook endpoints of the organization.

Requires the product catalog to be enabled and `contract` write permission on the API key.

```
lago v2 contract-entitlements create <contract_external_id> [flags]
```

### Examples

```
  lago v2 contract-entitlements create <contract_external_id> --input @payload.json
  lago v2 contract-entitlements create <contract_external_id> --input @payload.json --output json  # full resource
```

### Options

```
      --contract-code string   Code of the contract to use when several contracts share the external ID, counting contracts of every status. Required in that case, and optional otherwise. Without it, an ambiguous external ID returns a 422 'value_is_mandatory' error on 'contract_code'. A blank value returns a 422 'value_is_invalid' error.
      --feature-code string    Code of the feature to grant.
  -h, --help                   help for create
      --input string           Complete JSON request body or @file.json
      --values string          Values to set for the privileges of the feature, one item per privilege. Absent, 'null' or an empty list grants the feature without any value.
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
