## lago v2 rate-cards update

Update rate card

### Synopsis

Updates the fields sent and keeps the others. The product and the product filter cannot change. Once the card has a rate, a new `currency`, `applied_pricing_unit_code`, `billing_timing`, `proration`, `regroup_paid_fees` or `display_on_invoice` returns 422. Once the card is applied to a plan or a contract, a new `code` or `currency` returns 422. `tax_codes` stays editable. Lago sends the `rate_card.updated` webhook.

Requires the product catalog to be enabled and `rate_card` write permission on the API key.

```
lago v2 rate-cards update <code> [flags]
```

### Examples

```
  lago v2 rate-cards update <code> --input @payload.json
  lago v2 rate-cards update <code> --input @payload.json --output json  # full resource
```

### Options

```
      --applied-pricing-unit-code string   Code of the pricing unit that the rates of the card are expressed in. 'null' prices directly in 'currency'. It cannot change once the card has a rate.
      --billing-timing string              When Lago bills the fees of the card. 'arrears' bills at the end of each billing period. 'advance' bills a 'fixed' product at the start of the period, and a 'metered' product as its usage events arrive. It cannot change once the card has a rate.; one of: arrears, advance
      --code string                        New unique code of the rate card among the organization's rate cards that are not deleted. Letters, digits, '_', '-' and '.' are allowed. It cannot change once the card is applied to a plan or a contract.
      --currency string                    Three-letter ISO 4217 code of the currency the card bills in. It cannot change once the card has a rate or is applied to a plan or a contract.
      --description string                 Free-text description of the rate card. Send 'null' to remove it.
      --display-on-invoice string          Whether the fees of the card appear on invoices. 'false' is allowed only for a 'metered' product billed in 'advance'. It cannot change once the card has a rate.
  -h, --help                               help for update
      --input string                       Complete JSON request body or @file.json
      --name string                        Name of the rate card, shown in the Lago app.
      --proration string                   Whether Lago prorates the fees of a partial billing period. For a 'metered' product, the billable metric must be 'recurring' and must not use 'weighted_sum_agg'. It cannot change once the card has a rate.
      --regroup-paid-fees string           What Lago does with the paid fees of a card whose 'display_on_invoice' is 'false'. 'invoice' groups them into an invoice at the end of the billing period, and 'null' leaves them without an invoice. It cannot change once the card has a rate.; one of: invoice,
      --tax-codes string                   Codes of the taxes applied to the fees of the card. The list replaces the current taxes, and an empty array removes them all. An unknown code returns 404. Lago refreshes the draft invoices that hold fees of the card.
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

* [lago v2 rate-cards](lago_v2_rate-cards)	 - Manage Lago rate cards
