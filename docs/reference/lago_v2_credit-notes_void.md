## lago v2 credit-notes void

Void a credit note

### Synopsis

Voids the remaining credit of a credit note: `balance_amount_cents` drops to `0` and `credit_status` becomes `voided`, so the credit no longer reduces invoices. Refunds and offsets already made are not changed.

A credit note without remaining credit, or already voided, returns 422 `no_voidable_amount`. A draft credit note returns 404.

Requires the product catalog to be enabled and `credit_note` write permission on the API key.

```
lago v2 credit-notes void <lago_id> [flags]
```

### Examples

```
  lago v2 credit-notes void <lago_id>
  lago v2 credit-notes void <lago_id> --output json  # full resource
```

### Options

```
  -h, --help   help for void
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
