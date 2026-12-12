## lago v2 invoices payment-url

Create an invoice payment URL

### Synopsis

Returns the URL of a payment page hosted by the customer's payment provider, where the customer can pay the invoice. Lago reuses the open payment page of the invoice until it expires.

The invoice must be finalized and not paid yet, otherwise Lago returns 422 `invalid_invoice_status_or_payment_status`. The customer needs a payment provider and a customer account at that provider: without them, Lago returns 422 `no_linked_payment_provider`, `missing_payment_provider` or `missing_payment_provider_customer`. GoCardless returns 422 `invalid_payment_provider`. A Stripe customer that pays only with shared payment tokens returns 422 `payment_url_not_available_for_shared_payment_token`. When Stripe limits the request rate, Lago returns 429: retry later.

Requires the product catalog to be enabled and `invoice` write permission on the API key.

```
lago v2 invoices payment-url <lago_id> [flags]
```

### Examples

```
  lago v2 invoices payment-url <lago_id>
```

### Options

```
  -h, --help   help for payment-url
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
