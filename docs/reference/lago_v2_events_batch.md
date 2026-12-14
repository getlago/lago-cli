## lago v2 events batch

Ingest a batch of events

### Synopsis

Sends several usage events in one request, 100 at most by default. Lago checks every event first. When one is invalid, the request returns 422, with the errors of each failing event under its position in the list. Give each event a unique `transaction_id` so that Lago can detect duplicates. The `external_subscription_id` field is not supported and returns 422.

Lago processes events asynchronously. A 200 response means Lago accepted the batch. Usage totals can update after the response. A matching billable metric and contract pricing determine whether an event contributes to a charge.

If Lago returns 403 `endpoint_not_available` on a self-hosted instance, check `organization.events_store` in `GET /organizations`. When the value is `clickhouse`, configure Kafka for product events.

Requires the product catalog to be enabled and `event` write permission on the API key.

```
lago v2 events batch [flags]
```

### Examples

```
  lago v2 events batch --input @payload.json
```

### Options

```
      --events string   Events to send, at least one. The maximum is 100 by default. Self-hosted instances can set a different maximum. A longer list returns 422 'too_many_events'.
  -h, --help            help for batch
      --input string    Complete JSON request body or @file.json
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
