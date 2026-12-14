## lago v2 customers checkout-url

Create a customer checkout URL

### Synopsis

Generates a link to a page of the customer's payment provider, where the customer saves a payment method. Stripe, GoCardless, Adyen and MoneyHash support it. Send the request without a body. Lago does not send the `customer.checkout_url_generated` webhook for this request.

A customer not linked to a payment provider returns a 422 `no_linked_payment_provider` error. A Cashfree or Flutterwave customer returns a 422 `feature_not_supported` error. A Stripe customer whose `provider_payment_methods` need no setup, such as `crypto` only, returns a 422 error. A refusal from the provider returns a 422 `provider_error`.

Requires the product catalog to be enabled and `customer` write permission on the API key.

```
lago v2 customers checkout-url <customer_external_id> [flags]
```

### Examples

```
  lago v2 customers checkout-url <customer_external_id>
```

### Options

```
  -h, --help   help for checkout-url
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

* [lago v2 customers](lago_v2_customers)	 - Manage Lago customers
