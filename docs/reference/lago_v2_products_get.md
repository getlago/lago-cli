## lago v2 products get

Retrieve product

### Synopsis

Retrieves a product by its code. A deleted product returns 404. Request `expands[]=product_category` or `expands[]=billable_metric` to include the related records.

Requires the product catalog to be enabled and `product` read permission on the API key.

```
lago v2 products get <code> [flags]
```

### Examples

```
  lago v2 products get <code>
```

### Options

```
      --expands string            Related records to include in the response. 'product_category' adds the category and 'billable_metric' adds the billable metric. Repeat the parameter to request both. Any other name returns 400.
  -h, --help                      help for get
      --watch                     Poll and re-render when the response changes
      --watch-interval duration   Polling interval used with --watch (default 2s)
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
