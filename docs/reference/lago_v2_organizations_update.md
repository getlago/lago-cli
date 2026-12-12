## lago v2 organizations update

Update the organization

### Synopsis

Updates the `email` and `slug` of the organization that owns the API key. Omitted fields keep their value. `name` and `events_store` cannot change through the API. Changing `email` also changes the email of the default billing entity.

Requires the product catalog to be enabled and `organization` write permission on the API key.

```
lago v2 organizations update [flags]
```

### Examples

```
  lago v2 organizations update --input @payload.json
  lago v2 organizations update --input @payload.json --output json  # full resource
```

### Options

```
      --email string   Contact email address of the organization. Lago also sets it as the email of the default billing entity. 'null' clears both. An invalid address returns a 422 error.
  -h, --help           help for update
      --input string   Complete JSON request body or @file.json
      --slug string    Identifier of the organization in Lago URLs, such as the dashboard links of its invoices. Lago trims it and stores it in lowercase. It has 3 to 40 lowercase letters, digits and hyphens, starts and ends with a letter or a digit, and is unique across Lago. Some words, such as 'api' or 'settings', are reserved. An invalid, reserved or taken slug returns a 422 error.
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

* [lago v2 organizations](lago_v2_organizations)	 - Manage Lago organizations
