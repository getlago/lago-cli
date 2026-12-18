## lago v2 plan-entitlements get

Retrieve a plan entitlement

### Synopsis

Retrieves the entitlement of a catalog plan for one feature, with its privilege values. Pagination and `expands[]` parameters are rejected.

Requires the product catalog to be enabled and `plan` read permission on the API key.

```
lago v2 plan-entitlements get <plan_code> <feature_code> [flags]
```

### Examples

```
  lago v2 plan-entitlements get <plan_code> <feature_code>
```

### Options

```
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

* [lago v2 plan-entitlements](lago_v2_plan-entitlements)	 - Manage Lago plan entitlements
