## lago v2 invoices list

List invoices

### Synopsis

Returns a cursor-paginated list. Use after or before to navigate. The page and per_page parameters are rejected.
Returns contract invoices, wallet credit purchase invoices and invoices containing catalog fees. The order is issuing_date descending, then created_at and identifier descending.
Requires the product catalog to be enabled and invoice read permission on the API key.

```
lago v2 invoices list [flags]
```

### Examples

```
  lago v2 invoices list
```

### Options

```
      --after string                   Opaque next_cursor from a previous response. Returns the next page. Cannot be combined with before or include_total_count=true. Keep the same filters when paging.
      --all                            Fetch every page by following next_cursor
      --amount-from string             Amount from.
      --amount-to string               Amount to.
      --before string                  Opaque prev_cursor from a previous response. Returns the previous page in the same list order. Cannot be combined with after or include_total_count=true. Keep the same filters when paging.
      --billing-entity-codes string    Billing entity codes[].
      --created-at-from string         Inclusive lower bound on the creation time, as an ISO 8601 date or timestamp. A date starts at midnight UTC. Invalid values return 422.
      --created-at-to string           Inclusive upper bound on the creation time, as an ISO 8601 date or timestamp. A date includes that whole UTC day. Invalid values return 422.
      --currency string                Currency as an ISO 4217 code.
      --customer-external-id string    Customer external id.
      --external-customer-id string    External customer id.
  -h, --help                           help for list
      --include-total-count string     Requests the total number of matching records. Supported only on the first page, without after or before. The count can be estimated; total_count_estimated is then present and true.
      --invoice-type string            Invoice type.; one of: contract, advance_fees, credit_purchase
      --issuing-date-from string       Issuing date from.
      --issuing-date-to string         Issuing date to.
      --limit string                   Maximum number of records per page. Values outside the supported range return 400.
      --partially-paid string          Partially paid.
      --payment-dispute-lost string    Payment dispute lost.
      --payment-overdue string         Payment overdue.
      --payment-status string          Payment statuses. Also accepts scalar payment_status or the payment_statuses[] alias.
      --purchase-order-number string   Purchase order number.
      --search-term string             Search term.
      --settlements string             Settlements[].
      --status string                  Invoice statuses. Also accepts scalar status or the statuses[] alias.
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
