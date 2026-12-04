## lago v2 contract-wallet-transactions list

List all contract wallet transactions

### Synopsis

Returns a cursor-paginated list, newest first. Requires the product catalog to be enabled and wallet_transaction read or write permission on the API key, according to the HTTP method. Catalog wallets must also be enabled for the organization.

```
lago v2 contract-wallet-transactions list <contract_external_id> <wallet_code> [flags]
```

### Examples

```
  lago v2 contract-wallet-transactions list <contract_external_id> <wallet_code>
```

### Options

```
      --after string                    Opaque next_cursor from a previous response. Returns the next page. Cannot be combined with before or include_total_count=true. Keep the same filters when paging.
      --all                             Fetch every page by following next_cursor
      --before string                   Opaque prev_cursor from a previous response. Returns the previous page in the same list order. Cannot be combined with after or include_total_count=true. Keep the same filters when paging.
      --contract-code string            Code of the contract to select. Required when multiple contracts share the external ID, including canceled and terminated contracts. Otherwise, it can be omitted. Omitting it when the external ID is ambiguous returns 422 value_is_mandatory on contract_code; a blank value returns 422 value_is_invalid.
      --created-at-from string          Inclusive lower bound on the creation time, as an ISO 8601 date or timestamp. A date starts at midnight UTC. Invalid values return 422.
      --created-at-to string            Inclusive upper bound on the creation time, as an ISO 8601 date or timestamp. A date includes that whole UTC day. Invalid values return 422.
      --credit-allocation-code string   Filter by credit allocation code, including removed allocations.
      --direction string                Filter by transaction direction.; one of: inbound, outbound
  -h, --help                            help for list
      --include-total-count string      Requests the total number of matching records. Supported only on the first page, without after or before. The count can be estimated; total_count_estimated is then present and true.
      --limit string                    Maximum number of records per page. Values outside the supported range return 400.
      --reason string                   Filter by transaction reason.; one of: top_up, credit_allocation, invoice_void, invoice_application, void
      --status string                   Filter by transaction status.; one of: pending, settled, failed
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
