## lago v2 customers list

List customers

### Synopsis

Lists the customers of the organization, newest first by creation time. Deleted customers are left out. Use `after` or `before` to page through results. The endpoint rejects `page` and `per_page`.

Filters combine with AND. Inside one array filter, a customer matches any of the values.

Requires the product catalog to be enabled and `customer` read permission on the API key.

```
lago v2 customers list [flags]
```

### Examples

```
  lago v2 customers list
```

### Options

```
      --account-type string                    Return customers with one of these 'account_type' values: 'customer' or 'partner'. Any other value returns a 422 error.
      --after string                           Cursor from 'meta.next_cursor' of the previous response. Returns the page after it. Send the same filters as the previous request. Cannot be combined with 'before' or with 'include_total_count=true'.
      --all                                    Fetch every page by following next_cursor
      --before string                          Cursor from 'meta.prev_cursor' of the previous response. Returns the page before it, in the same order. Send the same filters as the previous request. Cannot be combined with 'after' or with 'include_total_count=true'.
      --billing-entity-codes string            Return customers billed by one of these billing entities. Archived billing entities are accepted. An unknown code returns a 404 error.
      --countries string                       Return customers whose billing address 'country' is one of these codes. An unknown code returns a 422 error.
      --created-at-from string                 Return records created at or after this ISO 8601 date or timestamp. A date alone means midnight UTC. An invalid value returns 422 with 'invalid_date' in the error detail for this parameter.
      --created-at-to string                   Return records created at or before this ISO 8601 date or timestamp. A date alone includes that whole UTC day. An invalid value returns 422 with 'invalid_date' in the error detail for this parameter.
      --currencies string                      Return customers whose default 'currency' is one of these codes. An unsupported code returns a 422 error.
      --customer-type string                   Return customers of this type only.; one of: company, individual
      --external-id string                     Return the customer with this exact 'external_id', the ID of the customer in your system.
      --has-customer-type string               Use 'true' to return customers with a 'customer_type', or 'false' to return customers without one. Sending 'false' together with 'customer_type' returns a 422 error.
      --has-tax-identification-number string   Use 'true' to return customers with a 'tax_identification_number', or 'false' to return customers without one.
  -h, --help                                   help for list
      --include-total-count string             Set to 'true' on the first page to include 'meta.total_count' for the current filters. Omit both cursors. Above 10,000 matches or if counting times out, Lago sets 'meta.total_count_estimated' to 'true'. For activity logs, API logs, and security logs, Lago stops counting at 10,001 matches. For example, if 15,000 records match, 'meta.total_count' is '10001'.
      --limit string                           Maximum number of records to return on one page. Supply an integer from 1 to 100. If omitted, Lago returns up to 20 records. A value outside this range returns 400 with 'invalid_pagination_limit'.
      --metadata stringArray                   Metadata entries the customer must have, as 'metadata[<key>]=<value>'. Keys and values match exactly, and a customer must match every pair. An empty value, such as 'metadata[reference]=', returns customers without an entry for that key. Pass a JSON object, such as --metadata '{"key":"value"}', or key=value pairs, such as --metadata key=value; repeat the flag for more pairs.
      --search-term string                     Text to find, case insensitive, anywhere in 'name', 'firstname', 'lastname', 'legal_name', 'external_id' or 'email'. Ignored when 'external_id' is also sent.
      --states string                          Return customers whose billing address 'state' is exactly one of these values.
      --watch                                  Poll and re-render when the response changes
      --watch-interval duration                Polling interval used with --watch (default 2s)
      --zipcodes string                        Return customers whose billing address 'zipcode' is exactly one of these values.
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

* [lago v2 customers](lago_v2_customers)	 - Manage Lago customers
