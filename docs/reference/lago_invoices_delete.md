## lago invoices delete

Delete a draft invoice

### Synopsis

This endpoint is used for permanently deleting a `draft` invoice. Deleting a draft invoice removes it entirely: it never becomes accounts receivable, consumes no invoice number, and disappears from every list, export, and analytics surface. Only invoices in the `draft` status can be deleted; for a `finalized` invoice, void it instead.

A `405` error is returned with the code `not_deletable` when the invoice is not a draft, `invoice_synced_to_external_system` when the invoice has already been synced to an external system, and `credit_note_not_deletable` when one of the credit notes of the invoice cannot be deleted. The invoice and its credit notes are left untouched in all three cases.

```
lago invoices delete <lago_id> [flags]
```

### Examples

```
  lago invoices delete <lago_id>
  lago invoices delete <lago_id> --output json  # full resource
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

* [lago invoices](lago_invoices)	 - Manage Lago invoices
