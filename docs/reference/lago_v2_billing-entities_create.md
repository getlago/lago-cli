## lago v2 billing-entities create

Create billing entity

### Synopsis

Creates a billing entity, the company that issues invoices and other billing documents to the customers attached to it. Settings left out take their defaults. Lago generates `document_number_prefix` from the name when it is not sent.

The number of active billing entities depends on the organization's plan. Past that limit, the request returns a 403 error. A `code` already used by another active billing entity returns a 422 `value_already_exist` error. An unknown tax or invoice custom section code returns a 404 error. Without a premium license, Lago ignores `timezone`, `email_settings`, `invoice_grace_period`, `periodic_invoice_issuing_date_anchor` and `periodic_invoice_issuing_date_adjustment`.

Requires the product catalog to be enabled and `billing_entity` write permission on the API key.

```
lago v2 billing-entities create [flags]
```

### Examples

```
  lago v2 billing-entities create --input @payload.json
  lago v2 billing-entities create --input @payload.json --output json  # full resource
```

### Options

```
      --address-line1 string                              First line of the billing entity's address, shown on its invoices.
      --address-line2 string                              Second line of the billing entity's address, shown on its invoices.
      --city string                                       City of the billing entity's address, shown on its invoices.
      --code string                                       Code of the billing entity, unique among active billing entities. Required on creation. Lago ignores it on update, as the code cannot change.
      --country string                                    Country of the billing entity's address, as a two-letter ISO 3166-1 code. Lago stores it in uppercase. An unknown code returns a 422 error.
      --default-currency string                           Default currency of the billing entity, as a three-letter ISO 4217 code. Defaults to 'USD'. An unsupported code returns a 422 error.
      --document-locale string                            Language of the billing documents and emails, for customers without a language of their own: 'en', 'fr', 'de', 'es', 'it', 'nb', 'sv', 'pt-BR' or 'zh-TW'. Defaults to 'en'. Another value returns a 422 error.
      --document-number-prefix string                     Prefix of the document numbers of the billing entity, 1 to 10 characters. Lago stores it in uppercase. When it is not sent on creation, Lago builds it from the first letters of the name and the end of the Lago ID.
      --document-numbering string                         How Lago numbers invoices: 'per_customer' for one sequence per customer, or 'per_billing_entity' for one sequence for the billing entity, with the year and month. Defaults to 'per_customer'.; one of: per_customer, per_billing_entity
      --einvoicing string                                 Set to 'true' to issue electronic invoices in XML along with the PDF. Needs 'country' set to 'FR' or 'DE', and is refused in a sandbox organization, with a 422 error. Defaults to 'false'.
      --email string                                      Email address of the billing entity, shown on its invoices and used as the reply-to address of its billing emails. Lago sends no billing email to customers without it. An invalid address returns a 422 error.
      --email-settings string                             Billing events for which Lago emails the document to the customer. The list replaces the current one. An unsupported value returns a 422 error. Requires a premium license: Lago ignores it without one.
      --eu-tax-management string                          Set to 'true' to let Lago assign EU VAT taxes to the billing entity's customers, based on their country and tax identification number. Enabling it creates the EU VAT taxes in the organization. A billing entity outside the EU returns a 422 'billing_entity_must_be_in_eu' error.
      --finalize-zero-amount-invoice string               Whether Lago finalizes an invoice whose fees total zero, for customers whose own setting is 'inherit'. When 'false', Lago closes the invoice without finalizing it. Defaults to 'true'.
  -h, --help                                              help for create
      --input string                                      Complete JSON request body or @file.json
      --invoice-custom-section-codes string               Codes of the invoice custom sections shown on the invoices of the billing entity's customers that have no selection of their own. The list replaces the current selection, and an empty array removes it. An unknown code returns a 404 error.
      --invoice-footer string                             Text shown at the bottom of the billing entity's invoices. At most 600 characters.
      --invoice-grace-period string                       Number of days invoices stay in draft before Lago finalizes them, 0 or more, for customers without a grace period of their own. Defaults to 0. On update, Lago also moves the dates of the billing entity's draft invoices. Requires a premium license: Lago ignores it without one.
      --legal-name string                                 Registered legal name of the billing entity. Invoices show it in place of 'name'.
      --legal-number string                               Company registration number of the billing entity, shown on its invoices.
      --logo string                                       Logo shown on the billing entity's invoices, as a base64 data URL of a PNG or JPEG image of at most 800 KB. On update, 'null' or an empty string removes the logo.
      --name string                                       Name of the billing entity. Required on creation. Billing emails are sent under this name, and invoices show it when 'legal_name' is not set.
      --periodic-invoice-issuing-date-adjustment string   For customers without a setting of their own. 'keep_anchor' keeps the anchor date as the issue date. 'align_with_finalization_date' moves the issue date to the end of the grace period, when Lago finalizes the invoice. Defaults to 'align_with_finalization_date'. On creation, requires a premium license: Lago ignores it without one.; one of: keep_anchor, align_with_finalization_date
      --periodic-invoice-issuing-date-anchor string       Date a periodic invoice is issued on, before any adjustment, for customers without a setting of their own: 'current_period_end' for the last day of the billing period, or 'next_period_start' for the first day of the next one. Defaults to 'next_period_start'. On creation, requires a premium license: Lago ignores it without one.; one of: current_period_end, next_period_start
      --phone string                                      Phone number of the billing entity, with its country calling code.
      --state string                                      State, province or region of the billing entity's address, shown on its invoices.
      --tax-codes string                                  Codes of the taxes of the billing entity, matched regardless of case. The list replaces the taxes already assigned, and an empty array removes them. Lago applies them to fees of the billing entity's customers that get no taxes from their rate card, contract, plan, wallet or customer. An unknown code returns a 404 error.
      --tax-identification-number string                  Tax identification number of the billing entity, such as its EU VAT number, shown on its invoices.
      --timezone string                                   Timezone of the billing entity, as an IANA name such as 'Europe/Paris'. Customers without a timezone of their own use it for their billing periods and invoice dates. Defaults to 'UTC'. An unknown timezone returns a 422 error. Requires a premium license: Lago ignores it without one.
      --zipcode string                                    Postal or ZIP code of the billing entity's address, shown on its invoices.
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

* [lago v2 billing-entities](lago_v2_billing-entities)	 - Manage Lago billing entities
