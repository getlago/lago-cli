## lago v2 plan-entitlements patch-value

Set an entitlement value

### Synopsis

Sets the value of one privilege on the entitlement of a catalog plan, and returns the entitlement with all its values. The feature must already be granted to the plan: this call never grants it. The other values stay as they are. Each call sets one value.

An unknown privilege of the feature, or a feature not granted to the plan, returns a 404 error. A missing `value` returns a 400 error, `null` a 422 `value_is_mandatory` error on `value`, and a value of the wrong type a 422 `value_is_invalid` error on `value`. An entitlement holds at most 50 values. Pagination and `expands[]` parameters are rejected.

Requires the product catalog to be enabled and `plan` write permission on the API key.

```
lago v2 plan-entitlements patch-value <plan_code> <feature_code> <privilege_code> [flags]
```

### Examples

```
  lago v2 plan-entitlements patch-value <plan_code> <feature_code> <privilege_code> --input @payload.json
  lago v2 plan-entitlements patch-value <plan_code> <feature_code> <privilege_code> --input @payload.json --output json  # full resource
```

### Options

```
  -h, --help           help for patch-value
      --input string   Complete JSON request body or @file.json
      --value string   Value of the privilege. It must match the type of the privilege: an integer, a string, a boolean, or one of the options of a 'select' privilege. An integer privilege also accepts a string of digits, such as '"10"'. 'null' is refused with 'value_is_mandatory'.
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
