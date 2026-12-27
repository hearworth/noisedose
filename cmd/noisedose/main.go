// Command noisedose prints how much of each published noise limit a day of sounds uses.
//
//	noisedose 94:2h 88.5:3h30m
//	noisedose -days 3 -nrr 25 -json 94:2h
//	noisedose -rules
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/hearworth/noisedose"
)

const page = "https://hearworth.com/safe-decibel-levels/"

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func parse(arg string) (e noisedose.Exposure, err error) {
	level, span, ok := strings.Cut(arg, ":")
	if !ok {
		return e, fmt.Errorf("%q: write a level and a time, such as 94:2h or 88.5:45m", arg)
	}
	if e.LevelDB, err = strconv.ParseFloat(level, 64); err != nil {
		return e, fmt.Errorf("%q: the level is not a number", arg)
	}
	d, err := time.ParseDuration(span)
	if err != nil {
		return e, fmt.Errorf("%q: the time is not a duration, such as 2h, 45m or 1h30m", arg)
	}
	e.Hours = d.Hours()
	return e, nil
}

func pct(r *noisedose.Result) string {
	if r == nil {
		return "-"
	}
	return strconv.FormatFloat(r.DosePct, 'f', -1, 64) + "%"
}

func level(r *noisedose.Result) string {
	if r == nil || r.LevelDB == nil {
		return "-"
	}
	return strconv.FormatFloat(*r.LevelDB, 'f', -1, 64) + " dBA"
}

func run(args []string, out, errw io.Writer) int {
	f := flag.NewFlagSet("noisedose", flag.ContinueOnError)
	f.SetOutput(errw)
	days := f.Int("days", 5, "days a week like this one, 1 to 7")
	nrr := f.Float64("nrr", -1, "NRR on the hearing protector's label, 0 to 40")
	asJSON := f.Bool("json", false, "print JSON")
	list := f.Bool("rules", false, "print every limit with the official sentence it comes from")
	version := f.Bool("version", false, "print the version")
	f.Usage = func() {
		fmt.Fprintf(errw, "Usage: noisedose [flags] LEVEL:TIME ...\nExample: noisedose -days 3 94:2h 88.5:45m\n\n")
		f.PrintDefaults()
		fmt.Fprintf(errw, "\nWhat the limits mean: %s\n", page)
	}
	if err := f.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	fail := func(err error) int { fmt.Fprintln(errw, "noisedose:", err); return 2 }
	emit := func(v any) int {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		if err := enc.Encode(v); err != nil {
			return fail(err)
		}
		return 0
	}
	switch {
	case *version:
		fmt.Fprintln(out, noisedose.Version)
		return 0
	case *list && *asJSON:
		return emit(noisedose.Rules())
	case *list:
		for _, r := range noisedose.Rules() {
			fmt.Fprintf(out, "%s\n", r.Name)
			for _, s := range r.Sources {
				fmt.Fprintf(out, "  \"%s\"\n  %s, read %s: %s\n", s.Quote, s.Publisher, s.Read, s.URL)
			}
			fmt.Fprintln(out)
		}
		return 0
	case f.NArg() == 0:
		f.Usage()
		return 2
	}
	var e []noisedose.Exposure
	for _, a := range f.Args() {
		x, err := parse(a)
		if err != nil {
			return fail(err)
		}
		e = append(e, x)
	}
	all, err := noisedose.Assess(e, *days)
	if err != nil {
		return fail(err)
	}
	var twa, under *float64
	if *nrr != -1 {
		for _, a := range all {
			if a.Rule.ID == "action" && a.Day != nil {
				twa = a.Day.LevelDB
			}
		}
		if twa == nil {
			return fail(fmt.Errorf("the protector estimate needs an 8-hour average, and the workplace method gives none for this day"))
		}
		u, err := noisedose.UnderProtector('A', *twa, *nrr)
		if err != nil {
			return fail(err)
		}
		under = &u
	}
	if *asJSON {
		return emit(map[string]any{"version": noisedose.Version, "exposures": e, "days": *days, "rules": all, "estimated_twa_under_protector": under, "about": page})
	}
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintf(w, "RULE\tDAY\tWEEK (%d d)\tAVERAGE\n", *days)
	rail := false
	for _, a := range all {
		if a.OverCeiling {
			rail = rail || a.RailException
			fmt.Fprintf(w, "%s\tover %g dBA, no time allowed\t-\t-\n", a.Rule.Name, *a.Rule.CeilingDB)
			continue
		}
		avg := a.Day
		if avg == nil {
			avg = a.Week
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", a.Rule.Name, pct(a.Day), pct(a.Week), level(avg))
	}
	w.Flush()
	if rail {
		fmt.Fprintln(out, "\nRailroads only: 49 CFR 227.105 permits continuous noise above 115 and up to 120 dBA for 5 seconds a day in all.")
	}
	if under != nil {
		fmt.Fprintf(out, "\nUnder a protector labeled NRR %g worn the whole time, OSHA's Appendix B method estimates %g dBA, from %g dBA.\n", *nrr, *under, *twa)
	}
	fmt.Fprintf(out, "\n100%% is the whole limit; under 100%% is not a promise that a sound is harmless. Limits explained: %s\n", page)
	return 0
}
