## lago v2 payment-requests create

Create payment request

### Synopsis

Creates a payment request for the outstanding balances of the customer’s matching invoices and sends the `payment_request.created` webhook. Lago attempts collection in the background when a payment provider is available. If it cannot start collection, it queues a payment request email. A successful response means the request was created.

Lago ignores invoice IDs that do not match one of this customer’s non-deleted invoices. If none match, or the customer is unknown, the request returns 404. The matched invoices must be overdue, ready for payment, and share a currency and billing entity. A premium license is required.

Requires the product catalog to be enabled and `payment_request` write permission on the API key.

```
lago v2 payment-requests create [flags]
```

### Examples

```
  lago v2 payment-requests create --input @payload.json
  lago v2 payment-requests create --input @payload.json --output json  # full resource
```

### Options

```
      --email string                                Email address to send the payment request to. Defaults to the customer's 'email'.
      --external-customer-id string                 ID in your system of the customer to ask for payment, its 'external_id'. An unknown customer returns a 404 error.
  -h, --help                                        help for create
      --input string                                Complete JSON request body or @file.json
      --lago-invoice-ids string                     Lago IDs of the customer's overdue invoices to collect together. Lago ignores IDs that do not match one of this customer’s non-deleted invoices, and returns a 404 error when none match. The invoices must be ready for payment processing and share one currency and one billing entity, otherwise the request returns a 422 error.
      --payment-method-payment-method-id string     Lago ID of a saved payment method of the billed customer. When omitted with the 'provider' type, Lago charges the customer's default payment method.
      --payment-method-payment-method-type string   How to collect the payment. 'provider' charges a payment method through the customer's payment provider. 'manual' skips the automatic charge, for a payment you record yourself. Set it to 'provider' when you send 'payment_method_id'.; one of: provider, manual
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

* [lago v2 payment-requests](lago_v2_payment-requests)	 - Manage Lago payment requests
