## lago v2 contracts publish

Publish contract

### Synopsis

Publishes a draft contract so billing can start; it is the only way out of draft. A draft whose start is ahead becomes pending and starts on its start date. A draft whose start has passed becomes active now: the first period that is due is billed at once, and each further period elapsed since the start is billed on a following hourly run. Usage billed in advance and received while the contract was a draft is not billed.
Publishing a pending or active contract again publishes nothing; a pending contract whose start has passed is activated. Sends the contract.published webhook, then contract.started when the contract becomes active.
Errors (422): cannot_publish on contract for a terminated or canceled contract; already_ended on ended_at; customer_deleted on customer; active_contract_exists or value_already_exists on external_id when another active or pending contract uses the external id; value_is_mandatory on contract_code when several contracts share the external id and none is given, or value_is_invalid when it is blank; concurrency_conflict on base when another operation holds the customer's billing schedule, which a retry resolves.
Requires Lago v1.58.0 or later, the product catalog to be enabled and contract write permission on the API key.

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
      --contract-code string   Code of the contract to select. Required when multiple contracts share the external ID, including canceled and terminated contracts. Otherwise, it can be omitted. Omitting it when the external ID is ambiguous returns 422 value_is_mandatory on contract_code; a blank value returns 422 value_is_invalid.
      --expands string         Relationships to include in this response. Only one expansion level is supported.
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
