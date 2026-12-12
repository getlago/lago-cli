## lago customers current-usage

Retrieve customer current usage

### Synopsis

This endpoint enables the retrieval of the usage-based billing data for a customer within the current period.

```
lago customers current-usage <external_customer_id> [flags]
```

### Examples

```
  lago customers current-usage <external_customer_id>
```

### Options

```
      --apply-taxes string                Optional flag to determine if taxes should be applied. Defaults to 'true' if not provided or if null.
      --billable-metric-code string       Filter usage to a specific billable metric by its code.
      --charge-code string                Filter usage to a specific charge by its code. Replaces deprecated 'filter_by_charge_code'.
      --charge-id string                  Filter usage to a specific charge by its Lago ID (UUID). Replaces deprecated 'filter_by_charge_id'.
      --external-subscription-id string   The unique identifier of the subscription within your application.
      --filter-by-charge-code string      **Deprecated.** Filter usage to a specific charge by its code.
      --filter-by-charge-id string        **Deprecated.** Filter usage to a specific charge by its Lago ID (UUID).
      --filter-by-group stringArray       **Deprecated.** Filter usage by pricing group. Pass key/value pairs as query parameters, e.g. 'filter_by_group[cloud]=aws'. Pass a JSON object, such as --filter-by-group '{"cloud":"aws"}', or key=value pairs, such as --filter-by-group cloud=aws; repeat the flag for more pairs.
      --filter-by-presentation string     Filter 'presentation_breakdowns' by a JSON-encoded array of presentation group key values. Only breakdowns matching the provided values will be returned. Pass an empty array to disable 'presentation_breakdowns' entirely.
      --full-usage string                 When 'true', returns usage since the subscription started instead of the current billing period. It requires the granular lifetime usage add-on, at least one of 'charge_id', 'charge_code', 'billable_metric_code' or 'group' (or their deprecated 'filter_by_*' equivalents), and a subscription without prorated charges. The request returns '405' when one of these conditions is not met.
      --group stringArray                 Filter usage by pricing group. Pass key/value pairs as query parameters, e.g. 'group[cloud]=aws'. Replaces deprecated 'filter_by_group'. Pass a JSON object, such as --group '{"cloud":"aws"}', or key=value pairs, such as --group cloud=aws; repeat the flag for more pairs.
  -h, --help                              help for current-usage
      --skip-grouping string              When 'true', the usage of a charge is not split by the pricing group keys of its billable metric, so 'grouped_usage' comes back empty and the units and amounts of the charge are returned as a single total.
      --watch                             Poll and re-render when the response changes
      --watch-interval duration           Polling interval used with --watch (default 2s)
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

* [lago customers](lago_customers)	 - Manage Lago customers
