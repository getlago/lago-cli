## lago v2 customers get

Retrieve customer

### Synopsis

Retrieves a customer by its `external_id`, with its shipping address. Use `expands[]` to include its metadata, taxes or integration mappings.

Requires the product catalog to be enabled and `customer` read permission on the API key.

```
lago v2 customers get <external_id> [flags]
```

### Examples

```
  lago v2 customers get <external_id>
```

### Options

```
      --expands string            Related records to include in this response. Repeat 'expands[]' to request several. An unsupported name returns a 400 'invalid_expand' error.
  -h, --help                      help for get
      --watch                     Poll and re-render when the response changes
      --watch-interval duration   Polling interval used with --watch (default 2s)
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

* [lago v2 customers](lago_v2_customers)	 - Manage Lago customers
