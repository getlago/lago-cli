## lago v2 product-categories update

Update product category

### Synopsis

Updates the fields sent and keeps the others. Once a rate card of one of its products is applied to a plan or a contract, a new `code` returns 422. Lago sends the `product_category.updated` webhook.

Requires the product catalog to be enabled and `product_category` write permission on the API key.

```
lago v2 product-categories update <code> [flags]
```

### Examples

```
  lago v2 product-categories update <code> --input @payload.json
  lago v2 product-categories update <code> --input @payload.json --output json  # full resource
```

### Options

```
      --code string                   Unique code of the product category in the organization. Products and the category endpoints refer to the category by this code. Letters, digits, '_', '-' and '.' are allowed. On update, it cannot change once a rate card of one of its products is applied to a plan or a contract.
      --description string            Free-text description of the product category. Send 'null' to remove it.
  -h, --help                          help for update
      --input string                  Complete JSON request body or @file.json
      --invoice-display-name string   Name of the category on invoices, where it groups the fees of its products. Lago uses 'name' when it is blank or 'null'.
      --name string                   Name of the product category, shown in the Lago app. Invoices use it when 'invoice_display_name' is blank.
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
