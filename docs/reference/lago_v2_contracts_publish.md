## lago v2 contracts publish

Publish contract

### Synopsis

Publishes a draft contract so that it can bill. A draft whose start is in the future becomes `pending`, and Lago activates it when the start arrives. A draft whose start has passed becomes `active` at once, and Lago bills the periods elapsed since the start, which can produce several invoices. Rate cards that bill usage in advance do not bill the usage events received while the contract was a draft.

Lago sends `contract.published`, then `contract.started` when the contract becomes active. Publishing a `pending` or `active` contract again changes nothing and sends nothing, except that a pending contract whose start has passed is activated, unless it has neither a plan nor a rate card. A retry is therefore safe.

The request returns 422 when the contract is canceled or terminated (`cannot_publish`), has no `started_at` (`value_is_mandatory`), has an `ended_at` in the past (`already_ended`), is a draft whose start has passed with neither a plan nor a rate card (`value_is_mandatory` on `applied_rate_cards`), belongs to a deleted customer (`customer_deleted`), or shares its `external_id` with a pending or active contract (`active_contract_exists` or `value_already_exists`). A `concurrency_conflict` error means that another operation holds the contract: retry once it ends.

Requires Lago v1.58.0 or later, the product catalog to be enabled and `contract` write permission on the API key.

```
lago v2 contracts publish <external_id> [flags]
```

### Examples

```
  lago v2 contracts publish <external_id>
  lago v2 contracts publish <external_id> --output json  # full resource
```

### Options

```
      --contract-code string   Code of the contract to use when several contracts share the external ID, counting contracts of every status. Required in that case, and optional otherwise. Without it, an ambiguous external ID returns a 422 'value_is_mandatory' error on 'contract_code'. A blank value returns a 422 'value_is_invalid' error.
      --expands string         Related records to include in the response. Repeat 'expands[]' to request several. Only the listed names are supported, one level deep. Any other name returns a 400 error.
  -h, --help                   help for publish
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
