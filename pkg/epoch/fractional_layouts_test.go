package epoch

import (
	"testing"
	"time"
)

func TestFractionalLayouts(t *testing.T) {
	for _, want := range []string{time.RFC3339, time.RFC3339Nano, time.Stamp, time.StampMilli, time.StampMicro, time.StampNano} {
		input := time.Unix(0, 123456789).UTC().Format(want)
		parsed, layout, err := ParseFormatted(input, time.UTC)
		if err != nil || layout != want || parsed.Format(layout) != input {
			t.Errorf("%s: got layout %q, %v", input, layout, err)
		}
	}
}
