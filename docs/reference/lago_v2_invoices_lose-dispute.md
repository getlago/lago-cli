## lago v2 invoices lose-dispute

Mark an invoice dispute as lost

### Synopsis

Records that you lost a payment dispute on the invoice, such as a card chargeback. Lago sets `payment_dispute_lost_at` to the current time, sets `payment_overdue` to `false`, and sends the `invoice.payment_dispute_lost` webhook. A second call keeps the first `payment_dispute_lost_at`.

The invoice must be finalized or voided. A visible catalog invoice in another state returns 422 with `not_disputable`. A missing, deleted, or generating invoice returns 404.

Requires the product catalog to be enabled and `invoice` write permission on the API key.

```
lago v2 invoices lose-dispute <lago_id> [flags]
```

### Examples

```
  lago v2 invoices lose-dispute <lago_id>
  lago v2 invoices lose-dispute <lago_id> --output json  # full resource
```

### Options

```
  -h, --help   help for lose-dispute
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
