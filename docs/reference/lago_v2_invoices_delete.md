## lago v2 invoices delete

Delete invoice

### Synopsis

Deletes a draft invoice, with its draft credit notes, and sends the `invoice.deleted` webhook. The response returns the invoice with the status `deleted`. The invoice is then no longer listed or retrievable.

A visible catalog invoice in another state returns 422 with `not_deletable`. A missing or already deleted invoice returns 404. A draft already synchronized to an integration returns 422 `invoice_synced_to_external_system`.

Requires the product catalog to be enabled and `invoice` write permission on the API key.

```
lago v2 invoices delete <lago_id> [flags]
```

### Examples

```
  lago v2 invoices delete <lago_id>
  lago v2 invoices delete <lago_id> --output json  # full resource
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

* [lago v2 invoices](lago_v2_invoices)	 - Manage Lago invoices
