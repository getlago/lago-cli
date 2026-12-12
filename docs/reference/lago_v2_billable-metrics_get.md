## lago v2 billable-metrics get

Retrieve billable metric

### Synopsis

Retrieves a billable metric by its code. A deleted metric returns 404. Request `expands[]=filters` to include its filters.

Requires the product catalog to be enabled and `billable_metric` read permission on the API key.

```
lago v2 billable-metrics get <code> [flags]
```

### Examples

```
  lago v2 billable-metrics get <code>
```

### Options

```
      --expands string            Related records to include in the response. 'filters' adds the filters of the metric. Any other name returns 400.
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

* [lago v2 billable-metrics](lago_v2_billable-metrics)	 - Manage Lago billable metrics
