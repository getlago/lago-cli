## lago v2 fees update

Update fee

### Synopsis

Records the payment status of a fee not on an invoice, such as a fee billed in advance that its rate card keeps off invoices. Lago sets `succeeded_at`, `failed_at` or `refunded_at` to match. PUT and PATCH take the same body.

A fee on an invoice follows the payment status of its invoice and returns 422 `invoiced_fee`. An unknown status returns 422 `value_is_invalid`.

Requires the product catalog to be enabled and `fee` write permission on the API key.

```
lago v2 fees update <lago_id> [flags]
```

### Examples

```
  lago v2 fees update <lago_id> --input @payload.json
  lago v2 fees update <lago_id> --input @payload.json --output json  # full resource
```

### Options

```
  -h, --help                    help for update
      --input string            Complete JSON request body or @file.json
      --payment-status string   Payment status to record for a fee not on an invoice, such as a fee billed in advance that its rate card keeps off invoices. Lago sets 'succeeded_at', 'failed_at' or 'refunded_at' to the current time to match, and clears the other two. A fee on an invoice follows its invoice and returns 422 'invoiced_fee'.; one of: pending, succeeded, failed, refunded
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

* [lago v2 fees](lago_v2_fees)	 - Manage Lago fees
