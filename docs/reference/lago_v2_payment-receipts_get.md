## lago v2 payment-receipts get

Retrieve payment receipt

### Synopsis

Retrieves a payment receipt by its Lago ID, with links to its files. Use `expands[]=payment` to include the payment it acknowledges.

Requires the product catalog to be enabled and `invoice` read permission on the API key.

```
lago v2 payment-receipts get <lago_id> [flags]
```

### Examples

```
  lago v2 payment-receipts get <lago_id>
```

### Options

```
      --expands string            Related records to include in this response. An unsupported name returns a 400 'invalid_expand' error.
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

* [lago v2 payment-receipts](lago_v2_payment-receipts)	 - Manage Lago payment receipts
