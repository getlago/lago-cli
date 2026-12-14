## lago v2 webhook-endpoints get

Retrieve webhook endpoint

### Synopsis

Retrieves the webhook endpoint with its URL, event subscriptions and signature algorithm. Request `expands[]=signing_keys` to include the keys that verify its deliveries.

Requires the product catalog to be enabled and `webhook_endpoint` read permission on the API key. Requesting `expands[]=signing_keys` also requires `webhook_endpoint` write permission and returns 403 without it.

```
lago v2 webhook-endpoints get <lago_id> [flags]
```

### Examples

```
  lago v2 webhook-endpoints get <lago_id>
```

### Options

```
      --expands string            Related records to include in the response. 'signing_keys' adds the secrets that verify the endpoint's deliveries.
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

* [lago v2 webhook-endpoints](lago_v2_webhook-endpoints)	 - Manage Lago webhook endpoints
