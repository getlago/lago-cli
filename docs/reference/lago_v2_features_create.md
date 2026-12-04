## lago v2 features create

Create a feature

### Synopsis

Creates a feature and optionally up to 50 initial privileges. Requires the product catalog to be enabled and feature read or write permission on the API key, according to the HTTP method.

```
lago v2 features create [flags]
```

### Examples

```
  lago v2 features create --input @payload.json
  lago v2 features create --input @payload.json --output json  # full resource
```

### Options

```
      --code string          Unique feature code within the organization.
      --description string   Feature description.
      --expands string       Relationships to include. Only the listed expansions are supported.
  -h, --help                 help for create
      --input string         Complete JSON request body or @file.json
      --name string          Feature name.
      --privileges string    Initial privileges. At most 50 privileges are allowed.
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

* [lago v2 features](lago_v2_features)	 - Manage Lago features
