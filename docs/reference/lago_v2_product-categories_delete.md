## lago v2 product-categories delete

Delete product category

### Synopsis

Deletes the category with its products, their filters, rate cards and rates, and the contract alerts on those products. A category with a product whose rate card is applied to a plan or a contract cannot be deleted and returns 422. Lago sends the `product_category.deleted` webhook, and no `product.deleted` webhook for its products.

Requires the product catalog to be enabled and `product_category` write permission on the API key.

```
lago v2 product-categories delete <code> [flags]
```

### Examples

```
  lago v2 product-categories delete <code>
  lago v2 product-categories delete <code> --output json  # full resource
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

* [lago v2 product-categories](lago_v2_product-categories)	 - Manage Lago product categories
