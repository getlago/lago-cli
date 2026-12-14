## lago v2 invoices list

List invoices

### Synopsis

Lists the invoices of the product catalog: contract invoices, invoices of fees paid in advance, and contract wallet credit purchases. Subscription invoices, which the v1 API serves, are left out. Results are ordered by issue date, then creation time, newest first. Use `after` or `before` to page through results. The endpoint rejects `page` and `per_page`.

Only `draft`, `finalized`, `voided`, `failed` and `pending` invoices are listed. Filters combine with AND. Inside one array filter, an invoice matches any of the values. Lists do not accept `expands[]`.

Requires the product catalog to be enabled and `invoice` read permission on the API key.

```
lago v2 invoices list [flags]
```

### Examples

```
  lago v2 invoices list
```

### Options

```
      --after string                   Cursor from 'meta.next_cursor' of the previous response. Returns the page after it. Send the same filters as the previous request. Cannot be combined with 'before' or with 'include_total_count=true'.
      --all                            Fetch every page by following next_cursor
      --amount-from string             Return invoices with a 'total_amount_cents' greater than or equal to this amount, in cents.
      --amount-to string               Return invoices with a 'total_amount_cents' lower than or equal to this amount, in cents.
      --before string                  Cursor from 'meta.prev_cursor' of the previous response. Returns the page before it, in the same order. Send the same filters as the previous request. Cannot be combined with 'after' or with 'include_total_count=true'.
      --billing-entity-codes string    Return invoices issued by the billing entities with these codes. An unknown code returns 404.
      --created-at-from string         Return records created at or after this ISO 8601 date or timestamp. A date alone means midnight UTC. An invalid value returns 422 with 'invalid_date' in the error detail for this parameter.
      --created-at-to string           Return records created at or before this ISO 8601 date or timestamp. A date alone includes that whole UTC day. An invalid value returns 422 with 'invalid_date' in the error detail for this parameter.
      --currency string                Return invoices in this currency, as an uppercase three-letter ISO 4217 code. The match is exact.
      --customer-external-id string    Alias of 'external_customer_id'. When both are sent, Lago uses 'external_customer_id'.
      --external-customer-id string    Return invoices of the customer with this 'external_id'. The match is exact.
  -h, --help                           help for list
      --include-total-count string     Set to 'true' on the first page to include 'meta.total_count' for the current filters. Omit both cursors. Above 10,000 matches or if counting times out, Lago sets 'meta.total_count_estimated' to 'true'. For activity logs, API logs, and security logs, Lago stops counting at 10,001 matches. For example, if 15,000 records match, 'meta.total_count' is '10001'.
      --invoice-type string            Return invoices of this type. 'contract' returns contract invoices, 'advance_fees' invoices of fees paid in advance, and 'credit_purchase' purchases of contract wallet credits. Another value returns 422.; one of: contract, advance_fees, credit_purchase
      --issuing-date-from string       Return invoices issued on or after this date, as 'YYYY-MM-DD'. An invalid date returns 422.
      --issuing-date-to string         Return invoices issued on or before this date, as 'YYYY-MM-DD'. An invalid date returns 422.
      --limit string                   Maximum number of records to return on one page. Supply an integer from 1 to 100. If omitted, Lago returns up to 20 records. A value outside this range returns 400 with 'invalid_pagination_limit'.
      --partially-paid string          'true' returns invoices with a paid amount above zero and below 'total_amount_cents'. 'false' returns invoices that are fully paid or not paid at all.
      --payment-dispute-lost string    'true' returns invoices with a lost payment dispute. 'false' returns the others.
      --payment-overdue string         'true' returns invoices marked as overdue. 'false' returns the others.
      --payment-status string          Return invoices with one of these payment statuses. Also accepted as a single 'payment_status' value or as 'payment_statuses[]'. An unknown value returns 422.
      --purchase-order-number string   Return invoices with this purchase order number. The match is exact and ignores case.
      --search-term string             Text to search for. Returns invoices whose number contains it, ignoring case, or whose Lago ID equals it. Without 'external_customer_id', it also searches the purchase order number and the customer's name, first name, last name, legal name, external ID and email.
      --settlements string             Return invoices settled at least once by one of these means: 'payment' for a payment, 'credit_note' for a credit note offset. An unknown value returns 422.
      --status string                  Return invoices with one of these statuses. Without it, every listed status is returned. Also accepted as a single 'status' value or as 'statuses[]'. Another value returns 422.
      --watch                          Poll and re-render when the response changes
      --watch-interval duration        Polling interval used with --watch (default 2s)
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

* [lago v2 invoices](lago_v2_invoices)	 - Manage Lago invoices
