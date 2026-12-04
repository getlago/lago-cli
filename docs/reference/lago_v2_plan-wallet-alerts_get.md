## lago v2 plan-wallet-alerts get

Retrieve a wallet alert

### Synopsis

Returns the alert. Requires the product catalog to be enabled and alert read or write permission on the API key, according to the HTTP method. Catalog wallets must also be enabled for the organization.

```
lago v2 plan-wallet-alerts get <plan_code> <wallet_code> <code> [flags]
```

### Examples

```
  lago v2 plan-wallet-alerts get <plan_code> <wallet_code> <code>
```

### Options

```
  -h, --help                      help for get
      --watch                     Poll and re-render when the response changes
      --watch-interval duration   Polling interval used with --watch (default 2s)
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

* [lago v2 plan-wallet-alerts](lago_v2_plan-wallet-alerts)	 - Manage Lago plan wallet alerts
