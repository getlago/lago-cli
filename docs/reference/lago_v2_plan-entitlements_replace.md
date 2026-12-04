## lago v2 plan-entitlements replace

Replace plan entitlements

### Synopsis

Replaces the feature set. Omitted features are removed; an empty entitlements object removes every entitlement. A nonempty privilege map replaces the values for that feature; an empty feature map preserves its existing values. Pagination and expansions are rejected. Requires the product catalog to be enabled and plan read or write permission on the API key, according to the HTTP method.

```
lago v2 plan-entitlements replace <plan_code> [flags]
```

### Examples

```
  lago v2 plan-entitlements replace <plan_code> --input @payload.json
  lago v2 plan-entitlements replace <plan_code> --input @payload.json --output json  # full resource
```

### Options

```
  -h, --help           help for replace
      --input string   Complete JSON request body or @file.json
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
