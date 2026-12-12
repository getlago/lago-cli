## lago v2 contract-alerts delete

Delete a contract alert

### Synopsis

Deletes the usage alert. It is no longer evaluated and sends no more webhooks, and its code can be used by a new alert. The response returns the deleted alert, with `deleted_at` set and no thresholds. The status of the contract does not matter.

Requires the product catalog to be enabled and `alert` write permission on the API key.

```
lago v2 contract-alerts delete <contract_external_id> <code> [flags]
```

### Examples

```
  lago v2 contract-alerts delete <contract_external_id> <code>
  lago v2 contract-alerts delete <contract_external_id> <code> --output json  # full resource
```

### Options

```
  -h, --help   help for delete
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

* [lago v2 contract-alerts](lago_v2_contract-alerts)	 - Manage Lago contract alerts
