## lago v2 customers delete

Delete customer

### Synopsis

Deletes the customer and returns it with `deleted_at` set. The customer no longer appears in lists and lookups. In a background job, Lago also terminates the customer's active subscriptions, cancels its pending subscriptions, finalizes its draft invoices, and terminates its active coupons and wallets.

A new customer can then reuse the same `external_id`.

Requires the product catalog to be enabled and `customer` write permission on the API key.

```
lago v2 customers delete <external_id> [flags]
```

### Examples

```
  lago v2 customers delete <external_id>
  lago v2 customers delete <external_id> --output json  # full resource
```

### Options

```
  -h, --help   help for delete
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
