## lago v2 contracts current-usage

Retrieve contract current usage

### Synopsis

Returns the usage of the contract in the current billing window of each applied rate card, priced as Lago invoices it. Each rate card has its own window, so the windows can end on different dates and bill on different invoices. Rate cards are listed by window start, oldest first. A rate card without a rate is left out.

Draft, pending, and canceled contracts return zero totals and an empty `rate_cards` list. Active and terminated contracts can return usage up to the earlier of `ended_at` and `terminated_at`, when set. After that time, they also return zero totals and an empty list.

When several filters are sent, a rate card must match all of them, and the totals cover only the matching rate cards. Taxes are computed unless `apply_taxes` is `false`. When the customer is linked to a tax provider and the provider fails, the request returns 422 `provider_error`.

Requires the product catalog to be enabled and `customer_usage` read permission on the API key.

```
lago v2 contracts current-usage <external_id> [flags]
```

### Examples

```
  lago v2 contracts current-usage <external_id>
```

### Options

```
      --apply-taxes string           When 'true', computes the taxes of the usage, through the tax provider of the customer when there is one. When 'false', 'taxes_amount_cents' is '0'. Defaults to 'true'.
      --contract-code string         Code of the contract to use when several contracts share the external ID, counting contracts of every status. Required in that case, and optional otherwise. Without it, an ambiguous external ID returns a 422 'value_is_mandatory' error on 'contract_code'. A blank value returns a 422 'value_is_invalid' error.
  -h, --help                         help for current-usage
      --product-code string          Returns only the usage of the rate cards that price the product with this code. Exact match.
      --product-filter-code string   Returns only the usage of the rate cards that price the product filter with this code. Exact match.
      --product-type string          Returns only the usage of 'fixed' or of 'metered' products. Any other value returns 422 'value_is_invalid'.; one of: metered, fixed
      --rate-card-code string        Returns only the usage of the applied rate card with this rate card code. Exact match.
      --watch                        Poll and re-render when the response changes
      --watch-interval duration      Polling interval used with --watch (default 2s)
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

* [lago v2 contracts](lago_v2_contracts)	 - Manage Lago contracts
