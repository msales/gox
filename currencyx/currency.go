// Package currencyx holds the ISO 4217 data of the currencies of the ECB euro reference rates.
package currencyx

// EUR is the base currency of the ECB rates: the ECB publishes no rate for it, its rate is always 1.
const EUR = "EUR"

// numericCodes holds the ISO 4217 numeric code of every currency the ECB has published since
// 2022-12-30. The exchange rate writer and its readers build the same snapshot key from it.
var numericCodes = map[string]int64{
	"AUD": 36,
	"BGN": 975,
	"BRL": 986,
	"CAD": 124,
	"CHF": 756,
	"CNY": 156,
	"CZK": 203,
	"DKK": 208,
	"GBP": 826,
	"HKD": 344,
	"HRK": 191,
	"HUF": 348,
	"IDR": 360,
	"ILS": 376,
	"INR": 356,
	"ISK": 352,
	"JPY": 392,
	"KRW": 410,
	"MXN": 484,
	"MYR": 458,
	"NOK": 578,
	"NZD": 554,
	"PHP": 608,
	"PLN": 985,
	"RON": 946,
	"RUB": 643,
	"SEK": 752,
	"SGD": 702,
	"THB": 764,
	"TRY": 949,
	"USD": 840,
	"ZAR": 710,
}

// NumericCode returns the ISO 4217 numeric code of an alphabetic code the ECB publishes.
func NumericCode(code string) (int64, bool) {
	n, ok := numericCodes[code]

	return n, ok
}
