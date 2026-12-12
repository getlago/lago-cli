## lago v2 webhook-endpoints update

Update webhook endpoint

### Synopsis

Updates the webhook endpoint. Send only the fields you want to change. An endpoint that still uses `jwt` or `hmac` keeps it until you switch it to `standard_webhooks`. The switch creates a signing key for the endpoint, or reuses the key kept from an earlier switch. Request `expands[]=signing_keys` to read it.

Requires the product catalog to be enabled and `webhook_endpoint` write permission on the API key.

```
lago v2 webhook-endpoints update <lago_id> [flags]
```

### Examples

```
  lago v2 webhook-endpoints update <lago_id> --input @payload.json
  lago v2 webhook-endpoints update <lago_id> --input @payload.json --output json  # full resource
```

### Options

```
      --event-types string      Event types to deliver to the endpoint. Send 'null' or '["*"]' for every event type, or an empty array for none. Names are trimmed, lowercased and deduplicated. An unknown name returns 422.
      --expands string          Related records to include in the response. 'signing_keys' adds the secrets that verify the endpoint's deliveries.
  -h, --help                    help for update
      --input string            Complete JSON request body or @file.json
      --name string             Name that tells this endpoint apart from the organization's other endpoints. Send 'null' to remove it.
      --signature-algo string   Scheme Lago uses to sign deliveries. Only 'standard_webhooks' is accepted, and it is the default on create. Another value returns 422 'value_is_invalid' on 'signature_algo', with the accepted values in 'allowed_values'. An existing endpoint keeps its scheme when the field is omitted or sent with its current value.; one of: standard_webhooks
      --webhook-url string      URL to which Lago sends a 'POST' request for each subscribed event. It must be a valid URL that is unique in the organization. URLs that point to private or local network addresses are rejected.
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

* [lago v2 webhook-endpoints](lago_v2_webhook-endpoints)	 - Manage Lago webhook endpoints
