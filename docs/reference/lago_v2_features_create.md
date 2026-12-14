## lago v2 features create

Create a feature

### Synopsis

Creates a feature, with up to 50 privileges. A `code` already used by another feature that is not deleted returns a 422 `value_already_exist` error on `code`. A `privileges` value that is not a list returns a 422 `value_is_invalid` error on `privileges`, and an item that is not an object a 422 `value_is_invalid` error on `privileges[n]`. More than 50 privileges return a 422 `too_many_privileges` error on `privileges`, with `max_items` in `meta`. A repeated privilege `code` returns a 422 `value_already_exist` error on `privileges[n].code`. An invalid privilege field returns a 422 error on `privileges[n].<field>`: `value_is_mandatory` for a missing `code`, `value_is_invalid` for an unknown `value_type`, and `invalid_format` on `privileges[n].select_options` for a `select` privilege without options. Request `expands[]=privileges` to include the created privileges in the response. Lago sends the `feature.created` webhook.

Requires the product catalog to be enabled and `feature` write permission on the API key.

```
lago v2 features create [flags]
```

### Examples

```
  lago v2 features create --input @payload.json
  lago v2 features create --input @payload.json --output json  # full resource
```

### Options

```
      --code string          Unique code of the feature among the organization's features that are not deleted. Plans and contracts grant the feature by this code. Surrounding spaces are removed. It cannot change after creation.
      --description string   Free-text description of what the feature gives access to.
      --expands string       Related records to include in the response. 'privileges' adds the privileges of the feature. Any other name returns 400.
  -h, --help                 help for create
      --input string         Complete JSON request body or @file.json
      --name string          Name of the feature, shown in the Lago app.
      --privileges string    Privileges to create with the feature, at most 50. Each 'code' must be unique within the list. Omit it, or send 'null' or an empty array, to create the feature without privileges.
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

* [lago v2 features](lago_v2_features)	 - Manage Lago features
