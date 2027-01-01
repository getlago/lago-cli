## lago v2 contracts list

List contracts

### Synopsis

Returns the contracts of the organization, newest first by creation time. The list uses cursor pagination: send `meta.next_cursor` as `after`, or `meta.prev_cursor` as `before`, to get the next or previous page. The `page` and `per_page` parameters return a 400 error.

Without `status[]`, contracts of every status are returned. When several filters are sent, a contract must match all of them.

Requires the product catalog to be enabled and `contract` read permission on the API key.

```
lago v2 contracts list [flags]
```

### Examples

```
  lago v2 contracts list
```

### Options

```
      --after string                  Cursor from 'meta.next_cursor' of the previous response. Returns the page after it. Send the same filters as the previous request. Cannot be combined with 'before' or with 'include_total_count=true'.
      --all                           Fetch every page by following next_cursor
      --before string                 Cursor from 'meta.prev_cursor' of the previous response. Returns the page before it, in the same order. Send the same filters as the previous request. Cannot be combined with 'after' or with 'include_total_count=true'.
      --billing-entity-ids string     Returns the contracts billed by any of these billing entities, given by Lago ID. A contract without a billing entity of its own is billed by the billing entity of its customer.
      --created-at-from string        Return records created at or after this ISO 8601 date or timestamp. A date alone means midnight UTC. An invalid value returns 422 with 'invalid_date' in the error detail for this parameter.
      --created-at-to string          Return records created at or before this ISO 8601 date or timestamp. A date alone includes that whole UTC day. An invalid value returns 422 with 'invalid_date' in the error detail for this parameter.
      --external-customer-id string   Returns the contracts of the customer with this 'external_id'. Exact match.
      --external-id string            Returns the contracts with this 'external_id', including canceled and terminated ones. Exact match.
      --has-rate-overrides string     When 'true', returns the contracts where a rate phase of an applied rate card has a rate override, including an override copied from the plan. When 'false', returns the other contracts.
  -h, --help                          help for list
      --include-total-count string    Set to 'true' on the first page to include 'meta.total_count' for the current filters. Omit both cursors. Above 10,000 matches or if counting times out, Lago sets 'meta.total_count_estimated' to 'true'. For activity logs, API logs, and security logs, Lago stops counting at 10,001 matches. For example, if 15,000 records match, 'meta.total_count' is '10001'.
      --limit string                  Maximum number of records to return on one page. Supply an integer from 1 to 100. If omitted, Lago returns up to 20 records. A value outside this range returns 400 with 'invalid_pagination_limit'.
      --plan-code string              Returns the contracts created from the plan with this code, even if they do not follow it or the plan was deleted later. Exact match.
      --search-term string            Returns contracts that contain this text, ignoring case, in their name or 'external_id', in the name or code of their plan, or in the name, first name, last name, email or 'external_id' of their customer. A full Lago ID also matches the contract with that ID. Ignored when 'external_id' is sent. Customer fields are not searched when 'external_customer_id' is sent.
      --status string                 Statuses of the contracts to return. Repeat 'status[]' to send several, or send a single 'status'. Unknown values are ignored, and a filter left with no known value returns no contract. Without it, every status is returned since Lago v1.58.0. Earlier versions return only 'active' contracts.
      --sync-from-plan string         When 'true', returns the contracts that follow their plan ('sync_from_plan: true'). When 'false', returns the others: the contracts without a plan, and those created from a plan without following it. A value that is not a boolean returns 422 'value_is_invalid' on 'sync_from_plan'.
      --watch                         Poll and re-render when the response changes
      --watch-interval duration       Polling interval used with --watch (default 2s)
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
