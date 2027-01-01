## lago v2 contracts update

Update contract

### Synopsis

Updates the supplied contract fields. PUT and PATCH accept the same partial update.

- For a draft or pending contract, you can change the name, plan, `sync_from_plan`, billing dates, taxes, and invoice settings. Changing `plan_code` replaces its rate cards and wallets, including those attached directly, and gives the contract the currency of the new plan. When the contract does not follow its plan, its entitlements and taxes are replaced too. Changing `sync_from_plan` to `false` keeps its rate cards and wallets, and copies the entitlements and taxes of the plan onto the contract. Changing it to `true` overwrites the contract with the current configuration of its plan. Changing the start or billing anchor updates the schedule for rate cards that follow it. A pending contract activates if its new start time has arrived. A draft stays a draft until published.
- For an active contract, you can change `name`, `ended_at`, `purchase_order_number`, `consolidate_invoice`, `invoice_custom_section`, and `tax_codes`. Changing the plan, `sync_from_plan`, start time, or billing anchor returns 422 with `contract_locked`.
- A terminated or canceled contract returns 422 with `contract_locked`.

A contract with neither a plan nor a rate card cannot start. Moving the start of such a pending contract from the future to now or earlier returns 422 `value_is_mandatory` on `applied_rate_cards`, also when the same request removes the plan, which removes its rate cards. If its start has already passed, you can still correct it, and the contract stays `pending`.

The external ID, contract code, and customer are fixed. If you send `status` or `currency`, use the current value. When you change the plan, `currency` must be that of the new plan. When you remove the plan, omit `sync_from_plan` or send `false`. Lago sends the `contract.updated` webhook after a successful update.

Requires the product catalog to be enabled and `contract` write permission on the API key.

```
lago v2 contracts update <external_id> [flags]
```

### Examples

```
  lago v2 contracts update <external_id> --input @payload.json
  lago v2 contracts update <external_id> --input @payload.json --output json  # full resource
```

### Options

```
      --billing-anchor-date string                                   New billing anchor of the contract. 'null' removes it, so the rate cards align to the start date. Rate cards that follow the contract anchor move with it, and those with an anchor of their own keep it. Only for a draft or pending contract.
      --consolidate-invoice string                                   When 'true', the rate cards of the contract billed on the same day can share one invoice with other rate cards of the customer that have the same currency, billing entity, payment method and purchase order number. When 'false', each billing of a rate card of the contract has its own invoice. Can change on an active contract.
      --contract-code string                                         Code of the contract to use when several contracts share the external ID, counting contracts of every status. Required in that case, and optional otherwise. Without it, an ambiguous external ID returns a 422 'value_is_mandatory' error on 'contract_code'. A blank value returns a 422 'value_is_invalid' error.
      --currency string                                              Omit this field or send the current currency, which cannot be edited. Another currency or 'null' returns 422 with 'value_is_invalid' on 'currency'. When 'plan_code' changes the plan, send the currency of the new plan instead: any other one returns 422 with 'currency_does_not_match'.
      --ended-at string                                              New planned end, read like 'started_at', or 'null' to remove it. A new end must be in the future (422 'already_ended') and not before 'started_at'. Sending the current end again is accepted, even once it has passed. Can change on an active contract.
  -h, --help                                                         help for update
      --input string                                                 Complete JSON request body or @file.json
      --invoice-custom-section-invoice-custom-section-codes string   Codes of the invoice custom sections to show on the invoices of the contract. The list replaces the current selection, and unknown codes are ignored. Ignored while 'skip_invoice_custom_sections' is 'true'. Without a selection, the invoices use the sections of the customer.
      --invoice-custom-section-skip-invoice-custom-sections string   When 'true', removes the selected sections, and the contract adds no invoice custom section to its invoices. When 'false', the invoices show the selected sections, or those of the customer when none is selected.
      --name string                                                  Display name of the contract. 'null' removes it. Can change on an active contract.
      --plan-code string                                             Code of the new plan of the contract. A new plan, or 'null' to remove it, replaces all the applied rate cards and wallets of the contract with those of the new plan, if any. The contract takes the currency of the new plan, and keeps its currency when the plan is removed. When the contract does not follow its plan ('sync_from_plan: false'), its entitlements are replaced too, and so are its taxes unless you send 'tax_codes'. A contract without a plan follows the plan it gets, unless you send 'sync_from_plan' as 'false', and keeps its own taxes and entitlements. The entitlements of the plan are added to them. The current code always means the current plan, even once it is deleted: to move to a new plan that reuses the code of a deleted one, remove the plan first. Only for a draft or pending contract.
      --purchase-order-number string                                 Purchase order number of the customer, copied to the invoices of the contract. Up to 255 characters. 'null' removes it. Can change on an active contract.
      --started-at string                                            New start of the contract, as an ISO 8601 date and time. A value without a UTC offset is read in the timezone of the customer. 'null' keeps the current start. A pending contract whose new start is now or earlier becomes active at once, unless it has neither a plan nor a rate card. A draft stays a draft until it is published. Only for a draft or pending contract: an active contract accepts only its current value.
      --status string                                                Omit this field or send the current status. Sending a different status or null returns 422 with 'value_is_invalid' on 'status'. Publish a draft to start billing it. Lago activates a pending contract when its start time arrives. Versions before v1.58.0 ignore this field.; one of: draft, pending, active
      --sync-from-plan string                                        Whether the contract follows its plan. Omit it to keep the current value, except that a contract without a plan follows the one it gets. 'false' stops following the plan: the contract keeps its rate cards, wallets and currency, and gets its own copy of the entitlements and taxes of the plan. The entitlements it overrides or removed stay as they are, and taxes of its own are kept instead of those of the plan. 'true' follows the plan again and overwrites the contract: the current rate cards and wallets of the plan replace all those of the contract, and its own entitlements are dropped, as are its own taxes unless you send 'tax_codes'. Sent with a new 'plan_code', it says whether the contract follows the new plan. 'null', or 'true' when the contract would end up with no plan or with a deleted one, returns 422 with 'value_is_invalid' on 'sync_from_plan'. Only for a draft or pending contract: an active contract accepts only its current value.
      --tax-codes string                                             Complete list of tax codes of the contract. It replaces the current taxes, and an empty list removes them, so fees use the taxes of the plan if the contract follows it, then of the customer, then of the billing entity. When 'null' or omitted, the taxes stay, unless a change of 'plan_code' or 'sync_from_plan' replaces them. Lago refreshes the draft invoices that hold fees of the contract. An unknown code returns a 404 error, and a value that is not a list of strings returns 422 'value_is_invalid'. Can change on an active contract.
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
