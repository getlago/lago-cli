## lago v2 plan-entitlements delete-value

Delete an entitlement value

### Synopsis

Removes the value of one privilege from the entitlement of a catalog plan. The entitlement stays, and the response returns it with its remaining values. A feature not granted to the plan, an unknown privilege, or a privilege without a value on the entitlement returns a 404 error. Pagination and `expands[]` parameters are rejected. Lago sends `plan_entitlement.updated` to the webhook endpoints of the organization. Two concurrent deletes of the same item return a 404 error for the second one.

Requires the product catalog to be enabled and `plan` write permission on the API key.

```
lago v2 plan-entitlements delete-value <plan_code> <feature_code> <privilege_code> [flags]
```

### Examples

```
  lago v2 plan-entitlements delete-value <plan_code> <feature_code> <privilege_code>
  lago v2 plan-entitlements delete-value <plan_code> <feature_code> <privilege_code> --output json  # full resource
```

### Options

```
  -h, --help   help for delete-value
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
