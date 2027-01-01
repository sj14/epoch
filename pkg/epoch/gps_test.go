package epoch

import (
	"errors"
	"math"
	"testing"
)

func TestGPSTimestamps(t *testing.T) {
	for _, tc := range []struct{ unix, gps int64 }{
		{315964800, 0},         // GPS epoch
		{362793599, 46828799},  // before the first leap second
		{362793600, 46828801},  // after the first leap second
		{915148800, 599184013}, // 1999-01-01
		{1483228799, 1167264016},
		{1483228800, 1167264018}, // 2017-01-01
		{math.MaxInt64, math.MaxInt64 - 315964800 + 18},
	} {
		got, err := UnixToGPS(tc.unix)
		if err != nil || got != tc.gps {
			t.Errorf("UnixToGPS(%d) = %d, %v; want %d", tc.unix, got, err, tc.gps)
		}
		got, err = GPSToUnix(tc.gps)
		if err != nil || got != tc.unix {
			t.Errorf("GPSToUnix(%d) = %d, %v; want %d", tc.gps, got, err, tc.unix)
		}
	}
}

func TestGPSLeapSeconds(t *testing.T) {
	for _, second := range []int64{46828800, 599184012, 1119744016, 1167264017} {
		if _, err := GPSToUnix(second); !errors.Is(err, ErrGPSLeapSecond) {
			t.Errorf("GPSToUnix(%d) error = %v, want ErrGPSLeapSecond", second, err)
		}
	}
}

func TestGPSOutOfRange(t *testing.T) {
	if _, err := UnixToGPS(315964799); err == nil {
		t.Error("expected an error before the GPS epoch")
	}
	for _, second := range []int64{-1, math.MaxInt64 - 315964800 + 19, math.MaxInt64} {
		if _, err := GPSToUnix(second); err == nil {
			t.Errorf("GPSToUnix(%d) should return a range error", second)
		}
	}
}
