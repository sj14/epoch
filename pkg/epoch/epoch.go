package epoch

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// TimeUnit represents a time unit.
type TimeUnit byte

const (
	// UnitSeconds represents seconds.
	UnitSeconds TimeUnit = iota
	// UnitMilliseconds represents milliseconds.
	UnitMilliseconds
	// UnitMicroseconds represents microseconds.
	UnitMicroseconds
	// UnitNanoseconds represents nanoseconds.
	UnitNanoseconds
)

// ParseUnit takes a string and returns the corresponding unit.
func ParseUnit(input string) (TimeUnit, error) {
	switch input {
	case "s", "sec":
		return UnitSeconds, nil
	case "ms", "milli":
		return UnitMilliseconds, nil
	case "us", "micro":
		return UnitMicroseconds, nil
	case "ns", "nano":
		return UnitNanoseconds, nil
	}
	return UnitSeconds, fmt.Errorf("failed to parse input '%v' to unit", input)
}

// ToTimestamp returns the Unix timestamp in the given unit.
func ToTimestamp(t time.Time, unit TimeUnit) (int64, error) {
	var value int64
	var precision time.Duration
	switch unit {
	case UnitSeconds:
		return t.Unix(), nil
	case UnitMilliseconds:
		value, precision = t.UnixMilli(), time.Millisecond
	case UnitMicroseconds:
		value, precision = t.UnixMicro(), time.Microsecond
	case UnitNanoseconds:
		value, precision = t.UnixNano(), time.Nanosecond
	default:
		return 0, fmt.Errorf("unknown unit '%v'", unit)
	}
	decoded, err := ParseTimestamp(value, unit)
	if err != nil {
		return 0, err
	}
	if !decoded.Equal(t.Truncate(precision)) {
		return 0, fmt.Errorf("timestamp out of range at %s precision", precision)
	}
	return value, nil
}

// Use unsigned differences so even opposite int64 extremes fit.
func distance(a, b int64) uint64 {
	if a < b {
		return uint64(b) - uint64(a)
	}
	return uint64(a) - uint64(b)
}

// ParseTimestamp takes a timestamp of the given unit and returns Go's default time type.
func ParseTimestamp(timestamp int64, unit TimeUnit) (time.Time, error) {
	switch unit {
	case UnitSeconds:
		return time.Unix(timestamp, 0), nil
	case UnitMilliseconds:
		return time.UnixMilli(timestamp), nil
	case UnitMicroseconds:
		return time.UnixMicro(timestamp), nil
	case UnitNanoseconds:
		return time.Unix(0, timestamp), nil
	default:
		return time.Time{}, fmt.Errorf("unknown unit '%v'", unit)
	}
}

// GuessUnit guesses if the input is sec, ms, us or ns based on
// the difference to the 'ref' time.
func GuessUnit(timestamp int64, ref time.Time) TimeUnit {
	candidates := []struct {
		unit TimeUnit
		val  int64
	}{
		{UnitSeconds, ref.Unix()},
		{UnitMilliseconds, ref.UnixMilli()},
		{UnitMicroseconds, ref.UnixMicro()},
	}

	var (
		bestUnit = UnitNanoseconds
		bestDiff = distance(ref.UnixNano(), timestamp)
	)

	for _, c := range candidates {
		diff := distance(c.val, timestamp)
		if diff < bestDiff {
			bestDiff = diff
			bestUnit = c.unit
		}
	}

	return bestUnit
}

// ErrParseFormatted is used when parsing the formatted string failed.
var ErrParseFormatted = errors.New("failed to convert string to time")

const (
	// TimeFormatGo handles Go's default time.Now() format (e.g. 2019-01-26 09:43:57.377055 +0100 CET m=+0.644739467)
	TimeFormatGo = "2006-01-02 15:04:05.999999999 -0700 MST"
	// TimeFormatSimple handles "2019-01-25 21:51:38"
	TimeFormatSimple = "2006-01-02 15:04:05.999999999"
	// TimeFormatHTTP instead of importing main with http.TimeFormat which would increase the binary size significantly.
	TimeFormatHTTP = "Mon, 02 Jan 2006 15:04:05 GMT"
)

// ParseFormatted takes a human readable time string and returns Go's default time type and the layout it recognized.
// Example input: "Mon, 02 Jan 2006 15:04:05 MST".
// TZ is only used for inputs without a specific timezone, such as "2019-01-25 21:51:38".
func ParseFormatted(input string, tz *time.Location) (time.Time, string, error) {
	// Try precision-specific stamps first because Stamp also accepts fractions.
	for _, layout := range []string{
		time.RFC1123, time.RFC1123Z, time.RFC3339, time.RFC822, time.RFC822Z,
		time.RFC850, time.ANSIC, time.UnixDate, time.RubyDate, time.Kitchen,
		time.StampNano, time.StampMicro, time.StampMilli, time.Stamp,
		TimeFormatHTTP, TimeFormatGo, TimeFormatSimple,
	} {
		text := input
		if layout == TimeFormatGo {
			// Ignore the monotonic clock reading in time.Time.String().
			text, _, _ = strings.Cut(input, " m=")
		}
		t, err := time.ParseInLocation(layout, text, tz)
		if err != nil {
			continue
		}
		switch layout {
		case time.RFC1123, time.RFC822, time.RFC850, time.UnixDate:
			return parsedZone(t, layout, tz)
		case time.RFC3339:
			if strings.ContainsAny(input, ".,") {
				layout = time.RFC3339Nano
			}
		}
		return t, layout, nil
	}
	return time.Time{}, "", ErrParseFormatted
}

// ParseInLocation creates a fixed zero-offset location for unknown abbreviations.
func parsedZone(t time.Time, layout string, tz *time.Location) (time.Time, string, error) {
	name, offset := t.Zone()
	if t.Location() == tz || t.Location() == time.UTC || offset != 0 {
		return t, layout, nil
	}
	if name != "GMT" && name != "UT" {
		return time.Time{}, "", fmt.Errorf("%w: unknown zone %q in %s; use a numeric offset", ErrParseFormatted, name, tz)
	}
	return t, layout, nil
}

// Operator for arithmetic operations.
type Operator uint

const (
	// Undefined operator.
	Undefined Operator = iota
	// Add operation.
	Add
	// Sub operation.
	Sub
)

// ErrUnkownOperator is returned when no matching operator was found.
var ErrUnkownOperator = errors.New("unkown operator")

// ToOperator returns the matching operator to the given string.
func ToOperator(s string) (Operator, error) {
	switch s {
	case "+":
		return Add, nil
	case "-":
		return Sub, nil
	}
	return Undefined, fmt.Errorf("%w: '%v'", ErrUnkownOperator, s)
}

// Calculate adds or subtracts the given amount of time.
// It returns an error for an unknown operator or unit.
func Calculate(input time.Time, op Operator, amount int, unit string) (time.Time, error) {
	switch op {
	case Add:
	case Sub:
		amount = -amount
	default:
		return time.Time{}, ErrUnkownOperator
	}

	var scale time.Duration

	switch unit {
	case "ns":
		scale = time.Nanosecond
	case "us":
		scale = time.Microsecond
	case "ms":
		scale = time.Millisecond
	case "s":
		scale = time.Second
	case "m":
		scale = time.Minute
	case "h":
		scale = time.Hour
	case "D":
		return input.AddDate(0, 0, amount), nil
	case "W":
		return input.AddDate(0, 0, amount*7), nil
	case "M":
		return input.AddDate(0, amount, 0), nil
	case "Y":
		return input.AddDate(amount, 0, 0), nil
	default:
		return time.Time{}, fmt.Errorf("unknown calculation unit %q", unit)
	}
	return input.Add(time.Duration(amount) * scale), nil
}

// FormatName returns the formatting to the given name (e.g. 'unix' or 'rfc3339').
// When 'format' is not recognized, it will return Go's default format and an error.
func FormatName(format string) (string, error) {
	format = strings.ToLower(format)

	switch format {
	case "":
		return TimeFormatGo, nil
	case "unix":
		return time.UnixDate, nil
	case "ruby":
		return time.RubyDate, nil
	case "ansic":
		return time.ANSIC, nil
	case "rfc822":
		return time.RFC822, nil
	case "rfc822z":
		return time.RFC822Z, nil
	case "rfc850":
		return time.RFC850, nil
	case "rfc1123":
		return time.RFC1123, nil
	case "rfc1123z":
		return time.RFC1123Z, nil
	case "rfc3339":
		return time.RFC3339, nil
	case "rfc3339nano":
		return time.RFC3339Nano, nil
	case "kitchen":
		return time.Kitchen, nil
	case "stamp":
		return time.Stamp, nil
	case "stampmilli":
		return time.StampMilli, nil
	case "stampmicro":
		return time.StampMicro, nil
	case "stampnano":
		return time.StampNano, nil
	case "http":
		return TimeFormatHTTP, nil
	default:
		return TimeFormatGo, fmt.Errorf("failed to parse format %q", format)
	}
}

var simpleLayout = strings.NewReplacer(
	"{YYYY}", "2006",
	"{YY}", "06",
	"{MMMM}", "January",
	"{MMM}", "Jan",
	"{MM}", "01",
	"{M}", "1",
	"{DDDD}", "002",
	"{DD}", "02",
	"{D}", "2",
	"{dddd}", "Monday",
	"{ddd}", "Mon",
	"{HH}", "15",
	"{hh}", "03",
	"{h}", "3",
	"{A}", "PM",
	"{a}", "pm",
	"{mm}", "04",
	"{m}", "4",
	"{ss}", "05",
	"{s}", "5",
	"{F}", ".0",
	"{FF}", ".00",
	"{FFF}", ".000",
	"{FFFF}", ".0000",
	"{FFFFF}", ".00000",
	"{FFFFFF}", ".000000",
	"{FFFFFFF}", ".0000000",
	"{FFFFFFFF}", ".00000000",
	"{FFFFFFFFF}", ".000000000",
	"{f}", ".9",
	"{ff}", ".99",
	"{fff}", ".999",
	"{ffff}", ".9999",
	"{fffff}", ".99999",
	"{ffffff}", ".999999",
	"{fffffff}", ".9999999",
	"{ffffffff}", ".99999999",
	"{fffffffff}", ".999999999",
	"{ZZZ}", "-07:00",
	"{ZZ}", "-0700",
	"{Z}", "-07",
	"{z}", "MST",
)

// FormatSimple converts a simple format to a Go time layout.
func FormatSimple(format string) string {
	return simpleLayout.Replace(format)
}

var strftimeLayouts = map[byte]string{
	'Y': "2006", 'y': "06",
	'm': "01", 'B': "January", 'b': "Jan",
	'd': "02", 'e': "_2", 'j': "002",
	'A': "Monday", 'a': "Mon",
	'H': "15", 'I': "03", 'M': "04", 'S': "05", 'p': "PM",
	'z': "-0700", 'Z': "MST",
	'F': time.DateOnly, 'T': time.TimeOnly, 'R': "15:04",
}

// Strftime formats t using a subset of strftime directives.
// It returns an error for unsupported or incomplete directives.
func Strftime(t time.Time, pattern string) (string, error) {
	var out strings.Builder
	for {
		text, rest, found := strings.Cut(pattern, "%")
		// Only format directives: literal text may itself contain Go layout tokens.
		out.WriteString(text)
		if !found {
			return out.String(), nil
		}
		if rest == "" {
			return "", fmt.Errorf("incomplete strftime directive: trailing %%")
		}

		code := rest[0]
		pattern = rest[1:]
		switch code {
		case '%':
			out.WriteByte('%')
		case 's':
			out.WriteString(strconv.FormatInt(t.Unix(), 10))
		case 'N', '3', '6', '9':
			digits := 9
			if code != 'N' {
				if !strings.HasPrefix(pattern, "N") {
					return "", fmt.Errorf("expected %%%cN in strftime pattern", code)
				}
				pattern = pattern[1:]
				digits = int(code - '0')
			}
			nanos := fmt.Sprintf("%09d", t.Nanosecond())
			out.WriteString(nanos[:digits])
		default:
			layout, ok := strftimeLayouts[code]
			if !ok {
				return "", fmt.Errorf("unsupported strftime directive: %%%c", code)
			}
			out.WriteString(t.Format(layout))
		}
	}
}
