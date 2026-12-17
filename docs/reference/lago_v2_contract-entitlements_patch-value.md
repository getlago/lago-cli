## lago v2 contract-entitlements patch-value

Set an entitlement value

### Synopsis

Pins the value of one privilege on the contract, and returns the entitlement as it now applies to the contract. A pinned value stays on the contract even when it equals the plan value, so a later change of the plan value does not apply to it. A `null` value removes the plan value for this contract: the privilege no longer applies to it, and the plan does not change. Each call sets one value. A value set on a privilege that the contract removed earlier makes the privilege apply again, with the pinned value. Values shown with `source: plan` follow later plan changes. A removal stays in place when the plan value changes.

The feature must apply to the contract and the privilege must belong to it, else a 404 error is returned. A missing `value` returns a 400 error, and a value of the wrong type a 422 `value_is_invalid` error on `value`. A value outside the options of a `select` privilege returns a 422 `value_not_in_select_options` error on `value`, with the allowed options in `meta.allowed_values`. A `null` value for a privilege that the plan sets no value for returns a 422 `value_is_mandatory` error on `value`. A `null` value for a plan value that the contract already removed returns a 404 error. A `null` value does not drop a value that only the contract sets: use the delete value route for that. A feature holds at most 50 values. More values return a 422 `too_many_values` error on `value`.

Only a `draft`, `pending` or `active` contract can change (422 `contract_not_editable` on `base`). A `contract_code` that is not a non-empty string returns a 422 `value_is_invalid` error on `contract_code`, and several contracts sharing the `external_id` without `contract_code` a 422 `value_is_mandatory` error on `contract_code`. Pagination and `expands[]` parameters are rejected. Lago sends `contract_entitlement.updated` to the webhook endpoints of the organization.

Requires the product catalog to be enabled and `contract` write permission on the API key.

```
lago v2 contract-entitlements patch-value <contract_external_id> <feature_code> <privilege_code> [flags]
```

### Examples

```
  lago v2 contract-entitlements patch-value <contract_external_id> <feature_code> <privilege_code> --input @payload.json
  lago v2 contract-entitlements patch-value <contract_external_id> <feature_code> <privilege_code> --input @payload.json --output json  # full resource
```

### Options

```
      --contract-code string   Code of the contract to use when several contracts share the external ID, counting contracts of every status. Required in that case, and optional otherwise. Without it, an ambiguous external ID returns a 422 'value_is_mandatory' error on 'contract_code'. A blank value returns a 422 'value_is_invalid' error.
  -h, --help                   help for patch-value
      --input string           Complete JSON request body or @file.json
      --value string           Value pinned on the contract. It must match the type of the privilege: an integer, a string, a boolean, or one of the options of a 'select' privilege. An integer privilege also accepts a string of digits, such as '"10"'. 'null' removes the plan value for this contract.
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
