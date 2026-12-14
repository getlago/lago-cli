## lago v2 credit-notes update

Update credit note

### Synopsis

Updates the refund status or the metadata of a credit note. Send only the fields to change. PUT and PATCH take the same body. Metadata keys are merged into the existing metadata. Use the metadata endpoints to replace or delete it.

Lago sends no webhook for this change. A draft credit note returns 404.

Requires the product catalog to be enabled and `credit_note` write permission on the API key.

```
lago v2 credit-notes update <lago_id> [flags]
```

### Examples

```
  lago v2 credit-notes update <lago_id> --input @payload.json
  lago v2 credit-notes update <lago_id> --input @payload.json --output json  # full resource
```

### Options

```
  -h, --help                   help for update
      --input string           Complete JSON request body or @file.json
      --metadata string        Metadata keys to add or change. Lago merges them into the existing metadata and keeps the other keys. At most 50 keys in total. Keys are strings of up to 100 characters. Values are strings of up to 255 characters, or 'null'.
      --refund-status string   Status to record for the refund part, for example after a refund made outside Lago. 'succeeded' also records the refund time. Another value returns 422 'value_is_invalid'.; one of: pending, succeeded, failed,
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
