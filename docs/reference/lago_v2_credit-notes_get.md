## lago v2 credit-notes get

Retrieve credit note

### Synopsis

Retrieves a finalized credit note by its Lago ID. Use `expands[]` to include its items, taxes, customer, errors or metadata. A draft credit note, on a draft invoice, returns 404.

Requires the product catalog to be enabled and `credit_note` read permission on the API key.

```
lago v2 credit-notes get <lago_id> [flags]
```

### Examples

```
  lago v2 credit-notes get <lago_id>
```

### Options

```
      --expands string            Related records to include in the credit note, one level deep. Repeat the parameter for each one, as in 'expands[]=items&expands[]=applied_taxes'. Another name returns 400 'invalid_expand'.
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

* [lago v2 credit-notes](lago_v2_credit-notes)	 - Manage Lago credit notes
