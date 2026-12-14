## lago v2 products delete

Delete product

### Synopsis

Deletes the product with its filters, its rate cards and their rates, and the contract alerts on the product. A product with a rate card applied to a plan or a contract cannot be deleted and returns 422. Lago sends the `product.deleted` webhook.

Requires the product catalog to be enabled and `product` write permission on the API key.

```
lago v2 products delete <code> [flags]
```

### Examples

```
  lago v2 products delete <code>
  lago v2 products delete <code> --output json  # full resource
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

* [lago v2 products](lago_v2_products)	 - Manage Lago products
