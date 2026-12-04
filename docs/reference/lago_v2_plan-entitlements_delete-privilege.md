## lago v2 plan-entitlements delete-privilege

Delete an entitlement privilege

### Synopsis

Removes one privilege value and returns the entitlement with its remaining values. Pagination and expansions are rejected. Requires the product catalog to be enabled and plan read or write permission on the API key, according to the HTTP method.

```
lago v2 plan-entitlements delete-privilege <plan_code> <code> <privilege_code> [flags]
```

### Examples

```
  lago v2 plan-entitlements delete-privilege <plan_code> <code> <privilege_code>
  lago v2 plan-entitlements delete-privilege <plan_code> <code> <privilege_code> --output json  # full resource
```

### Options

```
  -h, --help   help for delete-privilege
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
