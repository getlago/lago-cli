## lago v2 activity-logs list

List activity logs

### Synopsis

Lists the actions recorded on your billing resources, newest first by `logged_at`, then by `activity_id`. Use `after` or `before` to navigate. The `page` and `per_page` parameters are rejected. Only entries within the organization's activity log retention period, 30 days by default, are returned.

Lago returns 403 `feature_unavailable` if the instance lacks a premium license or activity logging is unavailable.

Requires the product catalog to be enabled and `activity_log` read permission on the API key.

```
lago v2 activity-logs list [flags]
```

### Examples

```
  lago v2 activity-logs list
```

### Options

```
      --activity-sources string           Return entries whose 'activity_source' matches any of these values.
      --activity-types string             Return entries whose 'activity_type' matches any of these values.
      --after string                      Cursor from 'meta.next_cursor' of the previous response. Returns the page after it. Send the same filters as the previous request. Cannot be combined with 'before' or with 'include_total_count=true'.
      --all                               Fetch every page by following next_cursor
      --before string                     Cursor from 'meta.prev_cursor' of the previous response. Returns the page before it, in the same order. Send the same filters as the previous request. Cannot be combined with 'after' or with 'include_total_count=true'.
      --external-customer-id string       Return entries about the customer with this external ID.
      --external-subscription-id string   Return entries about the subscription with this external ID.
      --from-date string                  Return entries logged at or after this ISO 8601 date or timestamp. A date alone means midnight UTC.
  -h, --help                              help for list
      --include-total-count string        Set to 'true' on the first page to include 'meta.total_count' for the current filters. Omit both cursors. Above 10,000 matches or if counting times out, Lago sets 'meta.total_count_estimated' to 'true'. For activity logs, API logs, and security logs, Lago stops counting at 10,001 matches. For example, if 15,000 records match, 'meta.total_count' is '10001'.
      --limit string                      Maximum number of records to return on one page. Supply an integer from 1 to 100. If omitted, Lago returns up to 20 records. A value outside this range returns 400 with 'invalid_pagination_limit'.
      --resource-ids string               Return entries whose 'resource_id' matches any of these values.
      --resource-types string             Return entries whose 'resource_type' matches any of these values.
      --to-date string                    Return entries logged at or before this ISO 8601 date or timestamp. A date alone means midnight UTC at the start of that day, so later entries of that day are excluded.
      --user-emails string                Return actions performed by organization members with any of these email addresses.
      --watch                             Poll and re-render when the response changes
      --watch-interval duration           Polling interval used with --watch (default 2s)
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
