package main

import (
	"strings"
	"testing"
)

func TestReadLine(t *testing.T) {
	for _, input := range []string{"0s", "0s\n1s"} {
		got, err := readLine(strings.NewReader(input))
		if err != nil || got != "0s" {
			t.Errorf("got %q, %v", got, err)
		}
	}
}
