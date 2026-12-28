## lago v2 apply

Reconcile the product catalog with a folder of YAML files

### Synopsis

Read every .yml and .yaml file under DIR and make the organization's product catalog match it: billable metrics, product categories, products, rate cards with their rates, and plans with their applied rate cards and wallets. Objects are matched by code. apply prints the plan first, then creates and updates in dependency order.

Pass --dry-run to print the plan without changing anything.

Nothing is deleted unless you pass --prune. apply records the objects it manages in a state file, DIR/.lago-state/ORG_ID.json by default, where ORG_ID is the organization's lago_id (a single file FILE gets its own, ORG_ID.FILE.json, beside it); commit it with the YAML. A run holds a .lock file next to the state while it writes. --prune deletes the managed objects the files no longer declare, and never touches an object the folder did not create or adopt. When a declared plan lists applied_rate_cards or wallets, a declared wallet lists credit_allocations, or a declared rate card lists rates (even empty), they belong to that object, so --prune also removes the ones the files dropped; without the key, they are left alone. Active and terminated rates are history and are kept. --prune refuses, before any write, a delete that Lago would cascade to objects the run keeps: the products of a category, the rate cards and filters of a product, the v1 charges on a billable metric, or a rate card a plan still applies. Deleting asks for confirmation; pass --confirm prune in scripts.

A change Lago refuses in the object's current state is refused in the plan too: the fields locked on a rate card that has rates, on an active or terminated rate, on the currency of a plan with applied rate cards or wallets, and on a billable metric a v1 plan charges.

```
lago v2 apply DIR [flags]
```

### Examples

```
  lago v2 apply billing/ --dry-run
  lago v2 apply billing/
  lago v2 apply billing/ --prune --confirm prune
```

### Options

```
  -h, --help           help for apply
      --prune          Delete managed objects the files no longer declare
      --state string   State file path (default DIR/.lago-state/ORG_ID.json)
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

* [lago v2](lago_v2)	 - Lago API v2 (beta): product catalog, contracts and v2 resources
