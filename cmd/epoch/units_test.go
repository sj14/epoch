package main

import "testing"

func TestGuessedCalculationUnits(t *testing.T) {
	for input, want := range map[string]string{"1595087205123": "1595087206123", "1595087205123456": "1595087206123456", "1595087205123456789": "1595087206123456789"} {
		got, err := run(input, "", "+1s", "guess", "", "UTC", true)
		if err != nil || got != want {
			t.Errorf("%s: got %q, %v", input, got, err)
		}
	}
	for _, input := range []string{"123", "2020-01-01T00:00:00Z"} {
		if _, err := run(input, "", "", "typo", "", "", true); err == nil {
			t.Errorf("accepted invalid unit for %s", input)
		}
	}
}
