## lago payments create

Create a payment

### Synopsis

This endpoint is used to create a manual payment. This is a premium feature.

```
lago payments create [flags]
```

### Examples

```
  lago payments create --input @payload.json
  lago payments create --input @payload.json --output json  # full resource
```

### Options

```
      --amount-cents string   The payment amount in cents. It must be greater than zero.
  -h, --help                  help for create
      --input string          Complete JSON request body or @file.json
      --invoice-id string     Unique identifier of the invoice the payment is recorded on, created by Lago.
      --paid-at string        The date the payment was made. It is returned as the payment's 'created_at'. When omitted, the date and time of the request is used.
      --reference string      Reference for the payment, such as the bank transfer or cheque number.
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

* [lago payments](lago_payments)	 - Manage Lago payments
