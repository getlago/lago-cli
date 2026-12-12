## lago v2 credit-notes download-pdf

Download a credit note PDF

### Synopsis

Returns the credit note with its `file_url` when the PDF already exists. Otherwise, Lago generates the PDF in the background and answers 202 with an empty body. Lago sends the `credit_note.generated` webhook once the PDF is ready: retrieve the credit note then to read `file_url`.

Requires the product catalog to be enabled and `credit_note` write permission on the API key.

```
lago v2 credit-notes download-pdf <lago_id> [flags]
```

### Examples

```
  lago v2 credit-notes download-pdf <lago_id>
  lago v2 credit-notes download-pdf <lago_id> --output json  # full resource
```

### Options

```
  -h, --help   help for download-pdf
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
