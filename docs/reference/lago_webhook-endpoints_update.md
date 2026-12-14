## lago webhook-endpoints update

Update a webhook endpoint

### Synopsis

This endpoint is used to update an existing webhook endpoint. The response includes the endpoint's `signing_keys` when the API key has write access to webhook endpoints.

```
lago webhook-endpoints update <lago_id> [flags]
```

### Examples

```
  lago webhook-endpoints update <lago_id> --input @payload.json
  lago webhook-endpoints update <lago_id> --input @payload.json --output json  # full resource
```

### Options

```
      --event-types string      The list of event types sent to this webhook endpoint. Pass 'null' or '["*"]' to receive every event type. An empty array stops every delivery. Values are trimmed, lowercased and deduplicated, and an unsupported event type is rejected.
  -h, --help                    help for update
      --input string            Complete JSON request body or @file.json
      --name string             The name of the webhook endpoint.
      --signature-algo string   The algorithm used to sign the webhook payload. When the field is omitted, the current value is kept. 'null' is refused.
                                'standard_webhooks' is available to every organization. An unknown value returns a '422' error with 'value_is_invalid' on 'signature_algo'.
                                Switching to 'standard_webhooks' creates the endpoint's signing key, or reuses the key it kept from an earlier switch.; one of: jwt, hmac, standard_webhooks
      --webhook-url string      The URL of the webhook endpoint. It must be an HTTP or HTTPS URL with a host, and it must be unique within the organization. A URL whose host resolves to a private network address is refused.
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

* [lago webhook-endpoints](lago_webhook-endpoints)	 - Manage Lago webhook endpoints
