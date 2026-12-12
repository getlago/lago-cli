## lago v2 feature-privileges update

Update a privilege

### Synopsis

Updates the fields sent and keeps the others. Only `name` and `select_options` can change. New `select_options` replace the list and must keep every current value, or the request returns a 422 `select_option_removal_not_allowed` error on `select_options`. Lago sends the `feature.updated` webhook, and `plan.updated` for each plan that grants the feature, even when nothing changed.

Requires the product catalog to be enabled and `feature` write permission on the API key.

```
lago v2 feature-privileges update <feature_code> <code> [flags]
```

### Examples

```
  lago v2 feature-privileges update <feature_code> <code> --input @payload.json
  lago v2 feature-privileges update <feature_code> <code> --input @payload.json --output json  # full resource
```

### Options

```
  -h, --help                    help for update
      --input string            Complete JSON request body or @file.json
      --name string             Name of the privilege, shown in the Lago app. Send 'null' to remove it.
      --select-options string   Complete list of values that entitlements can choose from, for a 'select' privilege. It replaces the current list and must keep every current value, or the request returns 422. Ignored for the other types.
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

* [lago v2 feature-privileges](lago_v2_feature-privileges)	 - Manage Lago feature privileges
