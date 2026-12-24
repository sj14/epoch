package epoch

import (
	"math"
	"testing"
	"time"
)

func TestTimestampBounds(t *testing.T) {
	for _, unit := range []TimeUnit{UnitMilliseconds, UnitMicroseconds, UnitNanoseconds} {
		for _, limit := range []int64{math.MinInt64, math.MaxInt64} {
			boundary, err := ParseTimestamp(limit, unit)
			if err != nil {
				t.Fatal(err)
			}
			got, err := ToTimestamp(boundary, unit)
			if got != limit || err != nil {
				t.Fatalf("got %d, %v", got, err)
			}
			outside := boundary.Add(-time.Nanosecond)
			if limit > 0 {
				outside = boundary.Add(time.Millisecond)
			}
			if _, err := ToTimestamp(outside, unit); err == nil {
				t.Errorf("accepted %v for unit %v", outside, unit)
			}
		}
	}
}
