## lago subscriptions create-subscription-alert

Create subscription alert(s)

### Synopsis

This endpoint allows you to create alerts for a subscription. Send a single alert object wrapped in `alert` key to create one alert, or an array of alert objects wrapped in `alerts` key to create multiple alerts atomically. A subscription accepts one alert per alert type, and one alert per pair of alert type and billable metric for the types based on a billable metric. A second one returns a `422` error with `alert_already_exists` on `base`. The code of the alert must be unique among the alerts of the subscription, and a code already taken returns a `422` error with `value_already_exist` on `code`.

```
lago subscriptions create-subscription-alert <external_id> [flags]
```

### Examples

```
  lago subscriptions create-subscription-alert <external_id> --input @payload.json
  lago subscriptions create-subscription-alert <external_id> --input @payload.json --output json  # full resource
```

### Options

```
  -h, --help                         help for create-subscription-alert
      --input string                 Complete JSON request body or @file.json
      --subscription-status string   Filter by subscription status. When provided, the subscription is looked up with this status instead of the default 'active' status. Possible values are 'pending', 'active', 'terminated', 'canceled', or 'incomplete'.; one of: pending, active, terminated, canceled, incomplete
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

* [lago subscriptions](lago_subscriptions)	 - Manage Lago subscriptions
