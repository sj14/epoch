package main

import "testing"

func TestCalculationTokens(t *testing.T) {
	got, err := run("0ns", "", "+1ms +2us +3ns", "guess", "", "UTC", true)
	if err != nil || got != "1002003" {
		t.Fatalf("got %q, %v", got, err)
	}
	for _, token := range []string{"+", "-", "+1d", "--1h", "+1", "+ms"} {
		if _, err := run("0s", "", token, "guess", "", "UTC", true); err == nil {
			t.Errorf("accepted %q", token)
		}
	}
}
