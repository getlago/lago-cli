## lago v2 products create

Create product

### Synopsis

Creates a product. A `metered` product needs `billable_metric_code`, and a `fixed` product must not send one. An unknown `billable_metric_code` or `product_category_code` returns 404. Lago sends the `product.created` webhook.

Requires the product catalog to be enabled and `product` write permission on the API key.

```
lago v2 products create [flags]
```

### Examples

```
  lago v2 products create --input @payload.json
  lago v2 products create --input @payload.json --output json  # full resource
```

### Options

```
      --billable-metric-code string    Code of the billable metric that measures the usage of the product. Required when 'product_type' is 'metered' and rejected when it is 'fixed'. An unknown code returns 404. It cannot change after creation.
      --code string                    Unique code of the product in the organization. Rate cards and the product endpoints refer to the product by this code. Letters, digits, '_', '-' and '.' are allowed.
      --description string             Free-text description of the product.
  -h, --help                           help for create
      --input string                   Complete JSON request body or @file.json
      --invoice-display-name string    Name of the product on invoices. Lago uses 'name' when it is blank or 'null'.
      --name string                    Name of the product, shown in the Lago app. Invoices use it when 'invoice_display_name' is blank.
      --product-category-code string   Code of the category the product belongs to. Omit it, or send 'null' or an empty string, to leave the product uncategorized. An unknown code returns 404.
      --product-type string            How the product is billed. A 'metered' product prices the usage that its billable metric measures. A 'fixed' product has no billable metric and bills one fee per billing period. It cannot change after creation.; one of: metered, fixed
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
