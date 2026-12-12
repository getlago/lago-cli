## lago v2 products update

Update product

### Synopsis

Updates the fields sent and keeps the others. `product_type` and `billable_metric_code` cannot change. A `null` or empty `product_category_code` removes the category. Once a rate card of the product is applied to a plan or a contract, a new `code` or `product_category_code` returns 422. Lago sends the `product.updated` webhook.

Requires the product catalog to be enabled and `product` write permission on the API key.

```
lago v2 products update <code> [flags]
```

### Examples

```
  lago v2 products update <code> --input @payload.json
  lago v2 products update <code> --input @payload.json --output json  # full resource
```

### Options

```
      --code string                    New unique code of the product in the organization. Letters, digits, '_', '-' and '.' are allowed. It cannot change once a rate card of the product is applied to a plan or a contract.
      --description string             Free-text description of the product. Send 'null' to remove it.
  -h, --help                           help for update
      --input string                   Complete JSON request body or @file.json
      --invoice-display-name string    Name of the product on invoices. Lago uses 'name' when it is blank or 'null'.
      --name string                    Name of the product, shown in the Lago app. Invoices use it when 'invoice_display_name' is blank.
      --product-category-code string   Code of the category to move the product to. 'null' or an empty string removes the category. An unknown code returns 404. It cannot change once a rate card of the product is applied to a plan or a contract.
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
