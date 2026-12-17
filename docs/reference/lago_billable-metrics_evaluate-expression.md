## lago billable-metrics evaluate-expression

Evaluate an expression for a billable metric

### Synopsis

This endpoint evaluates an expression against a test event. Use it to check an expression before you set it on a billable metric.

```
lago billable-metrics evaluate-expression [flags]
```

### Examples

```
  lago billable-metrics evaluate-expression --input @payload.json
```

### Options

```
      --event-code string         The code that identifies a targeted billable metric.
      --event-properties string   This field represents additional properties associated with the event. They can be used when evaluating the expression.
      --event-timestamp string    This field captures the Unix timestamp in seconds indicating the occurrence of the event in Coordinated Universal Time (UTC).
                                  If this timestamp is not provided, the API will automatically set it to the time of event reception.
      --expression string         Expression used to calculate the event units. The expression is evaluated for each event and the result is then used to calculate the total aggregated units.
                                  Event values are read with 'event.code', 'event.timestamp' and 'event.properties.<name>'.
                                  Accepted functions are 'ceil', 'concat', 'floor', 'greatest', 'least' and 'round' as well as '+', '-', '/' and '*' operations.
                                  'ceil', 'floor' and 'round' accept an optional second parameter to specify the number of decimals.
  -h, --help                      help for evaluate-expression
      --input string              Complete JSON request body or @file.json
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

* [lago billable-metrics](lago_billable-metrics)	 - Manage Lago billable metrics
