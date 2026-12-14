## lago payment-methods payment-method-set-as-default

Set the payment method as default

### Synopsis

This endpoint sets a payment method as the customer's default one. It is the payment method Lago uses when a payment is triggered without an explicit one. Any other default payment method of the customer is unset.
The payment methods of a customer are updated under a lock. When another request holds that lock, the endpoint returns a `422` error with the `lock_acquisition_failed` code and nothing is changed. The request can be retried.

```
lago payment-methods payment-method-set-as-default <lago_id> <external_customer_id> [flags]
```

### Examples

```
  lago payment-methods payment-method-set-as-default <lago_id> <external_customer_id>
  lago payment-methods payment-method-set-as-default <lago_id> <external_customer_id> --output json  # full resource
```

### Options

```
  -h, --help   help for payment-method-set-as-default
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

* [lago payment-methods](lago_payment-methods)	 - Manage Lago payment methods
