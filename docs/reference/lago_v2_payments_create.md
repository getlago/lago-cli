## lago v2 payments create

Create payment

### Synopsis

Records a payment received outside Lago, such as a bank transfer, on an invoice. Lago adds the amount to the invoice's paid amount. Once payments and credit notes cover the invoice total, the invoice `payment_status` becomes `succeeded` and Lago sends the `invoice.payment_status_updated` webhook. When the organization issues payment receipts, Lago creates one in the background.

The invoice must be `finalized` or `open`, and the organization needs a premium license: otherwise the request returns a 403 error. An `advance_fees` invoice skips these two checks, unless it was regenerated from a voided invoice. The amount cannot exceed the amount still due on the invoice, and an invoice of type `credit` must be paid in full in one payment. A `credit_purchase` invoice accepts a payment only once it is `finalized`: before that, the request returns a 404 error.

Requires the product catalog to be enabled and `payment` write permission on the API key.

```
lago v2 payments create [flags]
```

### Examples

```
  lago v2 payments create --input @payload.json
  lago v2 payments create --input @payload.json --output json  # full resource
```

### Options

```
      --amount-cents string   Amount received, in the smallest unit of the invoice currency, such as cents. A positive integer, at most the amount still due on the invoice. For an invoice of type 'credit', exactly its total.
  -h, --help                  help for create
      --input string          Complete JSON request body or @file.json
      --invoice-id string     Lago ID of the invoice that the payment settles. An unknown invoice returns a 404 error.
      --paid-at string        When the customer paid, as an ISO 8601 date and time. Lago uses it as the payment's 'created_at'. Defaults to the time of the request. An invalid value returns a 422 'invalid_date' error.
      --reference string      Reference of the payment in your records, such as a bank transfer reference. 1 to 40 characters.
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

* [lago v2 payments](lago_v2_payments)	 - Manage Lago payments
