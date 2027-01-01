## lago v2 invoices get

Retrieve invoice

### Synopsis

Retrieves an invoice of the product catalog by its Lago ID. Use `expands[]` to include its fees, taxes, customer, contracts, custom sections, errors or applied wallet credits.

`expands[]=fees` on an invoice with more than 1,000 fees returns 400 `expansion_too_large`. Page through its fees with `GET /fees?lago_invoice_id={lago_id}` instead.

Requires the product catalog to be enabled and `invoice` read permission on the API key.
`expands[]=applied_wallet_credits` also requires `contract_wallet` read permission. Without it, the request returns 403 `read_action_not_allowed_for_contract_wallet`.

```
lago v2 invoices get <lago_id> [flags]
```

### Examples

```
  lago v2 invoices get <lago_id>
```

### Options

```
      --expands string            Related records to include in the invoice, one level deep. Repeat the parameter for each one, as in 'expands[]=fees&expands[]=customer'. Another name returns 400 'invalid_expand'.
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

* [lago v2 invoices](lago_v2_invoices)	 - Manage Lago invoices
