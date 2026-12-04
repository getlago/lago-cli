## lago v2 feature-privileges update

Update a privilege

### Synopsis

Updates the name and select options. PUT and PATCH accept partial updates. Existing select options cannot be removed. The code and value type cannot be changed. Requires the product catalog to be enabled and feature read or write permission on the API key, according to the HTTP method.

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
      --name string             Privilege name.
      --select-options string   Complete list of allowed values for a select privilege. Existing options cannot be removed. Ignored for other privilege types.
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
