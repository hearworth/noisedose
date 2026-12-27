package noisedose

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
)

type input struct {
	Exposures []Exposure `json:"exposures"`
	Criterion float64    `json:"criterion_db"`
	Hours     float64    `json:"criterion_hours"`
	WeekHours float64    `json:"criterion_hours_week"`
	Exchange  float64    `json:"exchange_db"`
	Threshold *float64   `json:"threshold_db"`
	Days      float64    `json:"days"`
	Weighting string     `json:"weighting"`
	TWA       float64    `json:"twa_db"`
	NRR       float64    `json:"nrr_db"`
}
type vector struct {
	ID    int
	Fn    string
	In    input
	Field string
	Out   struct {
		Allowed []float64 `json:"allowed_hours"`
		Dose    float64   `json:"dose_pct"`
		TWA     *float64  `json:"twa_db"`
		Level   *float64  `json:"level_db"`
		Over    bool      `json:"over_criterion"`
		Under   float64   `json:"estimated_twa_dba"`
	}
}

// An error vector holding a value Go cannot even type (a string for a level) is refused by the compiler: it is skipped here.
type vectorSet struct {
	Valid  []vector
	Errors []json.RawMessage
}

func (s vectorSet) refused() (out []vector) {
	for _, raw := range s.Errors {
		var v vector
		if json.Unmarshal(raw, &v) == nil {
			out = append(out, v)
		}
	}
	return out
}

func vectors(t *testing.T, name string) (v vectorSet) {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name + ".json")
	if err == nil {
		err = json.Unmarshal(b, &v)
	}
	if err != nil || len(v.Valid) < 20 || len(v.Errors) < 6 {
		t.Fatalf("%s: %v, %d valid, %d errors", name, err, len(v.Valid), len(v.Errors))
	}
	return v
}

func run(v vector) (Result, error) {
	c := Criterion{v.In.Criterion, v.In.Hours, v.In.Exchange, v.In.Threshold}
	if v.Fn == "week" {
		c.Hours = v.In.WeekHours
		if v.In.Days != math.Trunc(v.In.Days) {
			return Result{}, &FieldError{"days", "a whole number from 1 to 7"} // an int cannot hold it
		}
		return Week(v.In.Exposures, int(v.In.Days), c)
	}
	return Day(v.In.Exposures, c)
}

func same(a, b *float64) bool { return (a == nil) == (b == nil) && (a == nil || *a == *b) }

// The vectors were worked out by a separate Python program, not by this code.
func TestReferenceVectors(t *testing.T) {
	for _, name := range []string{"noisedose-v1.0", "noisedose-v1.1"} {
		set := vectors(t, name)
		for _, v := range set.Valid {
			r, err := run(v)
			level := v.Out.TWA
			if v.Fn == "week" {
				level = v.Out.Level
			} else if fmt.Sprint(r.AllowedHours) != fmt.Sprint(v.Out.Allowed) {
				t.Errorf("%s %d: allowed %v, want %v", name, v.ID, r.AllowedHours, v.Out.Allowed)
			}
			if err != nil || r.DosePct != v.Out.Dose || !same(r.LevelDB, level) || r.OverCriterion != v.Out.Over {
				t.Errorf("%s %d: %+v %v, want %+v", name, v.ID, r, err, v.Out)
			}
		}
		for _, v := range set.refused() {
			var fe *FieldError
			if _, err := run(v); !errors.As(err, &fe) || fe.Field != v.Field {
				t.Errorf("%s %d: error %v, want field %s", name, v.ID, err, v.Field)
			}
		}
	}
}

func TestProtectorVectors(t *testing.T) {
	set := vectors(t, "hearingprotection-v1.0")
	for _, v := range set.Valid {
		if got, err := UnderProtector(v.In.Weighting[0], v.In.TWA, v.In.NRR); err != nil || got != v.Out.Under {
			t.Errorf("%d: %v %v, want %v", v.ID, got, err, v.Out.Under)
		}
	}
	for _, v := range set.refused() {
		if _, err := UnderProtector((v.In.Weighting + "?")[0], v.In.TWA, v.In.NRR); err == nil {
			t.Errorf("%d: no error", v.ID)
		}
	}
}

// Each limit, applied to the level and the time it is written for, uses exactly all of it.
func TestRules(t *testing.T) {
	if len(Rules()) != 7 {
		t.Fatalf("%d rules", len(Rules()))
	}
	for _, r := range Rules() {
		c := Criterion{r.CriterionDB, r.CriterionHours, r.ExchangeDB, r.ThresholdDB}
		if d, err := Day([]Exposure{{r.CriterionDB, r.CriterionHours}}, c); err != nil || d.DosePct != 100 {
			t.Errorf("%s: %v %v", r.ID, d.DosePct, err)
		}
		if len(r.Sources) == 0 {
			t.Errorf("%s: no source", r.ID)
		}
		for _, s := range r.Sources {
			if s.Quote == "" || !strings.HasPrefix(s.URL, "https://") || len(s.Read) != 10 {
				t.Errorf("%s: source %+v", r.ID, s)
			}
		}
	}
}

// OSHA Table G-16, row by row: each printed duration at its printed level is the whole limit.
func TestTableG16(t *testing.T) {
	pel := Criterion{90, 8, 5, db(90)}
	for level, hours := range map[float64]float64{90: 8, 95: 4, 100: 2, 105: 1, 110: 0.5, 115: 0.25} {
		if d, err := Day([]Exposure{{level, hours}}, pel); err != nil || d.DosePct != 100 {
			t.Errorf("%g dBA for %g h: %v %v", level, hours, d.DosePct, err)
		}
	}
}

// 115 dBA for the US rules (120 for railroads, a few seconds a day), 140 dBA for the NIOSH recommendation.
func TestCeilings(t *testing.T) {
	for level, rail := range map[float64]bool{115: false, 118: true, 120: true, 121: false, 140: false, 141: false} {
		all, err := Assess([]Exposure{{level, 0.001}}, 5)
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range all {
			over := a.Rule.CeilingDB != nil && level > map[string]float64{"niosh": 140, "pel": 115, "action": 115}[a.Rule.ID]
			if a.OverCeiling != over || a.RailException != (rail && a.Rule.ID == "action") || (over && a.Day != nil) {
				t.Errorf("%g dBA, %s: %+v", level, a.Rule.ID, a)
			}
		}
	}
}

// NIOSH counts the levels from 80 to 140 dBA only.
func TestNIOSHRange(t *testing.T) {
	all, err := Assess([]Exposure{{79.9, 12}, {88, 4}}, 5)
	if err != nil || all[0].Rule.ID != "niosh" || all[0].Day.DosePct != 100 {
		t.Errorf("%+v %v", all[0].Day, err)
	}
}

func ExampleAssess() {
	// Two hours at a concert, 94 dBA, once a week.
	all, _ := Assess([]Exposure{{LevelDB: 94, Hours: 2}}, 1)
	for _, a := range all[:4] {
		if a.Day != nil {
			fmt.Printf("%s: %g%% of the day\n", a.Rule.Name, a.Day.DosePct)
		} else {
			fmt.Printf("%s: %g%% of the week\n", a.Rule.Name, a.Week.DosePct)
		}
	}
	// Output:
	// NIOSH recommended limit, 85 dBA: 200% of the day
	// OSHA and mine permissible limit, 90 dBA: 43.5% of the day
	// OSHA, mine and railroad action level, 85 dBA: 87.1% of the day
	// WHO leisure listening limit, 80 dBA for 40 hours a week: 127% of the week
}
