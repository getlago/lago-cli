## lago v2 billable-metrics update

Update billable metric

### Synopsis

Updates the fields sent and keeps the others. Lago sends the `billable_metric.updated` webhook.

Once a plan or a product, including a deleted product, uses the metric, only the name, description and permitted filter changes can be updated. Changing `code`, `aggregation_type`, `weighted_interval`, `field_name`, `recurring`, `rounding_function`, `rounding_precision` or `expression` returns 422 with `attached_to_plan`, or `attached_to_product` when only products use it. Sending a field's current value is accepted. Filter values referenced by product filters cannot be removed.

Requires the product catalog to be enabled and `billable_metric` write permission on the API key.

```
lago v2 billable-metrics update <code> [flags]
```

### Examples

```
  lago v2 billable-metrics update <code> --input @payload.json
  lago v2 billable-metrics update <code> --input @payload.json --output json  # full resource
```

### Options

```
      --aggregation-type string     How Lago turns the matching events into billable units. 'count_agg' counts events, 'sum_agg' adds the values of 'field_name', 'max_agg' keeps the highest value, 'unique_count_agg' counts distinct values, 'weighted_sum_agg' weights each value by how long it applies, and 'latest_agg' uses the value from the matching event with the latest timestamp. Required on creation.; one of: count_agg, sum_agg, max_agg, unique_count_agg, weighted_sum_agg, latest_agg
      --code string                 Unique code of the billable metric in the organization. Usage events send this code in their 'code' field to be measured by the metric. Required on creation, and it cannot change once a plan or a product uses the metric.
      --description string          Free-text description of the billable metric. Send 'null' to remove it.
      --expression string           Formula Lago evaluates on each event it receives, to compute the value stored in the property named by 'field_name'. It reads 'event.code', 'event.timestamp' and 'event.properties.<name>', and supports '+', '-', '*', '/' and the functions 'ceil', 'floor', 'round', 'concat', 'least' and 'greatest'. A formula that cannot be parsed returns 422. Send 'null' or an empty string to remove it.
      --field-name string           Key in the event 'properties' whose value the metric aggregates. Required for every 'aggregation_type' except 'count_agg', which ignores it and stores 'null'. When 'expression' is set, Lago writes the result of the expression to this property.
      --filters string              Event properties whose values can be priced separately. On update, the list replaces the existing filters: a filter that is not sent is deleted, and an empty array deletes them all. A filter or value that a product filter uses cannot be removed and returns 422.
  -h, --help                        help for update
      --input string                Complete JSON request body or @file.json
      --name string                 Name of the billable metric, shown in the Lago app. Required on creation.
      --recurring string            Whether the aggregated units carry over to the next billing period instead of restarting from 0. Defaults to 'false' on creation. Must be 'false' when 'aggregation_type' is 'count_agg', 'max_agg' or 'latest_agg'.
      --rounding-function string    Rounding applied to the aggregated units: 'ceil' rounds up, 'floor' rounds down and 'round' rounds to the nearest value, to 'rounding_precision' decimal places. 'null' keeps the units unrounded.; one of: ceil, floor, round,
      --rounding-precision string   Number of decimal places kept when 'rounding_function' is set. A negative value rounds to tens, hundreds and so on. 'null' counts as 0.
      --weighted-interval string    Time unit used to weight values when 'aggregation_type' is 'weighted_sum_agg'. Required for that aggregation, and 'seconds' is the only value. Other aggregations ignore it.; one of: seconds,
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
