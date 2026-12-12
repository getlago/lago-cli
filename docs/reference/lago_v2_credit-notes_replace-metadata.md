## lago v2 credit-notes replace-metadata

Replace credit note metadata

### Synopsis

Replaces all the metadata of a credit note with the object in the body. Keys missing from the body are removed. An omitted `metadata` sets an empty object. The response holds only the metadata.

A draft credit note returns 404. More than 50 keys, a key over 100 characters or a value over 255 characters returns 422.

Requires the product catalog to be enabled and `credit_note` write permission on the API key.

```
lago v2 credit-notes replace-metadata <credit_note_id> [flags]
```

### Examples

```
  lago v2 credit-notes replace-metadata <credit_note_id> --input @payload.json
  lago v2 credit-notes replace-metadata <credit_note_id> --input @payload.json --output json  # full resource
```

### Options

```
  -h, --help           help for replace-metadata
      --input string   Complete JSON request body or @file.json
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
