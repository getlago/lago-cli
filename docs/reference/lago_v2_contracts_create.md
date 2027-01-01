## lago v2 contracts create

Create contract

### Synopsis

Creates a contract for an existing customer. With `plan_code`, Lago copies the rate cards of the plan onto the contract, with their units and rate phases. The contract then follows its plan, unless you send `sync_from_plan` as `false` to only start from it. Without a plan, price the contract by attaching rate cards with `POST /contracts/{contract_external_id}/applied_rate_cards`.

The start date sets the status: `active` when the start has arrived, `pending` when it is in the future. Lago activates a pending contract when its start arrives. A start in the past bills the periods elapsed since then. Send `status` as `draft` to prepare the contract without billing it, whatever its start: a draft keeps its rate cards, phases and settings editable until you publish it with `POST /contracts/{external_id}/publish`.

Only one draft, pending or active contract can use an `external_id` at a time: a second one returns 422 `value_already_exists` on `external_id`. Reuse the `external_id` once its contract is canceled or terminated, with a new `code`. A `code` already used with this `external_id`, even by a canceled or terminated contract, returns 422 `value_already_exist` on `code`.

A contract without a plan waits for its first rate card, so that it bills from its start. It cannot start at creation: send `status` as `draft` or a `started_at` in the future. Otherwise the request returns 422 `value_is_mandatory` on `status`. Once published, it stays `pending` until its start has arrived and it has a rate card. If its `ended_at` passes while it still has none, Lago cancels it and sends `contract.canceled`.

Lago sends `contract.created`, then `contract.started` when the contract starts at creation.

Requires the product catalog to be enabled and `contract` write permission on the API key.

```
lago v2 contracts create [flags]
```

### Examples

```
  lago v2 contracts create --input @payload.json
  lago v2 contracts create --input @payload.json --output json  # full resource
```

### Options

```
      --billing-anchor-date string                                   Date that the billing cycles of the rate cards align to. With a monthly rate and an anchor on the 15th, the cycles start on the 15th of each month, and the first cycle runs from the start to the next 15th. Omitted or 'null', Lago uses the start date in the timezone of the customer.
      --code string                                                  Code of the contract, unique among the contracts that share its 'external_id', including canceled and terminated ones. It cannot change. Send it as 'contract_code' to pick this contract when several contracts share the 'external_id'.
      --consolidate-invoice string                                   When 'true', the rate cards of the contract billed on the same day can share one invoice with other rate cards of the customer that have the same currency, billing entity, payment method and purchase order number. When 'false', each billing of a rate card of the contract has its own invoice. Defaults to 'true'.
      --currency string                                              Currency of the contract, as a three-letter ISO 4217 code. With a plan, the contract uses the currency of the plan, and another one returns 422 'currency_does_not_match'. Without a plan, it defaults to the currency of the customer or, when the customer has none, to the default currency of the billing entity of the contract, and an unsupported code returns 422 'value_is_invalid'. It cannot be edited afterwards.
      --ended-at string                                              Planned end of the contract, read like 'started_at'. It must be in the future (422 'already_ended') and not before 'started_at'. When it passes, Lago terminates the contract, or cancels it when it is still 'pending' because it has neither a plan nor a rate card. Omitted or 'null', the contract has no planned end.
      --external-customer-id string                                  'external_id' of the customer who holds the contract. The customer must exist.
      --external-id string                                           ID of the contract in your system, used to address it in the API. It cannot change. Only one draft, pending or active contract can use it at a time, so it can be reused once its contract is canceled or terminated.
  -h, --help                                                         help for create
      --input string                                                 Complete JSON request body or @file.json
      --invoice-custom-section-invoice-custom-section-codes string   Codes of the invoice custom sections to show on the invoices of the contract. Unknown codes are ignored. Without a selection, the invoices use the sections of the customer.
      --invoice-custom-section-skip-invoice-custom-sections string   When 'true', the contract adds no invoice custom section to its invoices, and 'invoice_custom_section_codes' is ignored. Defaults to 'false'.
      --name string                                                  Display name of the contract. It is matched by the 'search_term' filter of the list.
      --plan-code string                                             Code of the plan to create the contract from. Lago copies the rate cards of the plan onto the contract, with their units and rate phases. Omitted or 'null', the contract has no plan, and you price it by applying rate cards to it: it must then be a draft or start in the future (422 'value_is_mandatory' on 'status').
      --purchase-order-number string                                 Purchase order number of the customer, copied to the invoices of the contract. Up to 255 characters. Spaces around it are removed, and a blank value is stored as 'null'.
      --started-at string                                            Start of the contract, as an ISO 8601 date and time. A value without a UTC offset is read in the timezone of the customer. Omitted or 'null', the contract starts at its creation. A start in the future creates a 'pending' contract, which Lago activates when the start arrives. A start in the past bills the periods elapsed since then. Required for a draft. Without a plan, a contract that is not a draft must start in the future.
      --status string                                                Send 'draft' to create the contract as a draft, which does not bill until you publish it, whatever its start date. A draft requires 'started_at'. Omitted or 'null', the start date decides: 'active' when it has arrived, 'pending' otherwise. Any other value returns 422 'value_is_invalid'. Requires Lago v1.58.0 or later: earlier versions ignore it and create a contract that bills.; one of: draft,
      --sync-from-plan string                                        Whether the contract follows its plan. Omitted or 'null', a contract with a plan follows it. Send 'false' with 'plan_code' to only start from the plan: the contract also gets its own copy of the entitlements and taxes of the plan, and later changes to the plan do not reach it. 'true' without 'plan_code', or a value that is not a boolean, returns 422 'value_is_invalid'. It can change until the contract is active.
      --tax-codes string                                             Codes of the taxes of the contract. Lago applies them to fees that get no taxes from their rate card, and to credit purchases that get none from their wallet, in place of the taxes of the plan, the customer or the billing entity. Omitted, 'null' or empty, the contract has no taxes of its own. With 'sync_from_plan: false', omitted or 'null' copies the taxes of the plan instead, and an empty list gives the contract none. An unknown code returns a 404 error, and a value that is not a list of strings returns 422 'value_is_invalid'.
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
