## lago coupons apply

Apply a coupon to a customer

### Synopsis

This endpoint is used to apply a specific coupon to a customer, before or during a subscription.

A customer's active coupons cannot mix limitation kinds. Applying a coupon returns a `405` error with the code `plan_overlapping` when:
- it is limited to fee types and the customer has an active coupon limited to plans or billable metrics, or the reverse;
- it shares a fee type with an active coupon of the customer limited to fee types;
- its plans or billable metrics overlap those of an active coupon of the customer.

```
lago coupons apply [flags]
```

### Examples

```
  lago coupons apply --input @payload.json
  lago coupons apply --input @payload.json --output json  # full resource
```

### Options

```
      --amount-cents string           The amount of the coupon in cents. If it is not set, the amount of the coupon is used.
      --amount-currency string        The currency of the coupon amount. If it is not set, the currency of the coupon is used.; one of: , AED, AFN, ALL, AMD, ANG, AOA, ARS, AUD, AWG, AZN, BAM, BBD, BDT, BGN, BHD, BIF, BMD, BND, BOB, BRL, BSD, BWP, BYN, BZD, CAD, CDF, CHF, CLF, CLP, CNY, COP, CRC, CVE, CZK, DJF, DKK, DOP, DZD, EGP, ETB, EUR, FJD, FKP, GBP, GEL, GHS, GIP, GMD, GNF, GTQ, GYD, HKD, HNL, HRK, HTG, HUF, IDR, ILS, INR, IRR, ISK, JMD, JOD, JPY, KES, KGS, KHR, KMF, KRW, KWD, KYD, KZT, LAK, LBP, LKR, LRD, LSL, MAD, MDL, MGA, MKD, MMK, MNT, MOP, MRO, MUR, MVR, MWK, MXN, MYR, MZN, NAD, NGN, NIO, NOK, NPR, NZD, PAB, PEN, PGK, PHP, PKR, PLN, PYG, QAR, RON, RSD, RUB, RWF, SAR, SBD, SCR, SEK, SGD, SHP, SLL, SOS, SRD, STD, SYP, SZL, THB, TJS, TND, TOP, TRY, TTD, TWD, TZS, UAH, UGX, USD, UYU, UZS, VND, VUV, WST, XAF, XCD, XOF, XPF, YER, ZAR, ZMW
      --coupon-code string            Unique code used to identify the coupon.
      --external-customer-id string   The customer external unique identifier (provided by your own application)
      --frequency string              The type of frequency for the coupon. It can have three possible values: 'once', 'recurring' or 'forever'.

                                      - If set to 'once', the coupon is applicable only for a single use.
                                      - If set to 'recurring', the coupon can be used multiple times for recurring billing periods.
                                      - If set to 'forever', the coupon has unlimited usage and can be applied indefinitely.

                                      If it is not set, the frequency of the coupon is used.; one of: once, recurring, forever,
      --frequency-duration string     The number of billing periods to which the coupon applies. If it is not set, the frequency duration of the coupon is used. A 'recurring' applied coupon must end up with a frequency duration greater than 0.
  -h, --help                          help for apply
      --input string                  Complete JSON request body or @file.json
      --percentage-rate string        The percentage rate of the coupon. Accepts a number or a decimal string. If it is not set, the percentage rate of the coupon is used.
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

* [lago coupons](lago_coupons)	 - Manage Lago coupons
