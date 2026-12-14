## lago v2 feature-privileges create

Create a privilege

### Synopsis

Adds a privilege to the feature. A feature has at most 50 privileges, and a 51st returns a 422 `too_many_privileges` error on `base`, with `max_items` in `meta`. A `code` already used by another privilege of the feature returns a 422 `value_already_exist` error on `code`. A missing `code` returns a 422 `value_is_mandatory` error on `code`, an unknown `value_type` a 422 `value_is_invalid` error on `value_type`, and a `select` privilege without options a 422 `invalid_format` error on `select_options`. Lago sends the `feature.updated` webhook.

Requires the product catalog to be enabled and `feature` write permission on the API key.

```
lago v2 feature-privileges create <feature_code> [flags]
```

### Examples

```
  lago v2 feature-privileges create <feature_code> --input @payload.json
  lago v2 feature-privileges create <feature_code> --input @payload.json --output json  # full resource
```

### Options

```
      --code string             Unique code of the privilege within the feature. Plan and contract entitlements set a value for the privilege by this code. Surrounding spaces are removed. It cannot change after creation.
  -h, --help                    help for create
      --input string            Complete JSON request body or @file.json
      --name string             Name of the privilege, shown in the Lago app.
      --select-options string   Values that entitlements can choose from. Required and nonempty when 'value_type' is 'select', and ignored for the other types.
      --value-type string       Type of the value that entitlements give the privilege: 'integer', 'string', 'boolean', or 'select' for one of 'select_options'. Defaults to 'string' when omitted or 'null'. It cannot change after creation.; one of: integer, string, boolean, select,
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

* [lago v2 feature-privileges](lago_v2_feature-privileges)	 - Manage Lago feature privileges
