## lago invoices list

List all invoices

### Synopsis

This endpoint is used for retrieving all invoices. Invoices are ordered by issuing date, from the most recent to the oldest.

```
lago invoices list [flags]
```

### Examples

```
  lago invoices list
```

### Options

```
      --all                            Fetch every page
      --amount-from string             Filter invoices of at least a specific amount. This parameter must be defined in cents to ensure consistent handling for all currency types.
      --amount-to string               Filter invoices up to a specific amount. This parameter must be defined in cents to ensure consistent handling for all currency types.
      --billing-entity-codes string    Filter invoices by billing entity codes. Possible values are the billing entity codes you have created. A code that does not match a billing entity of the organization returns a '404' error.
      --currency string                Filter invoices by currency. Possible values ISO 4217 currency codes.
      --external-customer-id string    Unique identifier assigned to the customer in your application.
  -h, --help                           help for list
      --invoice-type string            Filter invoices by invoice type. Possible values are 'subscription', 'add_on', 'credit', 'one_off', 'advance_charges' or 'progressive_billing'.; one of: subscription, add_on, credit, one_off, advance_charges, progressive_billing
      --issuing-date-from string       Filter invoices starting from a specific date.
      --issuing-date-to string         Filter invoices up to a specific date.
      --limit string                   Results per page (1-1000)
      --metadata[key] string           Filter invoices by metadata. Replace 'key' with the actual metadata key you want to match, and provide the corresponding value. Providing empty value will search for invoice without given metadata key. For example, 'metadata[color]=blue'.
      --page string                    Page number. Defaults to 1. A value that is not a positive integer, such as '0', returns the first page.
      --partially-paid string          Filter invoices that are partially paid. When 'true', only invoices with a non-zero amount paid that is below the total due are returned. When 'false', those invoices are excluded.
      --payment-dispute-lost string    Filter invoices with a payment dispute lost. Possible values are 'true' or 'false'.
      --payment-overdue string         Filter invoices by payment_overdue. Possible values are 'true' or 'false'.
      --payment-status string          Filter invoices by payment status. Possible values are 'pending', 'failed' or 'succeeded'.; one of: pending, failed, succeeded
      --payment-statuses string        Filter invoices by payment statuses. Possible values are 'pending', 'failed' or 'succeeded'.
      --per-page string                Number of records per page. Defaults to 100. The maximum is 200, unless another maximum is configured for your organization. A value above the maximum returns a '422' error with 'value_is_out_of_range' on 'per_page'. A value that is not a positive integer, such as '0', returns the default number of records.
      --purchase-order-number string   Filter by the invoice purchase order number. The match is exact but case-insensitive.
      --search-term string             Search invoices by id, number, purchase order number, or by the name, legal name, first name, last name, external_id or email of the customer.
      --self-billed string             Filter invoices by self billed. Possible values are 'true' or 'false'.
      --settlements string             Filter invoices settled by at least one of the given settlement types. 'payment' matches invoices settled by a payment, 'credit_note' matches invoices settled by a credit note.
      --status string                  Filter invoices by status. Possible values are 'draft', 'failed', 'finalized', 'pending' and 'voided'.; one of: draft, finalized, failed, pending, voided
      --statuses string                Filter invoices by statuses. Possible values are 'draft', 'failed', 'finalized', 'pending' and 'voided'.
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

* [lago invoices](lago_invoices)	 - Manage Lago invoices
