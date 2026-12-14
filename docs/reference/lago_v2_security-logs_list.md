## lago v2 security-logs list

List security logs

### Synopsis

Lists security events of the organization, such as API key changes, member changes and logins from new devices, newest first by `logged_at`, then by `log_id`. Use `after` or `before` to navigate. The `page` and `per_page` parameters are rejected. Only entries from the last 90 days are returned.

Without a premium license, Lago returns 403 `feature_unavailable`. With a premium license, Lago returns 403 `forbidden` if security logs are disabled for the organization, or 403 `feature_unavailable` if they are enabled but unavailable on the instance.

Requires the product catalog to be enabled and `security_log` read permission on the API key.

```
lago v2 security-logs list [flags]
```

### Examples

```
  lago v2 security-logs list
```

### Options

```
      --after string                 Cursor from 'meta.next_cursor' of the previous response. Returns the page after it. Send the same filters as the previous request. Cannot be combined with 'before' or with 'include_total_count=true'.
      --all                          Fetch every page by following next_cursor
      --api-key-ids string           Return entries about actions made with any of these API keys.
      --before string                Cursor from 'meta.prev_cursor' of the previous response. Returns the page before it, in the same order. Send the same filters as the previous request. Cannot be combined with 'after' or with 'include_total_count=true'.
      --from-date string             Return entries logged at or after this ISO 8601 date or timestamp. A date alone means midnight UTC.
  -h, --help                         help for list
      --include-total-count string   Set to 'true' on the first page to include 'meta.total_count' for the current filters. Omit both cursors. Above 10,000 matches or if counting times out, Lago sets 'meta.total_count_estimated' to 'true'. For activity logs, API logs, and security logs, Lago stops counting at 10,001 matches. For example, if 15,000 records match, 'meta.total_count' is '10001'.
      --limit string                 Maximum number of records to return on one page. Supply an integer from 1 to 100. If omitted, Lago returns up to 20 records. A value outside this range returns 400 with 'invalid_pagination_limit'.
      --log-events string            Return entries whose 'log_event' matches any of these values.
      --log-types string             Return entries whose 'log_type' matches any of these values.
      --to-date string               Return entries logged at or before this ISO 8601 date or timestamp. A date alone means midnight UTC at the start of that day, so later entries of that day are excluded. A request without it returns 422.
      --user-ids string              Return entries about actions of the organization members with any of these user IDs.
      --watch                        Poll and re-render when the response changes
      --watch-interval duration      Polling interval used with --watch (default 2s)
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
