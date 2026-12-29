package dto

import (
	"fmt"
	"regexp"
	"slices"
)

// OrderHours says when a place takes orders, for each order type and weekday
// ("mon" to "sun"). A type or a day without times is closed.
type OrderHours map[string]map[string][]TimeRange

// TimeRange is a time of day like "10:00" to "22:30", on the place's clock. If
// Close isn't after Open it is on the next day: "18:00" to "02:00". The same
// time twice is 24 hours.
type TimeRange struct {
	Open  string `json:"open"`
	Close string `json:"close"`
}

const maxRangesPerDay = 4

var (
	weekdays  = []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}
	timeOfDay = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)
)

// Validate checks the hours against the order types there are.
func (h OrderHours) Validate(orderTypes []string) error {
	for orderType, week := range h {
		if !slices.Contains(orderTypes, orderType) {
			return fmt.Errorf("unknown order type %q", orderType)
		}
		for day, ranges := range week {
			if !slices.Contains(weekdays, day) {
				return fmt.Errorf("unknown day %q", day)
			}
			if len(ranges) > maxRangesPerDay {
				return fmt.Errorf("a day can have at most %d times", maxRangesPerDay)
			}
			for _, r := range ranges {
				if !timeOfDay.MatchString(r.Open) || !timeOfDay.MatchString(r.Close) {
					return fmt.Errorf("times must look like 10:00, got %q to %q", r.Open, r.Close)
				}
			}
		}
	}
	return nil
}
