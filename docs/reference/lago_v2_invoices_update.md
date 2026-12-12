## lago v2 invoices update

Update invoice

### Synopsis

Records the payment status of an invoice, for example after a payment collected outside Lago. PUT and PATCH take the same body.

When the status changes, Lago sends the `invoice.payment_status_updated` webhook and gives every fee of the invoice the same status. `succeeded` also clears `payment_overdue`, cancels a payment still pending at the payment provider and expires open payment links. A voided invoice returns 422 `update_on_voided_invoice`. A draft returns 422 `payment_status_update_on_draft_invoice` when the status changes.

Requires the product catalog to be enabled and `invoice` write permission on the API key.

```
lago v2 invoices update <lago_id> [flags]
```

### Examples

```
  lago v2 invoices update <lago_id> --input @payload.json
  lago v2 invoices update <lago_id> --input @payload.json --output json  # full resource
```

### Options

```
  -h, --help                    help for update
      --input string            Complete JSON request body or @file.json
      --payment-status string   Payment status to record, for example after a payment collected outside Lago. 'succeeded' marks the invoice as paid, clears 'payment_overdue', and cancels a payment still pending at the payment provider. Every fee of the invoice takes the same status. When the status changes, Lago sends the 'invoice.payment_status_updated' webhook. A draft invoice refuses a change.; one of: pending, succeeded, failed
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
