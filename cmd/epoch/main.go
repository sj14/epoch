package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/sj14/epoch/pkg/epoch"
)

var (
	// will be replaced during the build process
	version = "undefined"
	commit  = "undefined"
	date    = "undefined"
)

func main() {
	var (
		unit        = flag.String("unit", "guess", "unit for timestamps: s, ms, us, ns")
		format      = flag.String("format", "", "human readable output format, such as 'rfc3339' (see readme for details)")
		tz          = flag.String("tz", "", `the timezone to use, e.g. 'Local' (default), 'UTC', or a name corresponding to the IANA Time Zone database, such as 'America/New_York'`)
		quiet       = flag.Bool("quiet", false, "don't output guessed units")
		versionFlag = flag.Bool("version", false, fmt.Sprintf("print version information of this release (%v)", version))
		calc        = flag.String("calc", "", "apply basic time calculations, e.g. '+30m -5h +3M -10Y'")
	)
	flag.Parse()

	if *versionFlag {
		fmt.Printf("version: %v\n", version)
		fmt.Printf("commit: %v\n", commit)
		fmt.Printf("date: %v\n", date)
		os.Exit(0)
	}

	input, err := readInput()
	if err != nil {
		log.Fatalln(err)
	}

	result, err := run(input, time.Now().String(), *calc, *unit, *format, *tz, *quiet)
	if err != nil {
		log.Fatalln(err)
	}

	fmt.Println(result)
}

type calculation struct {
	operator epoch.Operator
	amount   int
	unit     string
}

func applyCalculations(t time.Time, calculations []calculation) (time.Time, error) {
	for _, calc := range calculations {
		result, err := epoch.Calculate(t, calc.operator, calc.amount, calc.unit)
		if err != nil {
			return time.Time{}, err
		}
		t = result
	}
	return t, nil
}

func run(input string, now, calc string, unit, formatName, tz string, quiet bool) (string, error) {
	var (
		err          error
		calculations []calculation
	)

	for _, token := range strings.Fields(calc) {
		operator, err := epoch.ToOperator(token[:1])
		if err != nil {
			return "", err
		}
		end := 1
		for end < len(token) && token[end] >= '0' && token[end] <= '9' {
			end++
		}
		amount, err := strconv.Atoi(token[1:end])
		if err != nil {
			return "", fmt.Errorf("invalid calculation %q: %w", token, err)
		}
		suffix := token[end:]
		calculations = append(calculations, calculation{operator: operator, amount: amount, unit: suffix})
	}

	if input == "" {
		input = now
	}

	input, unit, err = parseUnit(input, unit)
	if err != nil {
		return "", err
	}

	if unit != "guess" {
		if _, err := epoch.ParseUnit(unit); err != nil {
			return "", err
		}
	}

	// If the input can be parsed as a number, we assume it's an epoch timestamp. Convert to formatted string.
	if i, err := parseNumber(input); err == nil {
		t, resolvedUnit := parseTimestamp(unit, i, quiet)
		t = t.In(location(tz))

		if len(calculations) > 0 {
			// when applying arithmetics here, return as timestamp again
			t, err = applyCalculations(t, calculations)
			if err != nil {
				return "", err
			}
			value, err := epoch.ToTimestamp(t, resolvedUnit)
			return strconv.FormatInt(value, 10), err
		}

		format, err := epoch.FormatName(formatName)
		return formatTime(t, format), err
	}

	// Likely not an epoch timestamp as input. But a timezone and/or format was specified. Convert formatted input to another timezone and/or format.
	if tz != "" || formatName != "" {
		if unit != "guess" {
			return "", fmt.Errorf("can't use unit flag together with timezone or format flag on a formatted string (omit -unit flag)")
		}

		t, _, err := epoch.ParseFormatted(input, location(tz))
		if err != nil {
			return "", fmt.Errorf("failed to convert input: %v", err)
		}
		t = t.In(location(tz))

		t, err = applyCalculations(t, calculations)
		if err != nil {
			return "", err
		}

		format, err := epoch.FormatName(formatName)
		return formatTime(t, format), err
	}

	// Likely not an epoch timestamp as input, output formatted input time to timestamp.
	if formatName != "" {
		return "", fmt.Errorf("can't use specific format when converting to timestamp (omit -format flag)")
	}

	// convert formatted string to time type
	t, _, err := epoch.ParseFormatted(input, location(tz))
	if err != nil {
		log.Fatalf("failed to convert input: %v", err)
	}

	t, err = applyCalculations(t, calculations)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(timestamp(t, unit, quiet), 10), nil
}

func formatTime(t time.Time, layout string) string {
	if layout == epoch.TimeFormatHTTP {
		t = t.UTC()
	}
	return t.Format(layout)
}

// read program input from stdin or argument
func readInput() (string, error) {
	// from stdin/pipe
	if flag.NArg() == 0 {

		// check if it's piped or from empty stdin
		// https://stackoverflow.com/a/26567513
		stat, err := os.Stdin.Stat()
		if err != nil {
			return "", fmt.Errorf("failed to get stdin stats: %v", err)
		}
		if (stat.Mode() & os.ModeCharDevice) != 0 {
			return "", nil
		}

		return readLine(os.Stdin)
	}

	// from argument
	if flag.NArg() > 1 {
		return "", fmt.Errorf("takes at most one input")
	}

	return flag.Arg(0), nil
}

func readLine(r io.Reader) (string, error) {
	input, err := bufio.NewReader(r).ReadString('\n')
	if err != nil && (err != io.EOF || input == "") {
		return "", fmt.Errorf("failed to read input: %w", err)
	}
	return strings.TrimSpace(input), nil
}

func parseUnit(input, unitFlag string) (string, string, error) {
	// use suffix of input as unit, e.g.
	// "1234567890s" -> unit: "s"; input: "1234567890"
	//
	// keep "s" as last element in slice, otherwise,
	// it will match all other units as they end with an "s", too.
	for _, unit := range []string{"ns", "us", "ms", "s"} {
		if !strings.HasSuffix(input, unit) {
			continue
		}

		// check if remaining input is an integer, if not
		// it might be a time zone ending with 'unit'.
		// (I'm currently not aware of any, but let's be sure)
		inputTrim := strings.TrimSuffix(input, unit)
		if _, err := strconv.ParseInt(inputTrim, 10, 64); err != nil {
			continue
		}

		if unitFlag != "guess" && unitFlag != unit {
			return "", "", fmt.Errorf("mismatch between unit flag (%v) and input unit (%v)", unitFlag, unit)
		}

		return inputTrim, unit, nil
	}
	return input, unitFlag, nil
}

// parseNumber parses a timestamp and drops its decimal places, if there are any.
func parseNumber(input string) (int64, error) {
	whole, fraction, _ := strings.Cut(input, ".")
	for _, digit := range fraction {
		if digit < '0' || digit > '9' {
			return 0, strconv.ErrSyntax
		}
	}
	// A fraction without an integer part (e.g. -.5) truncates to zero.
	if fraction != "" && (whole == "" || whole == "+" || whole == "-") {
		return 0, nil
	}
	return strconv.ParseInt(whole, 10, 64)
}

func timestamp(t time.Time, unitFlag string, quiete bool) int64 {
	unit, err := epoch.ParseUnit(unitFlag)
	if err != nil {
		// use seconds as default unit
		unit = epoch.UnitSeconds
		if !quiete {
			fmt.Fprintln(os.Stderr, "using seconds as unit")
		}
	}

	// convert time to timestamp
	timestamp, err := epoch.ToTimestamp(t, unit)
	if err != nil {
		log.Fatalf("failed to convert timestamp: %v", err)
	}
	return timestamp
}

func parseTimestamp(unitFlag string, i int64, quiete bool) (time.Time, epoch.TimeUnit) {
	unit, err := epoch.ParseUnit(unitFlag)
	if err != nil {
		unit = epoch.GuessUnit(i, time.Now())

		if !quiete {
			switch unit {
			case epoch.UnitSeconds:
				fmt.Fprintln(os.Stderr, "guessed unit: seconds")
			case epoch.UnitMilliseconds:
				fmt.Fprintln(os.Stderr, "guessed unit: milliseconds")
			case epoch.UnitMicroseconds:
				fmt.Fprintln(os.Stderr, "guessed unit: microseconds")
			case epoch.UnitNanoseconds:
				fmt.Fprintln(os.Stderr, "guessed unit: nanoseconds")
			}
		}
	}

	t, err := epoch.ParseTimestamp(i, unit)
	if err != nil {
		log.Fatalf("failed to convert from timestamp: %v", err)
	}
	return t, unit
}

func location(tz string) *time.Location {
	if strings.ToLower(tz) == "local" || tz == "" {
		tz = "Local" // capital is important
	}

	loc, err := time.LoadLocation(tz)
	if err != nil {
		log.Fatalf("failed loading timezone '%v': %v\n", tz, err)
	}
	return loc
}
