## lago v2 contract-applied-rate-cards create

Create applied rate card

### Synopsis

Applies a rate card to a `draft` or `pending` contract, so that the contract bills the product of the rate card at its rates. Other contracts return 422 `contract_locked`.

The rate card must be in the currency of the contract, the currency of its plan or, without a plan, the currency of its customer. Otherwise the request returns 422 `currency_does_not_match`. A contract prices a product, or a product filter, with one rate card only: a second one returns 422 `product_already_priced` or `product_filter_already_priced`.

The applied rate card starts on the contract start date and aligns its billing cycles to the contract billing anchor unless `billing_anchor_date` is sent. Without `rate_phases`, it gets one indefinite phase with code `default`. Lago sends `contract_rate_card.created`.

Requires the product catalog to be enabled and `contract_rate_card` write permission on the API key.

```
lago v2 contract-applied-rate-cards create <contract_external_id> [flags]
```

### Examples

```
  lago v2 contract-applied-rate-cards create <contract_external_id> --input @payload.json
  lago v2 contract-applied-rate-cards create <contract_external_id> --input @payload.json --output json  # full resource
```

### Options

```
      --billing-anchor-date string   Date that the billing cycles of the rate card align to. Omitted or 'null', the rate card uses the 'effective_billing_anchor_date' of the contract and follows its changes.
      --billing-scope string         How Lago bills a billing cycle during which the rate of the rate card changes: 'cycle' bills the whole cycle at once, 'segment' bills each part between two rate changes on its own date. Each part is priced at its own rate in both cases. Defaults to 'cycle'.; one of: cycle, segment
      --contract-code string         Code of the contract to use when several contracts share the external ID, counting contracts of every status. Required in that case, and optional otherwise. Without it, an ambiguous external ID returns a 422 'value_is_mandatory' error on 'contract_code'. A blank value returns a 422 'value_is_invalid' error.
  -h, --help                         help for create
      --input string                 Complete JSON request body or @file.json
      --rate-card-code string        Code of the rate card to apply. It must be in the currency of the contract, and no other applied rate card can price the same product and product filter.
      --rate-phases string           Rate phases of the applied rate card, all at once, with positions from 1 to the number of phases. Only the last phase is indefinite, without 'billing_interval_cycle_count'. Omitted or 'null', the rate card gets one indefinite phase with code 'default'. An empty list returns 422 'value_is_mandatory'.
      --units string                 Quantity to bill for a fixed product, sent as a decimal string, 0 or more. Omitted or 'null', no quantity is set and the rate card bills 0 units. Metered products bill their usage instead.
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

* [lago v2 contract-applied-rate-cards](lago_v2_contract-applied-rate-cards)	 - Manage Lago contract applied rate cards
