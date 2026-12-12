## lago v2 catalog-plans update

Update plan

### Synopsis

Updates a catalog plan. Send only the fields to change. Lago sends a `plan.updated` webhook.

The name, description, invoice display name, taxes and metadata can change at any time. The code and currency cannot change while the plan has a contract that is not canceled. The currency also cannot change while the plan has rate cards or wallets attached.

Requires the product catalog to be enabled and `plan` write permission on the API key.

```
lago v2 catalog-plans update <code> [flags]
```

### Examples

```
  lago v2 catalog-plans update <code> --input @payload.json
  lago v2 catalog-plans update <code> --input @payload.json --output json  # full resource
```

### Options

```
      --code string                   Code of the plan, unique among the plans of the organization. It identifies the plan in API paths. Letters, digits, '_', '-' and '.' are allowed, and a code made only of dots is refused. It cannot change while the plan has a contract that is not canceled.
      --currency string               Currency of the plan, as a three-letter ISO 4217 code. The rate cards and wallets attached to the plan must use this currency. It cannot change while the plan has rate cards, wallets or a contract that is not canceled.
      --description string            Free-text description of the plan.
  -h, --help                          help for update
      --input string                  Complete JSON request body or @file.json
      --invoice-display-name string   Name of the plan on invoices of contracts that have no name of their own. When empty, invoices show 'name'.
      --metadata string               Metadata of the plan. An object replaces all current keys, and an empty object keeps an empty set of keys. 'null' removes the metadata. Omit it on update to keep the current keys.
      --name string                   Name of the plan. Invoices show it when neither the contract name nor 'invoice_display_name' is set.
      --tax-codes string              Codes of the taxes that apply to the plan. The list replaces the current taxes, and an empty list removes them all. Omit it to keep the current taxes. An unknown code returns a 404 error.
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

* [lago v2 catalog-plans](lago_v2_catalog-plans)	 - Manage Lago catalog plans
