## lago v2 invoices retry-payment

Retry invoice payment

### Synopsis

Starts a new payment attempt for the invoice. Lago charges the payment method in the body, or else the payment method of the invoice's contract or the customer's default one. The charge runs in the background through the customer's payment provider, and Lago answers 200 with an empty body. Follow `payment_status` or the payment webhooks for the outcome. When the customer has no payment provider, Lago sends the `invoice.payment_failure` webhook with `customer_must_have_payment_provider`.

Draft, voided and paid invoices return 422 `invalid_status`. An invoice whose payment is still being processed returns 422 `payment_processor_is_currently_handling_payment`. A payment method that Lago cannot use, such as one of another customer or a Stripe shared payment token, returns 422 `invalid_payment_method`.

Requires the product catalog to be enabled and `invoice` write permission on the API key.

```
lago v2 invoices retry-payment <lago_id> [flags]
```

### Examples

```
  lago v2 invoices retry-payment <lago_id> --input @payload.json
  lago v2 invoices retry-payment <lago_id> --input @payload.json --output json  # full resource
```

### Options

```
  -h, --help                         help for retry-payment
      --input string                 Complete JSON request body or @file.json
      --payment-method-id string     Lago ID of a saved payment method of the billed customer. When omitted with the 'provider' type, Lago charges the customer's default payment method.
      --payment-method-type string   How to collect the payment. 'provider' charges a payment method through the customer's payment provider. 'manual' skips the automatic charge, for a payment you record yourself. Set it to 'provider' when you send 'payment_method_id'.; one of: provider, manual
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
