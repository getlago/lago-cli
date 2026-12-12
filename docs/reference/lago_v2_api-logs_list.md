## lago v2 api-logs list

List API logs

### Synopsis

Lists recorded API write requests for the organization, newest first by `logged_at`, then `request_id`. GET requests and usage event submissions (`POST /events` and `POST /events/batch`) are excluded. Use `after` or `before` to navigate. The organization’s log retention period defaults to 30 days.

Lago returns 403 `feature_unavailable` if the instance lacks a premium license or API logging is unavailable.

Requires the product catalog to be enabled and `api_log` read permission on the API key.

```
lago v2 api-logs list [flags]
```

### Examples

```
  lago v2 api-logs list
```

### Options

```
      --after string                 Cursor from 'meta.next_cursor' of the previous response. Returns the page after it. Send the same filters as the previous request. Cannot be combined with 'before' or with 'include_total_count=true'.
      --all                          Fetch every page by following next_cursor
      --api-version string           Return requests made to this API version, 'v1' or 'v2'.
      --before string                Cursor from 'meta.prev_cursor' of the previous response. Returns the page before it, in the same order. Send the same filters as the previous request. Cannot be combined with 'after' or with 'include_total_count=true'.
      --clients string               Return requests whose 'client' exactly matches any of these values.
      --from-date string             Return requests logged at or after this ISO 8601 date or timestamp. A date alone means midnight UTC.
  -h, --help                         help for list
      --http-methods string          Return requests made with any of these HTTP methods.
      --http-statuses string         Return requests that ended with any of these HTTP status codes or status groups. 'succeeded' selects codes up to 399 and 'failed' selects codes from 400. When the list holds a group, numeric codes in it are ignored. Sending both groups returns no request.
      --include-total-count string   Set to 'true' on the first page to include 'meta.total_count' for the current filters. Omit both cursors. Above 10,000 matches or if counting times out, Lago sets 'meta.total_count_estimated' to 'true'. For activity logs, API logs, and security logs, Lago stops counting at 10,001 matches. For example, if 15,000 records match, 'meta.total_count' is '10001'.
      --limit string                 Maximum number of records to return on one page. Supply an integer from 1 to 100. If omitted, Lago returns up to 20 records. A value outside this range returns 400 with 'invalid_pagination_limit'.
      --request-paths string         Match any of these API paths. A path is matched exactly unless it contains the wildcard '*'.
      --to-date string               Return requests logged at or before this ISO 8601 date or timestamp. A date alone means midnight UTC at the start of that day, so later requests of that day are excluded.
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

* [lago v2 api-logs](lago_v2_api-logs)	 - Manage Lago api logs
