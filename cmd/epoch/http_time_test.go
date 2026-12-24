package main

import "testing"

func TestHTTPTime(t *testing.T) {
	for _, input := range []string{"0s", "1970-01-01T01:00:00+01:00"} {
		got, err := run(input, "", "", "guess", "http", "Europe/Berlin", true)
		if err != nil || got != "Thu, 01 Jan 1970 00:00:00 GMT" {
			t.Errorf("%s: got %q, %v", input, got, err)
		}
	}
}
