## lago v2 plan-wallets delete

Delete a wallet

### Synopsis

Deletes a wallet template of a catalog plan, with its alerts and credit allocations. Wallets already copied to contracts stay. Returns the deleted template with its `deleted_at`. Lago sends the `plan_wallet.deleted` webhook.

Requires the product catalog and catalog wallets to be enabled for the organization, and `plan_wallet` write permission on the API key.

```
lago v2 plan-wallets delete <plan_code> <code> [flags]
```

### Examples

```
  lago v2 plan-wallets delete <plan_code> <code>
  lago v2 plan-wallets delete <plan_code> <code> --output json  # full resource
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

* [lago v2 plan-wallets](lago_v2_plan-wallets)	 - Manage Lago plan wallets
