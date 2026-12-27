// Package noisedose works out how much of a noise limit a day or a week of sounds uses, under seven published limits at once:
// the NIOSH recommended limit, the OSHA and MSHA permissible limit, the OSHA, MSHA and railroad action level, the WHO leisure
// listening limit, the EPA 24-hour level and the two British workplace values.
//
// Every number in a [Rule] comes with the sentence of the official text it was read from, its address and the date it was read.
// The same limits are explained, with the full OSHA table, at https://hearworth.com/safe-decibel-levels/.
//
// The package computes; it does not say that a sound is safe, and it is not a workplace assessment or medical advice.
package noisedose

import (
	"fmt"
	"math"
)

// Version of the package.
const Version = "0.1.0"

// EqualEnergy is the exchange rate of an equal-energy average: 10·log10(2), about 3.01 dB.
var EqualEnergy = 10 * math.Log10(2)

// Exposure is one period of the day: an A-weighted level and the time spent in it.
type Exposure struct {
	LevelDB float64 `json:"level_db"`
	Hours   float64 `json:"hours"`
}

// Criterion is the limit a dose is measured against. ThresholdDB is optional: a period under it counts for nothing.
type Criterion struct {
	LevelDB     float64
	Hours       float64 // per day for Day (at most 24), per week for Week (at most 168)
	ExchangeDB  float64
	ThresholdDB *float64
}

// Result of a day or of a week. LevelDB is nil when no period counts.
type Result struct {
	AllowedHours  []float64 `json:"allowed_hours"` // time allowed at each level on its own, per day or per week
	DosePct       float64   `json:"dose_pct"`      // 100 is the whole limit
	LevelDB       *float64  `json:"level_db"`      // steady level that would use the same share: the TWA for a day
	OverCriterion bool      `json:"over_criterion"`
}

// FieldError names the input that is out of range.
type FieldError struct{ Field, Rule string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Rule }

// round halves up, as the reference engine does.
func round(x, unit float64) float64 {
	x *= unit
	f := math.Floor(x)
	if x-f >= 0.5 {
		f++
	}
	return f / unit
}

func within(n, lo, hi float64) bool { return n >= lo && n <= hi } // false for NaN

func positive(n, hi float64) bool { return n > 0 && n <= hi }

func check(e []Exposure, c Criterion, maxHours float64, hoursField string) error {
	if len(e) < 1 || len(e) > 12 {
		return &FieldError{"exposures", "1 to 12 periods"}
	}
	total := 0.0
	for k, x := range e {
		if !within(x.LevelDB, 0, 200) {
			return &FieldError{fmt.Sprintf("exposures[%d].level_db", k), "from 0 to 200"}
		}
		if !positive(x.Hours, 24) {
			return &FieldError{fmt.Sprintf("exposures[%d].hours", k), "more than 0 and at most 24"}
		}
		total += x.Hours
	}
	switch {
	case total > 24:
		return &FieldError{"exposures", "at most 24 hours in total"}
	case !within(c.LevelDB, 0, 200):
		return &FieldError{"criterion_db", "from 0 to 200"}
	case !positive(c.ExchangeDB, 20):
		return &FieldError{"exchange_db", "more than 0 and at most 20"}
	case c.ThresholdDB != nil && !within(*c.ThresholdDB, 0, 200):
		return &FieldError{"threshold_db", "from 0 to 200"}
	case !positive(c.Hours, maxHours):
		return &FieldError{hoursField, fmt.Sprintf("more than 0 and at most %g", maxHours)}
	}
	return nil
}

func share(e []Exposure, c Criterion, times float64) Result {
	r, dose := Result{AllowedHours: make([]float64, len(e))}, 0.0
	for k, x := range e {
		allowed := c.Hours / math.Exp2((x.LevelDB-c.LevelDB)/c.ExchangeDB)
		r.AllowedHours[k] = round(allowed, 100)
		if c.ThresholdDB == nil || x.LevelDB >= *c.ThresholdDB {
			dose += x.Hours * times / allowed
		}
	}
	dose *= 100
	r.DosePct = round(dose, 10)
	r.OverCriterion = r.DosePct > 100
	if dose != 0 {
		level := round(c.LevelDB+c.ExchangeDB*math.Log2(dose/100), 10)
		r.LevelDB = &level
	}
	return r
}

// Day returns the noise dose of one day by the method of 29 CFR 1910.95 Appendix A.
func Day(e []Exposure, c Criterion) (Result, error) {
	if err := check(e, c, 24, "criterion_hours"); err != nil {
		return Result{}, err
	}
	return share(e, c, 1), nil
}

// Week returns the dose of a week made of the same day repeated days times.
func Week(e []Exposure, days int, c Criterion) (Result, error) {
	if err := check(e, c, 168, "criterion_hours_week"); err != nil {
		return Result{}, err
	}
	if days < 1 || days > 7 {
		return Result{}, &FieldError{"days", "a whole number from 1 to 7"}
	}
	return share(e, c, float64(days)), nil
}

// UnderProtector estimates the exposure under a hearing protector from the NRR on its label, by the employer method of
// 29 CFR 1910.95 Appendix B: the NRR is subtracted from a C-weighted average, the NRR less 7 dB from an A-weighted one.
// Weighting is 'A' or 'C'; both numbers take one decimal at most. The label is a laboratory figure, not what one person gets.
func UnderProtector(weighting byte, twaDB, nrrDB float64) (float64, error) {
	t, n := math.Round(twaDB*10), math.Round(nrrDB*10)
	switch {
	case weighting != 'A' && weighting != 'C':
		return 0, &FieldError{"weighting", "A or C"}
	case !within(twaDB, 50, 140) || math.Abs(twaDB*10-t) >= 1e-9:
		return 0, &FieldError{"twa_db", "from 50 to 140, one decimal at most"}
	case !within(nrrDB, 0, 40) || math.Abs(nrrDB*10-n) >= 1e-9:
		return 0, &FieldError{"nrr_db", "from 0 to 40, one decimal at most"}
	}
	if weighting == 'A' {
		n -= 70
	}
	return (t - n) / 10, nil
}
