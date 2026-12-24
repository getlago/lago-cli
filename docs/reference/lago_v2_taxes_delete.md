## lago v2 taxes delete

Delete a tax

### Synopsis

Deletes the tax and removes it from every billing entity, customer, plan, rate card, contract and wallet that applied it. Lago removes it from draft invoices and refreshes them. Finalized invoices keep it. The response returns the tax with its `deleted_at`. A deleted tax returns 404, and its code can be used again.

Requires the product catalog to be enabled and `tax` write permission on the API key.

```
lago v2 taxes delete <code> [flags]
```

### Examples

```
  lago v2 taxes delete <code>
  lago v2 taxes delete <code> --output json  # full resource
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

* [lago v2 taxes](lago_v2_taxes)	 - Manage Lago taxes
