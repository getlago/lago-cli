## lago v2 invoices finalize

Finalize a draft invoice

### Synopsis

Recalculates a draft invoice, then finalizes it. Lago assigns the final number, sets the issue and due dates, applies the customer's available credit notes, and finalizes the draft credit notes of the invoice. It then sends the `invoice.created` webhook, generates the PDF, emails the invoice when the email settings of the billing entity include it, and starts the payment with the customer's payment provider.

When the customer's taxes come from a tax provider, Lago answers 200 with the invoice in `pending` status, and finalizes it once the taxes are applied. A draft already waiting for provider taxes returns 403 `cannot_finalize_with_pending_taxes`. A zero-amount draft becomes `closed` instead of `finalized` when the customer or billing entity does not finalize zero-amount invoices.

Only `contract` invoices can be finalized. Other types return 403. An invoice that is not a draft returns 404.

Requires the product catalog to be enabled and `invoice` write permission on the API key.

```
lago v2 invoices finalize <lago_id> [flags]
```

### Examples

```
  lago v2 invoices finalize <lago_id>
  lago v2 invoices finalize <lago_id> --output json  # full resource
```

### Options

```
  -h, --help   help for finalize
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
