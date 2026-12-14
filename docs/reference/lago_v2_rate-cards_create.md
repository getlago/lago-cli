## lago v2 rate-cards create

Create rate card

### Synopsis

Creates a rate card that prices a product, or the usage that one of its filters selects. Send `rates` to set its prices in the same request, or add them later with the rate endpoints. An unknown `product_code`, `product_filter_code` or tax code returns 404. Lago sends the `rate_card.created` webhook, without `rate_card_rate.created` webhooks for the rates sent here.

Requires the product catalog to be enabled and `rate_card` write permission on the API key.

```
lago v2 rate-cards create [flags]
```

### Examples

```
  lago v2 rate-cards create --input @payload.json
  lago v2 rate-cards create --input @payload.json --output json  # full resource
```

### Options

```
      --applied-pricing-unit-code string   Code of the pricing unit that the rates of the card are expressed in. Each rate then needs 'applied_pricing_unit_conversion_rate'. 'null' prices directly in 'currency'. A code that is not a pricing unit of the organization returns 422.
      --billing-timing string              When Lago bills the fees of the card. 'arrears' bills at the end of each billing period. 'advance' bills a 'fixed' product at the start of the period, and a 'metered' product as its usage events arrive. Defaults to 'arrears'.; one of: arrears, advance
      --code string                        Unique code of the rate card among the organization's rate cards that are not deleted. Plans, contracts and the rate card endpoints refer to the card by this code. Letters, digits, '_', '-' and '.' are allowed.
      --currency string                    Three-letter ISO 4217 code of the currency the card bills in. Plans and contracts can apply the card only in their own currency.
      --description string                 Free-text description of the rate card.
      --display-on-invoice string          Whether the fees of the card appear on invoices. Defaults to 'true'. 'false' is allowed only for a 'metered' product billed in 'advance': Lago then creates each fee without an invoice.
  -h, --help                               help for create
      --input string                       Complete JSON request body or @file.json
      --name string                        Name of the rate card, shown in the Lago app.
      --product-code string                Code of the product the card prices. An unknown code returns 404. It cannot change after creation.
      --product-filter-code string         Code of a filter of the product, to price only the usage that the filter selects. Omit it or send 'null' to price the product without a filter. An unknown code returns 404. It cannot change after creation.
      --proration string                   Whether Lago prorates the fees of a partial billing period. For a 'metered' product, the billable metric must be 'recurring' and must not use 'weighted_sum_agg'. Defaults to 'false'.
      --rates string                       Rates to create with the card, in array order. The first can start as early as January 1, 1970 UTC. Omitting its start date uses that date. Each additional rate needs a unique start of today or later, after any rate already in effect. Future rates can be supplied out of date order. If any rate fails, Lago rolls back the card and all its rates.
      --regroup-paid-fees string           What Lago does with the paid fees of a card whose 'display_on_invoice' is 'false'. 'invoice' groups them into an invoice at the end of the billing period. 'null' leaves them without an invoice. 'invoice' is allowed only with 'billing_timing' 'advance' and 'display_on_invoice' 'false'.; one of: invoice,
      --tax-codes string                   Codes of the taxes applied to the fees of the card. An unknown code returns 404.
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
