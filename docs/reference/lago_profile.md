## lago profile

Manage configured Lago profiles

### Options

```
  -h, --help   help for profile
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

* [lago](lago)	 - The official CLI for Lago billing
* [lago profile add](lago_profile_add)	 - Add or update a named profile and validate its credentials
* [lago profile delete](lago_profile_delete)	 - Delete a named profile and its stored API key
* [lago profile list](lago_profile_list)	 - List configured profiles without their API keys
