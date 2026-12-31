package alert

type Kind string

const (
	KindPriceBelow  Kind = "price_below"
	KindBackInStock Kind = "back_in_stock"
)

type Rule struct {
	ID             int64
	WatchID        int64
	Kind           Kind
	ThresholdMinor *int64
	Currency       string
	Enabled        bool
	Armed          bool
}

type ObservationSnapshot struct {
	PriceMinor *int64
	Currency   string
	InStock    bool
}

type Decision struct {
	AlertID    int64
	ShouldFire bool
	NextArmed  bool
}

func Evaluate(rule Rule, obs ObservationSnapshot) Decision {
	if !rule.Enabled {
		return Decision{AlertID: rule.ID, ShouldFire: false, NextArmed: rule.Armed}
	}

	matched := false
	switch rule.Kind {
	case KindPriceBelow:
		if rule.ThresholdMinor != nil && obs.PriceMinor != nil &&
			rule.Currency != "" && rule.Currency == obs.Currency {
			matched = *obs.PriceMinor < *rule.ThresholdMinor
		}
	case KindBackInStock:
		matched = obs.InStock
	}

	if matched {
		if rule.Armed {
			return Decision{AlertID: rule.ID, ShouldFire: true, NextArmed: false}
		}
		return Decision{AlertID: rule.ID, ShouldFire: false, NextArmed: false}
	}
	return Decision{AlertID: rule.ID, ShouldFire: false, NextArmed: true}
}
