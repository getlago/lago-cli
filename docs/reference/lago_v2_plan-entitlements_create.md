## lago v2 plan-entitlements create

Create a plan entitlement

### Synopsis

Grants one feature to a catalog plan, with the values of its privileges, and returns the new entitlement. The other entitlements of the plan stay as they are. Each call grants one feature: to grant several features, send one call per feature.

A feature already granted to the plan returns a 422 `value_already_exist` error on `feature_code`. A missing or empty `feature_code` returns a 422 `value_is_mandatory` error on `feature_code`, and a `values` that is not a list of objects a 422 `value_is_invalid` error on `values`. A repeated `privilege_code` returns a 422 `value_already_exist` error on `values[n].privilege_code`. An item without `privilege_code` or `value` returns a 422 `value_is_mandatory` error on that field, and a value of the wrong type a 422 `value_is_invalid` error on `values[n].value`. A value outside the options of a `select` privilege returns a 422 `value_not_in_select_options` error on `values[n].value`, with the allowed options in `meta.allowed_values`. An unknown feature or privilege code returns a 404 error. A plan holds at most 200 entitlements, and an entitlement at most 50 values: more entitlements return a 422 `too_many_entitlements` error on `base`, and more values a 422 `too_many_values` error on `values`. Pagination and `expands[]` parameters are rejected. Lago sends `plan_entitlement.created` to the webhook endpoints of the organization.

Requires the product catalog to be enabled and `plan` write permission on the API key.

```
lago v2 plan-entitlements create <plan_code> [flags]
```

### Examples

```
  lago v2 plan-entitlements create <plan_code> --input @payload.json
  lago v2 plan-entitlements create <plan_code> --input @payload.json --output json  # full resource
```

### Options

```
      --feature-code string   Code of the feature to grant.
  -h, --help                  help for create
      --input string          Complete JSON request body or @file.json
      --values string         Values to set for the privileges of the feature, one item per privilege. Absent, 'null' or an empty list grants the feature without any value.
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

* [lago v2 plan-entitlements](lago_v2_plan-entitlements)	 - Manage Lago plan entitlements
