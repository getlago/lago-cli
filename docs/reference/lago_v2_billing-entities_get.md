## lago v2 billing-entities get

Retrieve billing entity

### Synopsis

Retrieves a billing entity by its code. Use `expands[]` to include its taxes or its invoice custom sections.

Requires the product catalog to be enabled and `billing_entity` read permission on the API key.

```
lago v2 billing-entities get <code> [flags]
```

### Examples

```
  lago v2 billing-entities get <code>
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

* [lago v2 billing-entities](lago_v2_billing-entities)	 - Manage Lago billing entities
