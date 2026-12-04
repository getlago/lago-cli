## lago v2 feature-privileges create

Create a privilege

### Synopsis

Adds a privilege to the feature. At most 50 privileges are allowed per feature. Omitted value_type defaults to string. Requires the product catalog to be enabled and feature read or write permission on the API key, according to the HTTP method.

```
lago v2 feature-privileges create <feature_code> [flags]
```

### Examples

```
  lago v2 feature-privileges create <feature_code> --input @payload.json
  lago v2 feature-privileges create <feature_code> --input @payload.json --output json  # full resource
```

### Options

```
      --code string             Unique privilege code within the feature.
  -h, --help                    help for create
      --input string            Complete JSON request body or @file.json
      --name string             Privilege name.
      --select-options string   Allowed string values. Required and nonempty for a select privilege; ignored for other types.
      --value-type string       Type of entitlement values. Omitted or null defaults to string.; one of: integer, string, boolean, select,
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
