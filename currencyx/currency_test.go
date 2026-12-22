package currencyx_test

import (
	"testing"

	. "github.com/msales/gox/currencyx"
)

func TestNumericCode(t *testing.T) {
	tests := []struct {
		name   string
		code   string
		want   int64
		wantOK bool
	}{
		{name: "usd", code: "USD", want: 840, wantOK: true},
		{name: "code with a leading zero", code: "AUD", want: 36, wantOK: true},
		{name: "no longer published", code: "HRK", want: 191, wantOK: true},
		{name: "eur has no rate", code: EUR},
		{name: "lower case", code: "usd"},
		{name: "unknown", code: "XYZ"},
		{name: "empty", code: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := NumericCode(tt.code)

			if ok != tt.wantOK || got != tt.want {
				t.Errorf("NumericCode(%q) = %d, %t, want %d, %t", tt.code, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}
