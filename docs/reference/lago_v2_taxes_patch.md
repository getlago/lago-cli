## lago v2 taxes patch

Partially update a tax

### Synopsis

Updates the fields sent and keeps the others, as `PUT` does. A new `code` already used by another tax that is not deleted returns 422. Lago refreshes the draft invoices of the customers the tax applies to. Finalized invoices keep the values they were issued with. The `applied_to_organization` field of API v1 is ignored.

Requires the product catalog to be enabled and `tax` write permission on the API key.

```
lago v2 taxes patch <code> [flags]
```

### Examples

```
  lago v2 taxes patch <code> --input @payload.json
  lago v2 taxes patch <code> --input @payload.json --output json  # full resource
```

### Options

```
      --code string          Unique code of the tax among the organization's taxes that are not deleted. Billing entities, customers, plans, rate cards, contracts and wallets apply the tax by listing this code in 'tax_codes'. Required on creation and cannot be blank.
      --description string   Free-text description of the tax. Send 'null' to remove it.
  -h, --help                 help for patch
      --input string         Complete JSON request body or @file.json
      --name string          Name of the tax, shown on invoices next to the taxed amounts. Required on creation and cannot be blank.
      --rate string          Tax rate in percent, such as '20' for 20%. Accepts a number or a decimal string. Required on creation.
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

* [lago v2 taxes](lago_v2_taxes)	 - Manage Lago taxes
