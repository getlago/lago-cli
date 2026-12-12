## lago v2 product-filters update

Update filter

### Synopsis

Updates the fields sent and keeps the others. Sending `values` replaces all the values of the filter. Once a rate card of the product is applied to a plan or a contract, a new `code` returns 422. While a contract that is not canceled has a rate card scoped to the filter, new `values` return 422. Lago sends the `product_filter.updated` webhook.

Requires the product catalog to be enabled and `product` write permission on the API key.

```
lago v2 product-filters update <product_code> <code> [flags]
```

### Examples

```
  lago v2 product-filters update <product_code> <code> --input @payload.json
  lago v2 product-filters update <product_code> <code> --input @payload.json --output json  # full resource
```

### Options

```
      --code string                   Unique code of the filter within its product. Rate cards and the filter endpoints refer to the filter by this code. Letters, digits, '_', '-' and '.' are allowed. On update, it cannot change once a rate card of the product is applied to a plan or a contract.
      --description string            Free-text description of the product filter. Send 'null' to remove it.
  -h, --help                          help for update
      --input string                  Complete JSON request body or @file.json
      --invoice-display-name string   Name of the filter on invoices, where it labels the fees of the matching usage under the product. Lago uses 'name' when it is blank or 'null'.
      --name string                   Name of the product filter, shown in the Lago app. Invoices use it when 'invoice_display_name' is blank.
      --values string                 Values of the billable metric filters that select the usage. An event matches when it has one of the listed values for each key. Two filters of a product cannot have the same values. On update, the list replaces the current values, and it cannot change while a contract that is not canceled has a rate card scoped to the filter.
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

* [lago v2 product-filters](lago_v2_product-filters)	 - Manage Lago product filters
