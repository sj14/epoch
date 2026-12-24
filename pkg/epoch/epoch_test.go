package epoch

import (
	"errors"
	"math"
	"testing"
	"time"
)

func equalError(t *testing.T, got, want error) {
	t.Helper()

	if got == nil && want == nil {
		return
	}
	if (got == nil && want != nil) ||
		(got != nil && want == nil) ||
		(got.Error() != want.Error()) {
		t.Fatalf("got %q, want %q\n", got, want)
	}
}

func equal[T comparable](t *testing.T, got, want T) {
	t.Helper()

	if got != want {
		t.Fatalf("got '%#v', want '%#v\n", got, want)
	}
}

func TestParseUnit(t *testing.T) {
	testCases := []struct {
		description string
		given       string
		expected    TimeUnit
		expectedErr error
	}{
		{
			description: "empty",
			given:       "",
			expectedErr: errors.New("failed to parse input '' to unit"),
		},
		{
			description: "seconds",
			given:       "s",
			expected:    UnitSeconds,
		},
		{
			description: "milliseconds",
			given:       "ms",
			expected:    UnitMilliseconds,
		},
		{
			description: "microseconds",
			given:       "us",
			expected:    UnitMicroseconds,
		},
		{
			description: "nanoseconds",
			given:       "ns",
			expected:    UnitNanoseconds,
		},
	}

	for _, tt := range testCases {
		t.Run(tt.description, func(t *testing.T) {
			unit, err := ParseUnit(tt.given)
			equalError(t, err, tt.expectedErr)
			if err != nil {
				return
			}
			equal(t, unit, tt.expected)
		})
	}
}

func TestToTimestamp(t *testing.T) {
	type givenType struct {
		time time.Time
		unit TimeUnit
	}

	type expectedType struct {
		timestamp int64
		err       error
	}

	testCases := []struct {
		description string
		given       givenType
		expected    expectedType
	}{
		{
			description: "empty",
			expected:    expectedType{timestamp: -62135596800},
		},
		{
			description: "wrong unit",
			given:       givenType{time: time.Unix(0, 1549727875568573000), unit: 42},
			expected:    expectedType{err: errors.New("unknown unit '42'")},
		},
		{
			description: "seconds",
			given:       givenType{time: time.Unix(0, 1549727875568573000), unit: UnitSeconds},
			expected:    expectedType{timestamp: 1549727875},
		},
		{
			description: "milliseconds",
			given:       givenType{time: time.Unix(0, 1549727875568573000), unit: UnitMilliseconds},
			expected:    expectedType{timestamp: 1549727875568},
		},
		{
			description: "microseconds",
			given:       givenType{time: time.Unix(0, 1549727875568573000), unit: UnitMicroseconds},
			expected:    expectedType{timestamp: 1549727875568573},
		},
		{
			description: "nanoseconds",
			given:       givenType{time: time.Unix(0, 1549727875568573000), unit: UnitNanoseconds},
			expected:    expectedType{timestamp: 1549727875568573000},
		},
	}

	for _, tt := range testCases {
		t.Run(tt.description, func(t *testing.T) {
			timestamp, err := ToTimestamp(tt.given.time, tt.given.unit)
			equalError(t, err, tt.expected.err)
			if err != nil {
				return
			}

			equal(t, timestamp, tt.expected.timestamp)
		})
	}
}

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

func TestParseTimestamp(t *testing.T) {
	type givenType struct {
		timestamp int64
		unit      TimeUnit
	}

	type expectedType struct {
		time time.Time
		err  error
	}

	testCases := []struct {
		description string
		given       givenType
		expected    expectedType
	}{
		{
			description: "empty",
			expected:    expectedType{time: time.Date(1970, 1, 1, 0, 0, 0, 00000000, time.UTC)},
		},
		{
			description: "wrong unit",
			given:       givenType{timestamp: 1549741094, unit: 42},
			expected:    expectedType{err: errors.New("unknown unit '42'")},
		},
		{
			description: "seconds",
			given:       givenType{timestamp: 1549741094, unit: UnitSeconds},
			expected:    expectedType{time: time.Date(2019, 2, 9, 19, 38, 14, 00000000, time.UTC)},
		},
		{
			description: "milliseconds",
			given:       givenType{timestamp: 1549741094065, unit: UnitMilliseconds},
			expected:    expectedType{time: time.Date(2019, 2, 9, 19, 38, 14, 65000000, time.UTC)},
		},
		{
			description: "microseconds",
			given:       givenType{timestamp: 1549741094065178, unit: UnitMicroseconds},
			expected:    expectedType{time: time.Date(2019, 2, 9, 19, 38, 14, 65178000, time.UTC)},
		},
		{
			description: "nanoseconds",
			given:       givenType{timestamp: 1549741094065178000, unit: UnitNanoseconds},
			expected:    expectedType{time: time.Date(2019, 2, 9, 19, 38, 14, 65178000, time.UTC)},
		},
		{
			description: "milliseconds/beyond nanosecond range",
			given:       givenType{timestamp: 253402300799999, unit: UnitMilliseconds},
			expected:    expectedType{time: time.Date(9999, 12, 31, 23, 59, 59, 999000000, time.UTC)},
		},
		{
			description: "milliseconds/before nanosecond range",
			given:       givenType{timestamp: -62135596800000, unit: UnitMilliseconds},
			expected:    expectedType{time: time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)},
		},
		{
			description: "microseconds/beyond nanosecond range",
			given:       givenType{timestamp: 253402300799999999, unit: UnitMicroseconds},
			expected:    expectedType{time: time.Date(9999, 12, 31, 23, 59, 59, 999999000, time.UTC)},
		},
	}

	for _, tt := range testCases {
		t.Run(tt.description, func(t *testing.T) {
			timestamp, err := ParseTimestamp(tt.given.timestamp, tt.given.unit)
			equalError(t, err, tt.expected.err)
			if err != nil {
				return
			}

			equal(t, timestamp.UTC(), tt.expected.time.UTC())
		})
	}
}

func TestGuessUnit(t *testing.T) {
	type givenType struct {
		timestamp int64
		ref       time.Time
	}

	ref := time.Unix(0, 1549777538844829000)

	type expectedType struct {
		unit TimeUnit
	}

	testCases := []struct {
		description string
		given       givenType
		expected    expectedType
	}{
		{
			description: "empty",
			expected:    expectedType{unit: UnitSeconds},
		},
		{
			description: "minimum timestamp",
			given:       givenType{timestamp: math.MinInt64, ref: ref},
			expected:    expectedType{unit: UnitSeconds},
		},
		{
			description: "seconds/exactly",
			given:       givenType{timestamp: 1549777538, ref: ref},
			expected:    expectedType{unit: UnitSeconds},
		},
		{
			description: "milliseconds/exactly",
			given:       givenType{timestamp: 1549777538844, ref: ref},
			expected:    expectedType{unit: UnitMilliseconds},
		},
		{
			description: "microseconds/exactly",
			given:       givenType{timestamp: 1549777538844829, ref: ref},
			expected:    expectedType{unit: UnitMicroseconds},
		},
		{
			description: "nanoseconds/exactly",
			given:       givenType{timestamp: 1549777538844829000, ref: ref},
			expected:    expectedType{unit: UnitNanoseconds},
		},
	}

	for _, tt := range testCases {
		t.Run(tt.description, func(t *testing.T) {
			unit := GuessUnit(tt.given.timestamp, tt.given.ref)
			equal(t, unit, tt.expected.unit)
		})
	}
}

func TestParseFormatted(t *testing.T) {
	type givenType struct {
		formatted string
	}

	type expectedType struct {
		time   time.Time
		layout string
		err    error
	}

	testCases := []struct {
		description string
		given       givenType
		expected    expectedType
	}{
		{
			description: "empty",
			given:       givenType{formatted: ""},
			expected:    expectedType{err: ErrParseFormatted, layout: ""},
		},
		{
			description: "rfc1123",
			given:       givenType{formatted: "Mon, 02 Jan 2006 15:04:05 UTC"},
			expected:    expectedType{time: time.Date(2006, 1, 2, 15, 4, 5, 0, time.UTC), layout: time.RFC1123},
		},
	}

	for _, tt := range testCases {
		t.Run(tt.description, func(t *testing.T) {
			parsed, layout, err := ParseFormatted(tt.given.formatted, time.Local)
			equal(t, layout, tt.expected.layout)
			equalError(t, err, tt.expected.err)
			if err != nil {
				return
			}

			equal(t, parsed, tt.expected.time)
		})
	}
}

func TestFractionalLayouts(t *testing.T) {
	for _, want := range []string{time.RFC3339, time.RFC3339Nano, time.Stamp, time.StampMilli, time.StampMicro, time.StampNano} {
		input := time.Unix(0, 123456789).UTC().Format(want)
		parsed, layout, err := ParseFormatted(input, time.UTC)
		if err != nil || layout != want || parsed.Format(layout) != input {
			t.Errorf("%s: got layout %q, %v", input, layout, err)
		}
	}
}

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

func TestFormatSimple(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		format string
		want   string
	}{
		{
			name:   "year-month-day long",
			format: "{YYYY}-{MM}-{DD}",
			want:   "2022-09-08",
		},
		{
			name:   "month/day/year short",
			format: "{M}/{D}/{YY}",
			want:   "9/8/22",
		},
		{
			name:   "hour:minute:second long",
			format: "{hh}:{mm}:{ss}",
			want:   "07:06:05",
		},
		{
			name:   "second-minute short",
			format: "{s}-{m}",
			want:   "5-6",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			goFormat := FormatSimple(tt.format)
			fixedDate := time.Date(
				2022, // year
				9,    // month
				8,    // day
				7,    // hour
				6,    // minute
				5,    // second
				4,    // nanosecond
				time.UTC,
			)

			if got := fixedDate.Format(goFormat); got != tt.want {
				t.Errorf("FormatSimple() got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStrftime(t *testing.T) {
	date := time.Unix(-1, 12345678).UTC()
	for pattern, want := range map[string]string{
		"%s.%N":                   "-1.012345678",
		"%3N %6N %9N":             "012 012345 012345678",
		"2006 Jan 02 %%Y %Y":      "2006 Jan 02 %Y 1969",
		"%a %b %d %I:%M:%S %p %Z": "Wed Dec 31 11:59:59 PM UTC",
	} {
		got, err := Strftime(date, pattern)
		if err != nil || got != want {
			t.Errorf("Strftime(%q) = %q, %v; want %q", pattern, got, err, want)
		}
	}
	for _, pattern := range []string{"%", "%q", "%3", "%6Y", "%2N"} {
		if _, err := Strftime(date, pattern); err == nil {
			t.Errorf("accepted invalid pattern %q", pattern)
		}
	}
}
