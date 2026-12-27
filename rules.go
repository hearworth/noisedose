package noisedose

// Source is the official sentence a number was read from.
type Source struct {
	Quote     string `json:"quote"`
	URL       string `json:"url"`
	Publisher string `json:"publisher"`
	Read      string `json:"read"` // date, YYYY-MM-DD
}

// Rule is one published limit. A nil pointer means the text sets no such value.
type Rule struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	CriterionDB    float64  `json:"criterion_db"`
	CriterionHours float64  `json:"criterion_hours"`
	ExchangeDB     float64  `json:"exchange_db"`
	ThresholdDB    *float64 `json:"threshold_db"`          // quieter periods are not counted
	CeilingDB      *float64 `json:"ceiling_db"`            // no time is allowed above it
	RailCeilingDB  *float64 `json:"rail_ceiling_db"`       // railroads only: up to here for 5 seconds a day in all (49 CFR 227.105(d))
	WeekHours      float64  `json:"week_hours,omitempty"`  // weekly form of the limit, 0 when there is none
	WeeklyOnly     bool     `json:"weekly_only,omitempty"` // the limit has no daily form
	Sources        []Source `json:"sources"`
}

func db(v float64) *float64 { return &v }

// Rules returns the published limits, each with its sources.
func Rules() []Rule { return append([]Rule(nil), rules...) }

// Assessment is the result of one rule. Day is nil for a weekly rule, Week is nil for a daily one. Both are nil when the
// loudest period is over the rule's ceiling, because the rule then allows no time at all.
type Assessment struct {
	Rule          Rule    `json:"rule"`
	OverCeiling   bool    `json:"over_ceiling"`
	RailException bool    `json:"rail_exception"` // over the ceiling, but within the 5 seconds a day railroads may allow
	Day           *Result `json:"day"`
	Week          *Result `json:"week"`
}

// Assess applies every published limit to the same day, repeated days times in the week.
func Assess(e []Exposure, days int) ([]Assessment, error) {
	if days < 1 || days > 7 {
		return nil, &FieldError{"days", "a whole number from 1 to 7"}
	}
	loudest := 0.0
	for _, x := range e {
		loudest = max(loudest, x.LevelDB)
	}
	out := make([]Assessment, 0, len(rules))
	for _, r := range rules {
		c := Criterion{r.CriterionDB, r.CriterionHours, r.ExchangeDB, r.ThresholdDB}
		day, err := Day(e, c)
		if err != nil {
			return nil, err
		}
		a := Assessment{Rule: r, OverCeiling: r.CeilingDB != nil && loudest > *r.CeilingDB}
		a.RailException = a.OverCeiling && r.RailCeilingDB != nil && loudest <= *r.RailCeilingDB
		if !a.OverCeiling {
			if !r.WeeklyOnly {
				a.Day = &day
			}
			if r.WeekHours > 0 {
				c.Hours = r.WeekHours
				week, err := Week(e, days, c)
				if err != nil {
					return nil, err
				}
				a.Week = &week
			}
		}
		out = append(out, a)
	}
	return out, nil
}
