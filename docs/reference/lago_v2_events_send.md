## lago v2 events send

Ingest an event

### Synopsis

Sends one usage event to Lago. Use `external_contract_id` to identify the contract and `code` to identify the billable metric. Give each event a unique `transaction_id` so that Lago can detect duplicates. The `external_subscription_id` field is not supported and returns 422.

Lago processes events asynchronously. A 200 response means Lago accepted the event. Usage totals can update after the response. A matching billable metric and contract pricing determine whether an event contributes to a charge.

If Lago returns 403 `endpoint_not_available` on a self-hosted instance, check `organization.events_store` in `GET /organizations`. When the value is `clickhouse`, configure Kafka for product events.

Requires the product catalog to be enabled and `event` write permission on the API key.

```
lago v2 events send [flags]
```

### Examples

```
  lago v2 events send --input @payload.json
```

### Options

```
      --code string                         Code of the billable metric that measures the event. An accepted event contributes to billing only if it matches a metric and the contract prices that usage.
      --concurrency int                     Concurrent bulk event requests (1-64) (default 4)
      --external-contract-id string         ID you assigned to the contract whose usage you want to record. Use the same 'external_id' you supplied when creating the contract.
      --file string                         Stream newline-delimited JSON events from a file, or - for stdin
  -h, --help                                help for send
      --input string                        Complete JSON request body or @file.json
      --precise-total-amount-cents string   Price of this event in cents, for metrics billed with dynamic pricing. Send a number or a decimal string. Fractions of a cent are kept.
      --properties string                   Values that describe the usage, such as a quantity or a region. Include the property that the billable metric aggregates ('field_name') and the properties its filters match. Defaults to an empty object.
      --timestamp string                    Time the usage happened, as a Unix timestamp in seconds, with an optional fraction. Defaults to the time Lago receives the request. It must be on or after January 1, 1970 and before January 1, 2300. Self-hosted instances can also refuse events too far in the past or the future. An invalid value returns 422.
      --transaction-id string               ID you assign to this usage event, up to 1,000 characters. Use a distinct ID for each event on a contract. Reuse that ID if you retry the same event.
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

* [lago v2 events](lago_v2_events)	 - Manage Lago events
