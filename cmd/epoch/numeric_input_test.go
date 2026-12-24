package main

import "testing"

func TestParseNumberPrecision(t *testing.T) {
	for input, want := range map[string]int64{"1548449513123456789.0": 1548449513123456789, "-123.9": -123, "1.23e3": 1230} {
		got, err := parseNumber(input)
		if err != nil || got != want {
			t.Errorf("%s: got %d, %v", input, got, err)
		}
	}
	for _, input := range []string{"9223372036854775808", "-9223372036854775809", "Inf", "NaN"} {
		if _, err := parseNumber(input); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
}
