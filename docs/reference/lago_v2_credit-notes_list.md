## lago v2 credit-notes list

List credit notes

### Synopsis

Lists the finalized credit notes of the organization, newest first by creation time, including credit notes of subscription invoices. Draft credit notes, which belong to draft invoices, are left out. Use `after` or `before` to page through results. The endpoint rejects `page` and `per_page`.

Filters combine with AND. Unknown values of `credit_status`, `refund_status`, `reason` and `types[]` are ignored: when no known value is left, the filter does not apply. The list does not filter on `created_at_from` or `created_at_to`, and does not accept `expands[]`.

Requires the product catalog to be enabled and `credit_note` read permission on the API key.

```
lago v2 credit-notes list [flags]
```

### Examples

```
  lago v2 credit-notes list
```

### Options

```
      --after string                   Cursor from 'meta.next_cursor' of the previous response. Returns the page after it. Send the same filters as the previous request. Cannot be combined with 'before' or with 'include_total_count=true'.
      --all                            Fetch every page by following next_cursor
      --amount-from string             Return credit notes with a 'total_amount_cents' greater than or equal to this amount, in cents.
      --amount-to string               Return credit notes with a 'total_amount_cents' lower than or equal to this amount, in cents.
      --before string                  Cursor from 'meta.prev_cursor' of the previous response. Returns the page before it, in the same order. Send the same filters as the previous request. Cannot be combined with 'after' or with 'include_total_count=true'.
      --billing-entity-codes string    Return credit notes of invoices issued by the billing entities with these codes. An unknown or archived code returns 404.
      --credit-status string           Return credit notes with this credit status. An unknown value is ignored.; one of: available, consumed, voided
      --currency string                Return credit notes in this currency, as an uppercase three-letter ISO 4217 code. The match is exact.
      --external-customer-id string    Return credit notes of the customer with this 'external_id'. The match is exact.
  -h, --help                           help for list
      --include-total-count string     Set to 'true' on the first page to include 'meta.total_count' for the current filters. Omit both cursors. Above 10,000 matches or if counting times out, Lago sets 'meta.total_count_estimated' to 'true'. For activity logs, API logs, and security logs, Lago stops counting at 10,001 matches. For example, if 15,000 records match, 'meta.total_count' is '10001'.
      --invoice-number string          Return the credit notes of the invoice with this number. The match is exact.
      --issuing-date-from string       Return credit notes issued on or after this date, as 'YYYY-MM-DD'. An invalid date returns 422.
      --issuing-date-to string         Return credit notes issued on or before this date, as 'YYYY-MM-DD'. An invalid date returns 422.
      --limit string                   Maximum number of records to return on one page. Supply an integer from 1 to 100. If omitted, Lago returns up to 20 records. A value outside this range returns 400 with 'invalid_pagination_limit'.
      --purchase-order-number string   Return credit notes of invoices with this purchase order number. The match is exact and ignores case.
      --reason string                  Return credit notes issued for this reason. An unknown value is ignored.; one of: duplicated_charge, product_unsatisfactory, order_change, order_cancellation, fraudulent_charge, other
      --refund-status string           Return credit notes with this refund status. An unknown value is ignored.; one of: pending, succeeded, failed
      --search-term string             Text to search for. Returns credit notes whose number or Lago ID contains it, or whose customer's name, first name, last name, external ID or email contains it. The match ignores case.
      --self-billed string             'true' returns credit notes of self-billed invoices, issued for customers with the 'partner' account type. 'false' returns the others.
      --types string                   Return credit notes with a positive amount of at least one of these kinds: 'credit' for 'credit_amount_cents', 'refund' for 'refund_amount_cents', 'offset' for 'offset_amount_cents'. Unknown values are ignored.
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

* [lago v2 credit-notes](lago_v2_credit-notes)	 - Manage Lago credit notes
