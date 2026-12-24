package main

import "testing"

func TestParseNumber(t *testing.T) {
	for input, want := range map[string]int64{
		"1548449513123456789.0": 1548449513123456789,
		"9223372036854775807.9": 9223372036854775807,
		"-123.9":                -123,
		"-.5":                   0,
		"1.":                    1,
	} {
		got, err := parseNumber(input)
		if err != nil || got != want {
			t.Errorf("parseNumber(%q) = %d, %v; want %d", input, got, err, want)
		}
	}

	for _, input := range []string{
		"9223372036854775808", "-9223372036854775809.0",
		"1e3", "1.23e3", "1.2.3", "1.foo", ".", "NaN", "Inf",
	} {
		if _, err := parseNumber(input); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
}
