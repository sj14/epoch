package epoch

import (
	"errors"
	"testing"
	"time"
)

func TestNamedZone(t *testing.T) {
	const input = "Sat Jul 18 17:46:45 CEST 2020"
	if _, _, err := ParseFormatted(input, time.UTC); !errors.Is(err, ErrParseFormatted) {
		t.Errorf("unexpected error: %v", err)
	}
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{input, "Sat, 18 Jul 2020 15:46:45 GMT", "Sat, 18 Jul 2020 17:46:45 +0200"} {
		got, _, err := ParseFormatted(s, berlin)
		if err != nil || got.Unix() != 1595087205 {
			t.Errorf("%s: got %v, %v", s, got, err)
		}
	}
}
