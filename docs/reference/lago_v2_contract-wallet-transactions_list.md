## lago v2 contract-wallet-transactions list

List all contract wallet transactions

### Synopsis

Lists the transactions of a contract wallet, newest first. Pass `after` or `before` to move between pages. Offset parameters `page` and `per_page` are rejected. Filters combine, and an unknown filter value returns a 422 error.

Requires the product catalog and catalog wallets to be enabled for the organization, and `wallet_transaction` read permission on the API key.

```
lago v2 contract-wallet-transactions list <contract_external_id> <wallet_code> [flags]
```

### Examples

```
  lago v2 contract-wallet-transactions list <contract_external_id> <wallet_code>
```

### Options

```
      --after string                    Cursor from 'meta.next_cursor' of the previous response. Returns the page after it. Send the same filters as the previous request. Cannot be combined with 'before' or with 'include_total_count=true'.
      --all                             Fetch every page by following next_cursor
      --before string                   Cursor from 'meta.prev_cursor' of the previous response. Returns the page before it, in the same order. Send the same filters as the previous request. Cannot be combined with 'after' or with 'include_total_count=true'.
      --contract-code string            Code of the contract to use when several contracts share the external ID, counting contracts of every status. Required in that case, and optional otherwise. Without it, an ambiguous external ID returns a 422 'value_is_mandatory' error on 'contract_code'. A blank value returns a 422 'value_is_invalid' error.
      --created-at-from string          Return records created at or after this ISO 8601 date or timestamp. A date alone means midnight UTC. An invalid value returns 422 with 'invalid_date' in the error detail for this parameter.
      --created-at-to string            Return records created at or before this ISO 8601 date or timestamp. A date alone includes that whole UTC day. An invalid value returns 422 with 'invalid_date' in the error detail for this parameter.
      --credit-allocation-code string   Returns only the transactions of the credit allocation with this exact code, including allocations that were removed.
      --direction string                Returns only the transactions that add credit ('inbound') or take credit out ('outbound').; one of: inbound, outbound
  -h, --help                            help for list
      --include-total-count string      Set to 'true' on the first page to include 'meta.total_count' for the current filters. Omit both cursors. Above 10,000 matches or if counting times out, Lago sets 'meta.total_count_estimated' to 'true'. For activity logs, API logs, and security logs, Lago stops counting at 10,001 matches. For example, if 15,000 records match, 'meta.total_count' is '10001'.
      --limit string                    Maximum number of records to return on one page. Supply an integer from 1 to 100. If omitted, Lago returns up to 20 records. A value outside this range returns 400 with 'invalid_pagination_limit'.
      --reason string                   Returns only the transactions with this reason.; one of: top_up, credit_allocation, invoice_void, invoice_application, void
      --status string                   Returns only the transactions in this status.; one of: pending, settled, failed
      --watch                           Poll and re-render when the response changes
      --watch-interval duration         Polling interval used with --watch (default 2s)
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

* [lago v2 contract-wallet-transactions](lago_v2_contract-wallet-transactions)	 - Manage Lago contract wallet transactions
