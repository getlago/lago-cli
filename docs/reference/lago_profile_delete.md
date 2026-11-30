## lago profile delete

Delete a named profile and its stored API key

### Synopsis

Delete a named profile and its stored API key from the local configuration.

Nothing is changed in Lago: the API key stays valid until it is revoked in the Lago app.
Deleting asks for confirmation; pass --confirm NAME in scripts. When the deleted profile
was the active one, the command names the profile later commands will use, if any;
select another with --profile NAME or LAGO_PROFILE.

```
lago profile delete NAME [flags]
```

### Examples

```
  lago profile delete staging
  lago profile delete staging --confirm staging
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

* [lago profile](lago_profile)	 - Manage configured Lago profiles
