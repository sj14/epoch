package epoch

import (
	"errors"
	"math"
)

const gpsEpochUnix int64 = 315964800 // 1980-01-06 00:00:00 UTC

// ErrGPSLeapSecond indicates a GPS second with no distinct Unix timestamp.
var ErrGPSLeapSecond = errors.New("GPS leap second has no Unix timestamp")

// Unix timestamps at midnight immediately after each leap second since
// the GPS epoch. Append new transitions when announced by IERS.
// https://www.nist.gov/pml/time-and-frequency-division/time-realization/leap-seconds
var gpsLeapTransitions = [...]int64{
	362793600, 394329600, 425865600, 489024000, 567993600, // 1981-1987
	631152000, 662688000, 709948800, 741484800, 773020800, // 1989-1994
	820454400, 867715200, 915148800, 1136073600, 1230768000, // 1995-2008
	1341100800, 1435708800, 1483228800, // 2012-2016
}

// UnixToGPS converts whole Unix seconds to seconds since the GPS epoch.
// Times before 1980-01-06 UTC are unsupported. After the last known leap
// second, the offset is assumed to remain constant.
func UnixToGPS(unix int64) (int64, error) {
	if unix < gpsEpochUnix {
		return 0, errors.New("cannot convert a Unix timestamp before the GPS epoch")
	}
	gps := unix - gpsEpochUnix
	for _, transition := range gpsLeapTransitions {
		if unix < transition {
			break
		}
		gps++
	}
	return gps, nil
}

// GPSToUnix converts non-negative whole GPS seconds to Unix seconds.
// It returns ErrGPSLeapSecond for inserted leap seconds and assumes no
// further leap seconds beyond the last known transition.
func GPSToUnix(gps int64) (int64, error) {
	if gps < 0 {
		return 0, errors.New("negative GPS timestamp")
	}
	offset := gpsEpochUnix
	for _, transition := range gpsLeapTransitions {
		leap := transition - offset
		if gps == leap {
			return 0, ErrGPSLeapSecond
		}
		if gps < leap {
			break
		}
		offset--
	}
	if gps > math.MaxInt64-offset {
		return 0, errors.New("GPS timestamp overflows Unix seconds")
	}
	return gps + offset, nil
}
