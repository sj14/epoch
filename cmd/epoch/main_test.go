package main

import (
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	type args struct {
		input      string
		now        string
		unitFlag   string
		formatFlag string
		tzFlag     string
		calc       string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{name: "invalid date", args: args{input: "invalid", unitFlag: "guess"}, wantErr: true},
		{name: "invalid timezone", args: args{input: "0s", tzFlag: "Invalid/Zone", unitFlag: "guess"}, wantErr: true},
		{name: "timestamp overflow", args: args{input: "9999-12-31T23:59:59Z", unitFlag: "ns"}, wantErr: true},
		{name: "conflicting units", args: args{input: "1ms", unitFlag: "s"}, wantErr: true},

		// Remember that timezone "Local" can't be used as the CI might have a different timezone!
		{name: "simple/timestamp", args: args{input: "1595087205123ms", unitFlag: "guess", tzFlag: "UTC", formatFlag: "{YYYY}-{MM}-{DD} {HH}:{mm}:{ss}{FFF}"}, want: "2020-07-18 15:46:45.123"},
		{name: "simple/formatted", args: args{input: "2020-07-18T15:46:45Z", unitFlag: "guess", tzFlag: "Europe/Berlin", formatFlag: "{HH}:{mm} {ZZZ}"}, want: "17:46 +02:00"},
		{name: "simple/unknown placeholder", args: args{input: "0s", unitFlag: "guess", formatFlag: "{YYYY}-{unknown}"}, wantErr: true},
		{name: "strftime/timestamp", args: args{input: "1595087205", unitFlag: "guess", tzFlag: "UTC", formatFlag: "%Y-%m-%d %H:%M:%S"}, want: "2020-07-18 15:46:45"},
		{name: "strftime/formatted", args: args{input: "2020-07-18T15:46:45Z", unitFlag: "guess", tzFlag: "Europe/Berlin", formatFlag: "%F %T %z %%"}, want: "2020-07-18 17:46:45 +0200 %"},
		{name: "unknown format", args: args{input: "0s", unitFlag: "guess", formatFlag: "unknown"}, wantErr: true},
		{name: "empty input", args: args{now: "2020-07-18 17:46:45.215239 +0200 CEST", unitFlag: "guess"}, want: "1595087205"},
		{name: "empty input/utc", args: args{now: "2020-07-18 17:46:45.215239 +0200 CEST", tzFlag: "UTC", unitFlag: "guess"}, want: "2020-07-18 15:46:45.215239 +0000 UTC"},

		{name: "timedate", args: args{input: "2020-07-18 17:46:45.215239 +0200 CEST", unitFlag: "guess"}, want: "1595087205"},
		{name: "timedate/unit", args: args{input: "2020-07-18 17:46:45.215239 +0200 CEST", unitFlag: "ms"}, want: "1595087205215"},
		{name: "timedate/timezone", args: args{input: "2020-07-18 17:46:45.215239 +0200 CEST", tzFlag: "MST", unitFlag: "guess"}, want: "2020-07-18 08:46:45.215239 -0700 MST"},
		{name: "timedate/timezone/format", args: args{input: "2020-07-18 17:46:45.215239 +0200 CEST", formatFlag: "unix", tzFlag: "UTC", unitFlag: "guess"}, want: "Sat Jul 18 15:46:45 UTC 2020"},
		{name: "timedate/timezone/unit/FAIL", args: args{input: "2020-07-18 17:46:45.215239 +0200 CEST", unitFlag: "ms", formatFlag: "unix", tzFlag: "UTC"}, wantErr: true},

		{name: "timestamp/timezone/unitsuffix", args: args{input: "1595087205us", tzFlag: "Europe/Berlin", unitFlag: "guess"}, want: "1970-01-01 01:26:35.087205 +0100 CET"},
		{name: "timestamp/timezone/unit", args: args{input: "1595087205", tzFlag: "Europe/Berlin", unitFlag: "ms"}, want: "1970-01-19 12:04:47.205 +0100 CET"},
		{name: "timestamp/timezone", args: args{input: "1595087205", tzFlag: "UTC", unitFlag: "guess"}, want: "2020-07-18 15:46:45 +0000 UTC"},
		{name: "timestamp/timezone/milliseconds/year 9999", args: args{input: "253402300799999", tzFlag: "UTC", unitFlag: "guess"}, want: "9999-12-31 23:59:59.999 +0000 UTC"},
		{name: "timestamp/timezone/nanoseconds", args: args{input: "1548449513123456789", tzFlag: "UTC", unitFlag: "guess"}, want: "2019-01-25 20:51:53.123456789 +0000 UTC"},
		{name: "timestamp/timezone/decimal places", args: args{input: "1595087205.9", tzFlag: "UTC", unitFlag: "guess"}, want: "2020-07-18 15:46:45 +0000 UTC"},
		{name: "timestamp/timezone/format", args: args{input: "1595087205", formatFlag: "ruby", tzFlag: "UTC", unitFlag: "guess"}, want: "Sat Jul 18 15:46:45 +0000 2020"},

		// arithmetics
		{name: "arithmetics empty input", args: args{input: "", calc: "+1h", now: "2020-07-18 17:46:45.215239 +0200 CEST", unitFlag: "guess"}, want: "1595090805"},
		{name: "arithmetics empty input/utc", args: args{input: "", calc: "+1h", now: "2020-07-18 17:46:45.215239 +0200 CEST", tzFlag: "UTC", unitFlag: "guess"}, want: "2020-07-18 16:46:45.215239 +0000 UTC"},

		{name: "arithmetics timedate/timezone/add/no_tz", args: args{input: "2020-07-18 17:46:45.215239", calc: "+1h", tzFlag: "MST", unitFlag: "guess"}, want: "2020-07-18 18:46:45.215239 -0700 MST"},
		{name: "arithmetics timedate/timezone/add", args: args{input: "2020-07-18 17:46:45.215239 +0200 CEST", calc: "+1h", tzFlag: "MST", unitFlag: "guess"}, want: "2020-07-18 09:46:45.215239 -0700 MST"},
		{name: "arithmetics timedate/timezone/sub", args: args{input: "2020-07-18 17:46:45.215239 +0200 CEST", calc: "-1h", tzFlag: "MST", unitFlag: "guess"}, want: "2020-07-18 07:46:45.215239 -0700 MST"},
		{name: "arithmetics timedate/timezone/multiple", args: args{input: "2020-07-18 17:46:45.215239 +0200 CEST", calc: "-30m +1h -5D +3W -6M +2Y", tzFlag: "MST", unitFlag: "guess"}, want: "2022-02-03 09:16:45.215239 -0700 MST"},
		{name: "arithmetics timedate/timezone/format", args: args{input: "2020-07-18 17:46:45.215239 +0200 CEST", calc: "+1h", formatFlag: "unix", tzFlag: "UTC", unitFlag: "guess"}, want: "Sat Jul 18 16:46:45 UTC 2020"},
		{name: "arithmetics timedate/timezone/unit/FAIL", args: args{input: "2020-07-18 17:46:45.215239 +0200 CEST", calc: "+1h", unitFlag: "ms", formatFlag: "unix", tzFlag: "UTC"}, wantErr: true},

		{name: "arithmetics timestamp/timezone/unitsuffix", args: args{input: "1595087205us", calc: "+1h", tzFlag: "MST", unitFlag: "guess"}, want: "5195087205"},
		{name: "arithmetics timestamp/timezone/unit", args: args{input: "1595087205", calc: "+1h", tzFlag: "MST", unitFlag: "ms"}, want: "1598687205"},
		{name: "arithmetics timestamp/timezone/multiple", args: args{input: "1595087205", calc: "-30m +1h -5D +3W -6M +2Y", tzFlag: "MST", unitFlag: "guess"}, want: "1643905005"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := run(tt.args.input, tt.args.now, tt.args.calc, tt.args.unitFlag, tt.args.formatFlag, tt.args.tzFlag, true)
			if (err != nil) != tt.wantErr {
				t.Errorf("run() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("run() = %v, want %v", got, tt.want)
			}
		})
	}
}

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

func TestHTTPTime(t *testing.T) {
	for _, input := range []string{"0s", "1970-01-01T01:00:00+01:00"} {
		got, err := run(input, "", "", "guess", "http", "Europe/Berlin", true)
		if err != nil || got != "Thu, 01 Jan 1970 00:00:00 GMT" {
			t.Errorf("%s: got %q, %v", input, got, err)
		}
	}
}

func TestParseNumber(t *testing.T) {
	for input, want := range map[string]int64{
		"1548449513123456789.0": 1548449513123456789,
		"9223372036854775807.9": 9223372036854775807,
		"-123.9":                -123,
		"-.5":                   0,
		"1.":                    1,
	} {
		got, err := parseNumber(input)
		if err != nil || got != want {
			t.Errorf("parseNumber(%q) = %d, %v; want %d", input, got, err, want)
		}
	}

	for _, input := range []string{
		"9223372036854775808", "-9223372036854775809.0",
		"1e3", "1.23e3", "1.2.3", "1.foo", ".", "NaN", "Inf",
	} {
		if _, err := parseNumber(input); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
}

func TestReadLine(t *testing.T) {
	for _, input := range []string{"0s", "0s\n1s"} {
		got, err := readLine(strings.NewReader(input))
		if err != nil || got != "0s" {
			t.Errorf("got %q, %v", got, err)
		}
	}
}

func TestGuessedCalculationUnits(t *testing.T) {
	for input, want := range map[string]string{
		"1595087205123":       "1595087206123",
		"1595087205123456":    "1595087206123456",
		"1595087205123456789": "1595087206123456789",
	} {
		got, err := run(input, "", "+1s", "guess", "", "UTC", true)
		if err != nil || got != want {
			t.Errorf("%s: got %q, %v", input, got, err)
		}
	}
}

func TestInvalidUnit(t *testing.T) {
	for _, input := range []string{"123", "2020-01-01T00:00:00Z"} {
		if _, err := run(input, "", "", "typo", "", "", true); err == nil {
			t.Errorf("accepted invalid unit for %s", input)
		}
	}
}
