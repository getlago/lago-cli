## lago v2 billable-metrics delete

Delete billable metric

### Synopsis

Deletes the billable metric, with its filters, charges and alerts. Products that use it keep a reference to the deleted metric. Lago refreshes the draft invoices of plans that use it, and sends the `billable_metric.deleted` webhook. A metric whose filters a product filter uses cannot be deleted and returns 422.

Requires the product catalog to be enabled and `billable_metric` write permission on the API key.

```
lago v2 billable-metrics delete <code> [flags]
```

### Examples

```
  lago v2 billable-metrics delete <code>
  lago v2 billable-metrics delete <code> --output json  # full resource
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

* [lago v2 billable-metrics](lago_v2_billable-metrics)	 - Manage Lago billable metrics
