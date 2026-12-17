## lago billable-metrics update

Update a billable metric

### Synopsis

This endpoint updates an existing billable metric representing a pricing component of your application.

Once the billable metric is used by a plan charge or a product, only `name`, `description` and `filters` are applied. The other fields are ignored.

```
lago billable-metrics update <code> [flags]
```

### Examples

```
  lago billable-metrics update <code> --input @payload.json
  lago billable-metrics update <code> --input @payload.json --output json  # full resource
```

### Options

```
      --aggregation-type string     Aggregation method used to compute usage for this billable metric.; one of: count_agg, sum_agg, max_agg, unique_count_agg, weighted_sum_agg, latest_agg
      --code string                 Unique code used to identify the billable metric associated with the API request. This code associates each event with the correct metric.
      --description string          Internal description of the billable metric.
      --expression string           Expression used to calculate the event units. The expression is evaluated for each event and the result is then used to calculate the total aggregated units.
                                    Event values are read with 'event.code', 'event.timestamp' and 'event.properties.<name>'.
                                    Accepted functions are 'ceil', 'concat', 'floor', 'greatest', 'least' and 'round' as well as '+', '-', '/' and '*' operations.
                                    'ceil', 'floor' and 'round' accept an optional second parameter to specify the number of decimals.
      --field-name string           Property of the billable metric used for aggregating usage data. It is required for every aggregation type except 'count_agg', which ignores it and stores 'null'.
      --filters string              List of filters of the billable metric. Each 'key' can be sent only once. On update, this list replaces the existing filters: a filter that is not sent is deleted.
  -h, --help                        help for update
      --input string                Complete JSON request body or @file.json
      --name string                 Name of the billable metric.
      --recurring string            Defines if the billable metric is persisted billing period over billing period.

                                    - If set to 'true': the accumulated number of units calculated from the previous billing period is persisted to the next billing period.
                                    - If set to 'false': the accumulated number of units is reset to 0 at the end of the billing period.
                                    - If not defined in the request, default value is 'false'.
                                    - It cannot be set to 'true' when 'aggregation_type' is 'count_agg', 'max_agg' or 'latest_agg'.
      --rounding-function string    Rounding applied to the aggregated number of units. Possible values are 'round', 'ceil' and 'floor'. When it is not set, the units are not rounded.; one of: ceil, floor, round,
      --rounding-precision string   Number of decimal places kept when 'rounding_function' is applied. It can be a positive or negative value, and it defaults to 0.
      --weighted-interval string    Parameter exclusively utilized in conjunction with the 'weighted_sum_agg' aggregation type. It serves to adjust the aggregation result by assigning weights and proration to the result based on time intervals. It is required when 'aggregation_type' is 'weighted_sum_agg', and 'seconds' is the only accepted value.; one of: seconds,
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
