## lago v2 security-logs get

Retrieve security log

### Synopsis

Retrieves one security event with the user, the affected resources and the device involved. Entries older than 90 days return 404. No expansions are supported.

Without a premium license, Lago returns 403 `feature_unavailable`. With a premium license, Lago returns 403 `forbidden` if security logs are disabled for the organization, or 403 `feature_unavailable` if they are enabled but unavailable on the instance.

Requires the product catalog to be enabled and `security_log` read permission on the API key.

```
lago v2 security-logs get <log_id> [flags]
```

### Examples

```
  lago v2 security-logs get <log_id>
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

* [lago v2 security-logs](lago_v2_security-logs)	 - Manage Lago security logs
