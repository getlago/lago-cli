## lago v2 activity-logs get

Retrieve activity log

### Synopsis

Retrieves one recorded action, with the user who made it, the affected resource and the recorded changes. No expansions are supported.

Lago returns 403 `feature_unavailable` if the instance lacks a premium license or activity logging is unavailable.

Requires the product catalog to be enabled and `activity_log` read permission on the API key.

```
lago v2 activity-logs get <activity_id> [flags]
```

### Examples

```
  lago v2 activity-logs get <activity_id>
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

* [lago v2 activity-logs](lago_v2_activity-logs)	 - Manage Lago activity logs
