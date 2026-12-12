## lago v2 catalog-plans list

List catalog plans

### Synopsis

Lists the catalog plans of the organization, newest first. Pass `after` or `before` to move between pages. Offset parameters `page` and `per_page` are rejected. The rate card filters match a plan when one of its attached rate cards matches all the filters sent.

Requires the product catalog to be enabled and `plan` read permission on the API key.

```
lago v2 catalog-plans list [flags]
```

### Examples

```
  lago v2 catalog-plans list
```

### Options

```
      --after string                 Cursor from 'meta.next_cursor' of the previous response. Returns the page after it. Send the same filters as the previous request. Cannot be combined with 'before' or with 'include_total_count=true'.
      --all                          Fetch every page by following next_cursor
      --before string                Cursor from 'meta.prev_cursor' of the previous response. Returns the page before it, in the same order. Send the same filters as the previous request. Cannot be combined with 'after' or with 'include_total_count=true'.
      --created-at-from string       Return records created at or after this ISO 8601 date or timestamp. A date alone means midnight UTC. An invalid value returns 422 with 'invalid_date' in the error detail for this parameter.
      --created-at-to string         Return records created at or before this ISO 8601 date or timestamp. A date alone includes that whole UTC day. An invalid value returns 422 with 'invalid_date' in the error detail for this parameter.
  -h, --help                         help for list
      --include-total-count string   Set to 'true' on the first page to include 'meta.total_count' for the current filters. Omit both cursors. Above 10,000 matches or if counting times out, Lago sets 'meta.total_count_estimated' to 'true'. For activity logs, API logs, and security logs, Lago stops counting at 10,001 matches. For example, if 15,000 records match, 'meta.total_count' is '10001'.
      --limit string                 Maximum number of records to return on one page. Supply an integer from 1 to 100. If omitted, Lago returns up to 20 records. A value outside this range returns 400 with 'invalid_pagination_limit'.
      --product-category-id string   Returns plans with an attached rate card for a product in one of these product categories. Repeat the parameter to send several IDs.
      --product-filter-id string     Returns plans with an attached rate card for one of these product filters. Repeat the parameter to send several IDs.
      --product-id string            Returns plans with an attached rate card for one of these products. Repeat the parameter to send several IDs.
      --rate-card-id string          Returns plans that have one of these rate cards attached. Repeat the parameter to send several IDs.
      --search-term string           Returns plans whose name or code contains this text, ignoring case.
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

* [lago v2 catalog-plans](lago_v2_catalog-plans)	 - Manage Lago catalog plans
