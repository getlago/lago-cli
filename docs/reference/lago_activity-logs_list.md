## lago activity-logs list

List all activity logs

### Synopsis

This endpoint retrieves all existing activity logs that represent actions performed on application resources. Logs are returned from the most recent to the oldest. Logs older than the retention period of your organization are left out. The retention period is 30 days unless another one was set for your organization. This is a premium feature.

```
lago activity-logs list [flags]
```

### Examples

```
  lago activity-logs list
```

### Options

```
      --activity-sources string           Filter results by activity sources.
      --activity-types string             Filter results by activity types.
      --all                               Fetch every page
      --external-customer-id string       Unique identifier assigned to the customer in your application.
      --external-subscription-id string   External subscription ID
      --from-date string                  Filter activity logs logged at or after this date. A date or a full ISO 8601 datetime is accepted.
  -h, --help                              help for list
      --limit string                      Results per page (1-1000)
      --page string                       Page number. Defaults to 1. A value that is not a positive integer, such as '0', returns the first page.
      --per-page string                   Number of records per page. Defaults to 100. The maximum is 200, unless another maximum is configured for your organization. A value above the maximum returns a '422' error with 'value_is_out_of_range' on 'per_page'. A value that is not a positive integer, such as '0', returns the default number of records.
      --resource-ids string               Filter results by the unique identifiers of the resources the actions were applied to.
      --resource-types string             Filter results by resource types.
      --to-date string                    Filter activity logs logged at or before this date. A date or a full ISO 8601 datetime is accepted.
      --user-emails string                Filter results by the email of the user who performed the activity.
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

* [lago activity-logs](lago_activity-logs)	 - Manage Lago activity logs
