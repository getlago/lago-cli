## lago v2 credit-notes download-xml

Download a credit note XML

### Synopsis

Returns the credit note with its `xml_url` when the electronic XML file already exists. Otherwise, Lago generates it in the background and answers 202 with an empty body. Retrieve the credit note later to read `xml_url`.

Lago generates the XML only when e-invoicing is enabled on the billing entity of the credited invoice. Otherwise the 202 response is returned and `xml_url` stays `null`.

Requires the product catalog to be enabled and `credit_note` write permission on the API key.

```
lago v2 credit-notes download-xml <lago_id> [flags]
```

### Examples

```
  lago v2 credit-notes download-xml <lago_id>
```

### Options

```
  -h, --help   help for download-xml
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
