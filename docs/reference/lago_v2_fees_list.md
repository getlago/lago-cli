## lago v2 fees list

List fees

### Synopsis

Lists the product fees of the organization, newest first by creation time. Use `after` or `before` to page through results. The endpoint rejects `page` and `per_page`.

The list includes fees not on an invoice yet, such as fees billed in advance that their rate card keeps off invoices. It leaves out deleted fees, credit purchase fees, and fees not priced from the product catalog, which the v1 API serves. Filters combine with AND. Lists do not accept `expands[]`.

Requires the product catalog to be enabled and `fee` read permission on the API key.

```
lago v2 fees list [flags]
```

### Examples

```
  lago v2 fees list
```

### Options

```
      --after string                  Cursor from 'meta.next_cursor' of the previous response. Returns the page after it. Send the same filters as the previous request. Cannot be combined with 'before' or with 'include_total_count=true'.
      --all                           Fetch every page by following next_cursor
      --before string                 Cursor from 'meta.prev_cursor' of the previous response. Returns the page before it, in the same order. Send the same filters as the previous request. Cannot be combined with 'after' or with 'include_total_count=true'.
      --created-at-from string        Return records created at or after this ISO 8601 date or timestamp. A date alone means midnight UTC. An invalid value returns 422 with 'invalid_date' in the error detail for this parameter.
      --created-at-to string          Return records created at or before this ISO 8601 date or timestamp. A date alone includes that whole UTC day. An invalid value returns 422 with 'invalid_date' in the error detail for this parameter.
      --currency string               Return fees in this currency, as a three-letter ISO 4217 code. The match ignores case.
      --event-transaction-id string   Return the fees created by the event with this 'transaction_id', for metered fees billed in advance on each event.
      --external-contract-id string   Return fees billed by the contract with this 'external_id'. The match is exact.
      --external-customer-id string   Return fees of the customer with this 'external_id', including a deleted customer. The match is exact.
      --failed-at-from string         Return fees with a 'failed_at' at or after this time, as an ISO 8601 date or timestamp. A date starts at midnight UTC. An invalid value returns 422.
      --failed-at-to string           Return fees with a 'failed_at' at or before this time, as an ISO 8601 date or timestamp. A date includes that whole UTC day. An invalid value returns 422.
  -h, --help                          help for list
      --include-total-count string    Set to 'true' on the first page to include 'meta.total_count' for the current filters. Omit both cursors. Above 10,000 matches or if counting times out, Lago sets 'meta.total_count_estimated' to 'true'. For activity logs, API logs, and security logs, Lago stops counting at 10,001 matches. For example, if 15,000 records match, 'meta.total_count' is '10001'.
      --lago-invoice-id string        Return the fees of the invoice with this Lago ID. A value that is not a UUID returns 422.
      --limit string                  Maximum number of records to return on one page. Supply an integer from 1 to 100. If omitted, Lago returns up to 20 records. A value outside this range returns 400 with 'invalid_pagination_limit'.
      --payment-status string         Return fees with this payment status. Another value returns 422.; one of: pending, succeeded, failed, refunded
      --product-code string           Return fees billing the product with this code, including a deleted product. The match is exact.
      --rate-card-code string         Return fees priced by the rate card with this code, including a deleted rate card. The match is exact.
      --refunded-at-from string       Return fees with a 'refunded_at' at or after this time, as an ISO 8601 date or timestamp. A date starts at midnight UTC. An invalid value returns 422.
      --refunded-at-to string         Return fees with a 'refunded_at' at or before this time, as an ISO 8601 date or timestamp. A date includes that whole UTC day. An invalid value returns 422.
      --succeeded-at-from string      Return fees with a 'succeeded_at' at or after this time, as an ISO 8601 date or timestamp. A date starts at midnight UTC. An invalid value returns 422.
      --succeeded-at-to string        Return fees with a 'succeeded_at' at or before this time, as an ISO 8601 date or timestamp. A date includes that whole UTC day. An invalid value returns 422.
      --watch                         Poll and re-render when the response changes
      --watch-interval duration       Polling interval used with --watch (default 2s)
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

* [lago v2 fees](lago_v2_fees)	 - Manage Lago fees
