## lago v2 invoices resend-email

Resend an invoice email

### Synopsis

Sends the invoice email again, to the customer or to the recipients in the body. Lago sends it in the background and answers 200 with an empty body.

Requires a premium license, otherwise Lago returns 403 `premium_license_required`. The invoice must be finalized, otherwise Lago returns 422 `invoice_not_finalized`. Lago also returns 422 when the billing entity has no email or sender address, when the invoice has a zero fees amount, when no recipient is left, or when an address is not valid.

Requires the product catalog to be enabled and `invoice` write permission on the API key.

```
lago v2 invoices resend-email <lago_id> [flags]
```

### Examples

```
  lago v2 invoices resend-email <lago_id> --input @payload.json
  lago v2 invoices resend-email <lago_id> --input @payload.json --output json  # full resource
```

### Options

```
      --bcc string     Email addresses to copy on the email without showing them to the other recipients.
      --cc string      Email addresses to copy on the email. Every recipient can see them.
  -h, --help           help for resend-email
      --input string   Complete JSON request body or @file.json
      --to string      Email addresses to send the document to. When omitted or empty, Lago sends it to the customer's email address.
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
