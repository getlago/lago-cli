## lago v2 contracts delete

Delete contract

### Synopsis

Ends the contract and returns it. The contract itself is kept.

An `active` contract is terminated: `status` becomes `terminated`, `terminated_at` is set to now, and Lago schedules the last billing of its rate cards up to that time. A `draft` or `pending` contract is canceled: `status` becomes `canceled`, `canceled_at` is set, and nothing is billed. In both cases, the alerts of the contract wallets are deleted. Lago sends `contract.terminated` or `contract.canceled`.

A contract already terminated or canceled returns 422 `cannot_terminate`.

Requires the product catalog to be enabled and `contract` write permission on the API key.

```
lago v2 contracts delete <external_id> [flags]
```

### Examples

```
  lago v2 contracts delete <external_id>
  lago v2 contracts delete <external_id> --output json  # full resource
```

### Options

```
      --contract-code string   Code of the contract to use when several contracts share the external ID, counting contracts of every status. Required in that case, and optional otherwise. Without it, an ambiguous external ID returns a 422 'value_is_mandatory' error on 'contract_code'. A blank value returns a 422 'value_is_invalid' error.
  -h, --help                   help for delete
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
