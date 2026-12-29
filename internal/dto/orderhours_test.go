package dto

import "testing"

func TestOrderHoursValidate(t *testing.T) {
	types := []string{"table", "delivery"}
	day := func(day, open, close string) OrderHours {
		return OrderHours{"delivery": {day: {{Open: open, Close: close}}}}
	}
	for _, ok := range []OrderHours{nil, {}, {"table": {}}, {"table": {"mon": nil}}, day("sun", "18:00", "02:00"), day("mon", "00:00", "00:00")} {
		if err := ok.Validate(types); err != nil {
			t.Errorf("%v: %v", ok, err)
		}
	}
	for _, bad := range []OrderHours{
		{"takeaway": {}}, day("monday", "10:00", "20:00"), day("mon", "24:00", "02:00"), day("mon", "9:00", "20:00"),
		day("mon", "10:00", ""), day("mon", "10:00", "20:60"), {"table": {"mon": make([]TimeRange, 5)}},
	} {
		if bad.Validate(types) == nil {
			t.Errorf("%v should not be accepted", bad)
		}
	}
}
