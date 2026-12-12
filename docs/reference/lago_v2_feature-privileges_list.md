## lago v2 feature-privileges list

List all privileges

### Synopsis

Lists all the privileges of the feature in one response, newest first. Deleted privileges are not listed. The list has no pagination: the `limit`, `after`, `before`, `include_total_count`, `page` and `per_page` parameters are rejected with 400.

Requires the product catalog to be enabled and `feature` read permission on the API key.

```
lago v2 feature-privileges list <feature_code> [flags]
```

### Examples

```
  lago v2 feature-privileges list <feature_code>
```

### Options

```
  -h, --help                      help for list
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

* [lago v2 feature-privileges](lago_v2_feature-privileges)	 - Manage Lago feature privileges
