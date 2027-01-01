## lago v2 contract-entitlements list

List all entitlements

### Synopsis

Returns the feature entitlements that apply to the contract: those of its plan if the contract follows it (`sync_from_plan: true`), merged with the overrides and additions of the contract, minus the features and values removed from the contract. The list is paginated: a request without parameters returns the first page of 20 entitlements. Use `after` for the next page or `before` for the previous page. The `page` and `per_page` parameters return a 400 error. A `contract_code` that is not a non-empty string returns a 422 `value_is_invalid` error on `contract_code`. Several contracts that share the `external_id` without `contract_code` return a 422 `value_is_mandatory` error on `contract_code`.

Entitlements are listed newest first, by the creation time of the plan or contract entitlement that grants them. The values of each entitlement are listed newest privilege first. Ties are broken by Lago ID, in descending order.

Requires the product catalog to be enabled and `contract` read permission on the API key.

```
lago v2 contract-entitlements list <contract_external_id> [flags]
```

### Examples

```
  lago v2 contract-entitlements list <contract_external_id>
```

### Options

```
      --after string                 Cursor from 'meta.next_cursor' of the previous response. Returns the page after it. Send the same filters as the previous request. Cannot be combined with 'before' or with 'include_total_count=true'.
      --all                          Fetch every page by following next_cursor
      --before string                Cursor from 'meta.prev_cursor' of the previous response. Returns the page before it, in the same order. Send the same filters as the previous request. Cannot be combined with 'after' or with 'include_total_count=true'.
      --contract-code string         Code of the contract to use when several contracts share the external ID, counting contracts of every status. Required in that case, and optional otherwise. Without it, an ambiguous external ID returns a 422 'value_is_mandatory' error on 'contract_code'. A blank value returns a 422 'value_is_invalid' error.
  -h, --help                         help for list
      --include-total-count string   Set to 'true' on the first page to include 'meta.total_count' for the current filters. Omit both cursors. Above 10,000 matches or if counting times out, Lago sets 'meta.total_count_estimated' to 'true'. For activity logs, API logs, and security logs, Lago stops counting at 10,001 matches. For example, if 15,000 records match, 'meta.total_count' is '10001'.
      --limit string                 Maximum number of records to return on one page. Supply an integer from 1 to 100. If omitted, Lago returns up to 20 records. A value outside this range returns 400 with 'invalid_pagination_limit'.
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

* [lago v2 contract-entitlements](lago_v2_contract-entitlements)	 - Manage Lago contract entitlements
