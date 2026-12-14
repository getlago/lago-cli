## lago v2 payment-receipts resend-email

Resend a payment receipt email

### Synopsis

Sends the payment receipt by email again, in a background job, and returns an empty body. Without `to`, Lago sends it to the customer's `email`. Lago sends it even when the billing entity's `email_settings` leave out `payment_receipt.created`.

The organization needs a premium license: otherwise the request returns a 403 `premium_license_required` error. A billing entity without an email address or sender address, a request without any recipient, or an invalid address returns a 422 error. A receipt whose invoice or payment request no longer exists returns a 422 `payable_not_found` error.

Requires the product catalog to be enabled and `invoice` write permission on the API key.

```
lago v2 payment-receipts resend-email <lago_id> [flags]
```

### Examples

```
  lago v2 payment-receipts resend-email <lago_id> --input @payload.json
  lago v2 payment-receipts resend-email <lago_id> --input @payload.json --output json  # full resource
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

* [lago v2 payment-receipts](lago_v2_payment-receipts)	 - Manage Lago payment receipts
