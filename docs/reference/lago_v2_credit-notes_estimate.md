## lago v2 credit-notes estimate

Estimate a credit note

### Synopsis

Computes the amounts and taxes that a credit note would have for the given fees, and the most you can credit or refund, without creating anything. Use the result to fill the amounts of the create request. The response always includes the items and applied taxes, and does not accept `expands[]`.

Requires a premium license, otherwise Lago returns 403. An unknown invoice or fee returns 404. An invoice that cannot be credited returns 422 `invalid_type_or_status`, and an amount above what a fee allows returns 422.

Requires the product catalog to be enabled and `credit_note` write permission on the API key.

```
lago v2 credit-notes estimate [flags]
```

### Examples

```
  lago v2 credit-notes estimate --input @payload.json
```

### Options

```
  -h, --help                help for estimate
      --input string        Complete JSON request body or @file.json
      --invoice-id string   Lago ID of the invoice to credit. An invoice that is 'pending' or 'failed', or a 'credit_purchase' invoice, returns 422 'invalid_type_or_status'.
      --items string        Fees of the invoice to credit, with the amount to credit on each.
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
