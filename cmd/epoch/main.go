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
		format      = flag.String("format", "", "output format: named (rfc3339), strftime (%Y-%m-%d) or simple ({YYYY}-{MM}-{DD})")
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
		return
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

func run(input, now, calc, unitFlag, formatName, tz string, quiet bool) (string, error) {
	if input == "" {
		input = now
	}
	input, unitFlag, err := parseUnit(input, unitFlag)
	if err != nil {
		return "", err
	}
	unit := epoch.UnitSeconds
	if unitFlag != "guess" {
		unit, err = epoch.ParseUnit(unitFlag)
		if err != nil {
			return "", err
		}
	}
	loc := time.Local
	if tz != "" && !strings.EqualFold(tz, "local") {
		loc, err = time.LoadLocation(tz)
		if err != nil {
			return "", fmt.Errorf("failed loading timezone '%s': %w", tz, err)
		}
	}

	var t time.Time
	var outputTimestamp bool
	value, parseErr := parseNumber(input)
	numeric := parseErr == nil
	if numeric {
		if unitFlag == "guess" {
			unit = epoch.GuessUnit(value, time.Now())
			if !quiet {
				names := [...]string{
					epoch.UnitSeconds:      "seconds",
					epoch.UnitMilliseconds: "milliseconds",
					epoch.UnitMicroseconds: "microseconds",
					epoch.UnitNanoseconds:  "nanoseconds",
				}
				fmt.Fprintln(os.Stderr, "guessed unit:", names[unit])
			}
		}
		t, err = epoch.ParseTimestamp(value, unit)
		// Arithmetic on a timestamp preserves its unit.
		outputTimestamp = strings.TrimSpace(calc) != ""
	} else {
		outputTimestamp = tz == "" && formatName == ""
		if !outputTimestamp && unitFlag != "guess" {
			return "", fmt.Errorf("can't use unit flag together with timezone or format flag on a formatted string (omit -unit flag)")
		}
		t, _, err = epoch.ParseFormatted(input, loc)
	}
	if err != nil {
		return "", fmt.Errorf("failed to convert input: %w", err)
	}
	if numeric || !outputTimestamp {
		t = t.In(loc)
	}
	t, err = applyCalculations(t, calc)
	if err != nil {
		return "", err
	}
	if outputTimestamp {
		if !numeric && unitFlag == "guess" && !quiet {
			fmt.Fprintln(os.Stderr, "using seconds as unit")
		}
		value, err = epoch.ToTimestamp(t, unit)
		if err != nil {
			return "", fmt.Errorf("failed to convert timestamp: %w", err)
		}
		return strconv.FormatInt(value, 10), nil
	}
	return formatTime(t, formatName)
}

func applyCalculations(t time.Time, calc string) (time.Time, error) {
	for token := range strings.FieldsSeq(calc) {
		operator, err := epoch.ToOperator(token[:1])
		if err != nil {
			return time.Time{}, err
		}
		end := 1
		for end < len(token) && token[end] >= '0' && token[end] <= '9' {
			end++
		}
		amount, err := strconv.Atoi(token[1:end])
		if err != nil {
			return time.Time{}, fmt.Errorf("invalid calculation %q: %w", token, err)
		}
		t, err = epoch.Calculate(t, operator, amount, token[end:])
		if err != nil {
			return time.Time{}, err
		}
	}
	return t, nil
}

func formatTime(t time.Time, format string) (string, error) {
	if strings.Contains(format, "%") {
		return epoch.Strftime(t, format)
	}
	if strings.ContainsAny(format, "{}") {
		layout := epoch.FormatSimple(format)
		if strings.ContainsAny(layout, "{}") {
			return "", fmt.Errorf("invalid simple format %q", format)
		}
		return t.Format(layout), nil
	}
	layout, err := epoch.FormatName(format)
	if err != nil {
		return "", err
	}
	if layout == epoch.TimeFormatHTTP {
		t = t.UTC()
	}
	return t.Format(layout), nil
}

func readInput() (string, error) {
	switch flag.NArg() {
	case 0:
		stat, err := os.Stdin.Stat()
		if err != nil {
			return "", fmt.Errorf("failed to get stdin stats: %w", err)
		}
		if stat.Mode()&os.ModeCharDevice != 0 {
			return "", nil
		}
		return readLine(os.Stdin)
	case 1:
		return flag.Arg(0), nil
	default:
		return "", fmt.Errorf("takes at most one input")
	}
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
		inputTrim, found := strings.CutSuffix(input, unit)
		if !found {
			continue
		}

		// check if remaining input is an integer, if not
		// it might be a time zone ending with 'unit'.
		// (I'm currently not aware of any, but let's be sure)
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
