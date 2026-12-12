## lago v2 invoices void

Void an invoice

### Synopsis

Voids a finalized catalog invoice. Lago sets `voided_at`, clears `payment_overdue`, and sets the amount due to zero. If a provider payment is pending or processing, Lago requests cancellation in the background. Lago sends the `invoice.voided` webhook and requests a tax reversal when applicable.

With `generate_credit_note`, Lago issues a credit note for `credit_amount` plus `refund_amount`, and a voided credit note for the rest of the creditable amount. This requires a premium license, otherwise Lago returns 403. Amounts above what the invoice allows return 422 `total_amount_exceeds_invoice_amount`.

A visible catalog invoice in another state, including one already voided, returns 422 with `not_voidable`. A missing, deleted, or generating invoice returns 404.

Requires the product catalog to be enabled and `invoice` write permission on the API key.

```
lago v2 invoices void <lago_id> [flags]
```

### Examples

```
  lago v2 invoices void <lago_id> --input @payload.json
  lago v2 invoices void <lago_id> --input @payload.json --output json  # full resource
```

### Options

```
      --credit-amount string          Part of the credit note to issue as credit for the customer's next invoices, in cents. Used only when 'generate_credit_note' is 'true'. With 'refund_amount', it cannot exceed the creditable amount of the invoice. Defaults to '0'.
      --generate-credit-note string   Whether to issue a credit note for the voided invoice. Requires a premium license. Lago issues a credit note for 'credit_amount' plus 'refund_amount', then a voided credit note for what remains creditable. Defaults to 'false'.
  -h, --help                          help for void
      --input string                  Complete JSON request body or @file.json
      --refund-amount string          Part of the credit note to refund to the customer, in cents. Used only when 'generate_credit_note' is 'true'. It cannot exceed the refundable amount of the invoice. Defaults to '0'.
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
