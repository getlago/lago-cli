## lago v2 credit-notes create

Create credit note

### Synopsis

Creates a credit note that credits fees of an invoice, of the product catalog or of subscription billing. Lago computes the taxes of the credited items. Split the total into `credit_amount_cents`, `refund_amount_cents` and `offset_amount_cents`: their sum must match the credited items plus taxes, within 1 cent. Use the estimate endpoint first to get the amounts.

Once the credit note is finalized, Lago sends the `credit_note.created` webhook, generates the PDF and emails it when the email settings of the billing entity include it. The refund starts with the payment provider when the invoice was paid through Stripe, GoCardless or Adyen. The offset reduces the amount due on the invoice. A credit note on a draft invoice stays a draft until the invoice is finalized, and cannot be retrieved until then.

Requires a premium license, otherwise Lago returns 403. An unknown invoice or fee returns 404. An invoice that cannot be credited returns 422 `invalid_type_or_status`, and amounts above what the invoice or a fee allows return 422.

Requires the product catalog to be enabled and `credit_note` write permission on the API key.

```
lago v2 credit-notes create [flags]
```

### Examples

```
  lago v2 credit-notes create --input @payload.json
  lago v2 credit-notes create --input @payload.json --output json  # full resource
```

### Options

```
      --credit-amount-cents string   Part of the total to issue as credit for the customer's next invoices, in cents. Lago deducts it from those invoices when they are finalized. It cannot exceed what remains creditable on the invoice. Defaults to '0'.
      --description string           Free-text explanation of the credit note, stored with it.
  -h, --help                         help for create
      --input string                 Complete JSON request body or @file.json
      --invoice-id string            Lago ID of the invoice to credit. An invoice that is 'pending' or 'failed', or a 'credit_purchase' invoice, returns 422 'invalid_type_or_status'. A draft invoice gets a draft credit note, finalized with the invoice.
      --items string                 Fees of the invoice to credit, with the amount to credit on each. The credited amounts plus their taxes must equal 'credit_amount_cents' plus 'refund_amount_cents' plus 'offset_amount_cents', within 1 cent. Otherwise Lago returns 422 'does_not_match_item_amounts'.
      --metadata string              Custom key-value pairs to attach to the credit note. At most 50 keys. Keys are strings of up to 100 characters. Values are strings of up to 255 characters, or 'null'.
      --offset-amount-cents string   Part of the total to deduct from the amount still due on the invoice, in cents. It cannot exceed that amount. Defaults to '0'.
      --reason string                Reason for issuing the credit note. Defaults to 'other'.; one of: duplicated_charge, product_unsatisfactory, order_change, order_cancellation, fraudulent_charge, other
      --refund-amount-cents string   Part of the total to refund to the customer, in cents. It cannot exceed what was paid on the invoice minus earlier refunds. When the invoice was paid through Stripe, GoCardless or Adyen, Lago starts the refund with that provider. Defaults to '0'.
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
