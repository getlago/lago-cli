## lago v2 customers update

Update customer

### Synopsis

Updates the customer and sends the `customer.updated` webhook. Send only the fields to change: omitted fields keep their value, and `null` clears a nullable field.

`metadata` and `integration_customers` replace the whole list when sent. Send the `lago_id` of each existing entry as its `id` to keep or change it. Entries sent without `id` are created, and existing entries left out are deleted. An empty array deletes every entry.

`external_id` and `account_type` change only while the customer has no subscription, invoice, add-on, wallet or fixed amount coupon. Otherwise Lago ignores them. Changing the grace period or the issuing date settings also moves the dates of the customer's draft invoices. Expansions are not supported on this operation.

Requires the product catalog to be enabled and `customer` write permission on the API key.

```
lago v2 customers update <external_id> [flags]
```

### Examples

```
  lago v2 customers update <external_id> --input @payload.json
  lago v2 customers update <external_id> --input @payload.json --output json  # full resource
```

### Options

```
      --account-type string                               'customer' for a customer you bill, or 'partner' for a revenue share partner, whose invoices are self-billed. Defaults to 'customer'. Lago ignores it unless revenue share is enabled for the organization. On update, Lago also ignores it once the customer has a subscription, invoice, add-on, wallet or fixed amount coupon.; one of: customer, partner
      --address-line1 string                              First line of the billing address, such as the street and number. At most 500 characters.
      --address-line2 string                              Second line of the billing address, such as a building or a suite. At most 500 characters.
      --billing-entity-code string                        Code of the active billing entity that invoices the customer. On creation, defaults to the organization's default billing entity. An unknown code returns a 404 error.
      --city string                                       City of the billing address. At most 255 characters.
      --country string                                    Country of the billing address, as a two-letter ISO 3166-1 code. Lago stores it in uppercase. An unknown code returns a 422 error.
      --currency string                                   Default currency of the customer, as a three-letter ISO 4217 code. An unsupported code returns a 422 error. When it is 'null', the first subscription, contract, wallet, one-off invoice or fixed amount coupon of the customer sets it. A change does not affect the existing contracts of the customer.
      --customer-type string                              Whether the customer is a 'company' or an 'individual'. 'null' leaves the type unset.; one of: company, individual,
      --document-locale string                            Language of the customer's billing documents and emails: 'en', 'fr', 'de', 'es', 'it', 'nb', 'sv', 'pt-BR' or 'zh-TW'. 'null' uses the language of the billing entity. Another value returns a 422 error.
      --email string                                      Email address Lago sends the customer's billing documents to, also shown on invoices. Separate several addresses with commas. An invalid address returns a 422 error.
      --external-id string                                ID of the customer in your system, unique among the organization's customers that are not deleted. Required on creation. On update, Lago ignores a change once the customer has a subscription, invoice, add-on, wallet or fixed amount coupon.
      --external-salesforce-id string                     ID of the customer in Salesforce. Lago sends it to NetSuite when it syncs the customer there.
      --finalize-zero-amount-invoice string               What Lago does with an invoice whose fees total zero: 'finalize' it, 'skip' it by closing it without finalizing it, or 'inherit' the setting of the billing entity. Defaults to 'inherit', and 'null' resets it to 'inherit'.; one of: inherit, skip, finalize,
      --firstname string                                  First name of the customer, or of the contact person of a company. At most 255 characters.
  -h, --help                                              help for update
      --input string                                      Complete JSON request body or @file.json
      --integration-customers string                      Links between the customer and its records in accounting, tax and CRM integrations, at most one per 'integration_type'. On update, the list replaces the existing mappings: send the 'lago_id' of a mapping as its 'id' to keep or change it, and mappings left out are deleted. Lago creates and syncs mappings in background jobs, except Salesforce ones. Lago ignores this list for partner accounts.
      --invoice-custom-section-codes string               Codes of the invoice custom sections shown on the customer's invoices, which replace the sections already selected. Codes that match no section are ignored. An empty array removes the selection, and the customer then uses the sections of its billing entity.
      --invoice-grace-period string                       Number of days the customer's invoices stay in draft before Lago finalizes them, 0 or more. 'null' uses the grace period of the billing entity. On update, Lago also moves the dates of the customer's draft invoices. Requires a premium license: Lago ignores it without one.
      --lastname string                                   Last name of the customer, or of the contact person of a company. At most 255 characters.
      --legal-name string                                 Registered legal name of the customer's company. At most 255 characters. Invoices show it in place of 'name'.
      --legal-number string                               Company registration number of the customer, such as a SIREN number. Shown on invoices when set.
      --logo-url string                                   URL of the customer's logo, stored as sent for your own use.
      --metadata string                                   Custom key and value pairs of the customer, at most 5. On update, the list replaces the existing entries: send the 'lago_id' of an entry as its 'id' to keep or change it. Entries without 'id' are created, and existing entries left out are deleted. An empty array deletes every entry.
      --name string                                       Name of the customer, such as a company name. At most 255 characters. Invoices show 'legal_name' instead when it is set.
      --payment-provider string                           Payment provider that collects the customer's payments: 'stripe', 'gocardless', 'cashfree', 'adyen', 'flutterwave' or 'moneyhash'. Another value returns a 422 error. On update, 'null' unlinks the provider and deletes the customer's saved payment methods, and switching to another provider or connection also deletes them.
      --payment-provider-code string                      Code of the payment provider connection to use. Needed when the organization has several connections of the same provider, otherwise Lago uses the only one. A missing or unknown code returns a 422 error.
      --periodic-invoice-issuing-date-adjustment string   'keep_anchor' keeps the anchor date as the issue date. 'align_with_finalization_date' moves the issue date to the end of the grace period, when Lago finalizes the invoice. 'null' uses the setting of the billing entity. On update, Lago also moves the dates of the customer's draft invoices.; one of: keep_anchor, align_with_finalization_date,
      --periodic-invoice-issuing-date-anchor string       Date a periodic invoice is issued on, before any adjustment: 'current_period_end' for the last day of the billing period, or 'next_period_start' for the first day of the next one. 'null' uses the setting of the billing entity. On update, Lago also moves the dates of the customer's draft invoices.; one of: current_period_end, next_period_start,
      --phone string                                      Phone number of the customer, with its country calling code.
      --provider-customer-id string                       ID of an existing customer at the payment provider, such as a Stripe customer ID, to link instead of creating a new one.
      --provider-payment-methods string                   Payment method types the customer can use at Stripe. Defaults to 'card' for a new Stripe customer. 'link' requires 'card', and 'customer_balance' cannot be combined with another type. Other payment providers ignore it.
      --shipping-address-address-line1 string             First line of the shipping address, such as the street and number. At most 500 characters.
      --shipping-address-address-line2 string             Second line of the shipping address, such as a building or a suite. At most 500 characters.
      --shipping-address-city string                      City of the shipping address. At most 255 characters.
      --shipping-address-country string                   Country of the shipping address, as a two-letter ISO 3166-1 code. Lago stores it in uppercase. An unknown code returns a 422 error.
      --shipping-address-state string                     State, province or region of the shipping address. At most 255 characters.
      --shipping-address-zipcode string                   Postal or ZIP code of the shipping address. At most 255 characters.
      --skip-invoice-custom-sections string               Set to 'true' so the customer's invoices leave out the invoice custom sections of the customer and of its billing entity. Sending 'true' together with 'invoice_custom_section_codes' returns a 422 error. Defaults to 'false'.
      --state string                                      State, province or region of the billing address. At most 255 characters.
      --sync string                                       Set to 'true' to run the payment provider calls of this request, such as creating the customer at the provider, before responding instead of in a background job. Defaults to 'false'.
      --sync-with-provider string                         Set to 'true' to create the customer at the payment provider when it has no 'provider_customer_id'. Requires 'payment_provider'.
      --tax-codes string                                  Codes of the taxes of the customer, which replace the taxes already assigned. On update, an empty array removes them. Lago applies them to fees that get no taxes from their rate card, contract, plan or wallet, in place of the taxes of the billing entity. An unknown code returns a 404 error. When the billing entity manages EU taxes, Lago can add an EU VAT tax to the list.
      --tax-identification-number string                  Tax identification number of the customer, such as an EU VAT number. At most 255 characters. Shown on invoices when set. When the billing entity manages EU taxes, Lago checks it with VIES to choose the VAT rate.
      --timezone string                                   Timezone of the customer, as an IANA name such as 'Europe/Paris'. Billing periods and invoice dates follow it. 'null' uses the timezone of the billing entity. An unknown timezone returns a 422 error. Requires a premium license: Lago ignores it without one.
      --url string                                        Website address of the customer.
      --zipcode string                                    Postal or ZIP code of the billing address. At most 255 characters.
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

* [lago v2 customers](lago_v2_customers)	 - Manage Lago customers
