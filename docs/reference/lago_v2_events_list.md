## lago v2 events list

List events

### Synopsis

Lists the organization's usage events. With `clickhouse`, Lago sorts by event `timestamp`, newest first, and caps `meta.total_count` at 10,001. With `postgres`, the events Lago recorded most recently come first. To check which applies, see `organization.events_store` in the `GET /organizations` response.

Use `after` or `before` with the cursors from `meta` to navigate. In both cases, `timestamp_from` and `timestamp_to` filter on the event's `timestamp`. The `external_subscription_id`, `created_at_from` and `created_at_to` filters return 422. No expansions are supported.

Requires the product catalog to be enabled and `event` read permission on the API key.

```
lago v2 events list [flags]
```

### Examples

```
  lago v2 events list
```

### Options

```
      --after string                       Cursor from 'meta.next_cursor' of the previous response. Returns the page after it. Send the same filters as the previous request. Cannot be combined with 'before' or with 'include_total_count=true'.
      --all                                Fetch every page by following next_cursor
      --before string                      Cursor from 'meta.prev_cursor' of the previous response. Returns the page before it, in the same order. Send the same filters as the previous request. Cannot be combined with 'after' or with 'include_total_count=true'.
      --code string                        Return events sent with this billable metric code.
      --external-contract-id string        Return events sent for the contract with this external ID.
  -h, --help                               help for list
      --include-total-count string         Set to 'true' on the first page to include 'meta.total_count' for the current filters. Omit both cursors. Above 10,000 matches or if counting times out, Lago sets 'meta.total_count_estimated' to 'true'. For activity logs, API logs, and security logs, Lago stops counting at 10,001 matches. For example, if 15,000 records match, 'meta.total_count' is '10001'.
      --limit string                       Maximum number of records to return on one page. Supply an integer from 1 to 100. If omitted, Lago returns up to 20 records. A value outside this range returns 400 with 'invalid_pagination_limit'.
      --timestamp-from string              Return events whose 'timestamp' is at or after this ISO 8601 date or timestamp. A date alone means midnight UTC.
      --timestamp-from-started-at string   When 'true', return only events whose time is at or after the start of the contract in 'external_contract_id'. When several contracts share that external ID, Lago uses the active one, otherwise the last terminated one. Requires 'external_contract_id' and cannot be combined with 'timestamp_from'.
      --timestamp-to string                Return events whose 'timestamp' is at or before this ISO 8601 date or timestamp. A date alone means midnight UTC at the start of that day, so later events of that day are excluded.
      --transaction-id string              Return events sent with this 'transaction_id'.
      --watch                              Poll and re-render when the response changes
      --watch-interval duration            Polling interval used with --watch (default 2s)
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

* [lago v2 events](lago_v2_events)	 - Manage Lago events
