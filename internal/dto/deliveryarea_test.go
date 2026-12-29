package dto

import (
	"math"
	"testing"
)

func TestDeliveryAreaValidate(t *testing.T) {
	for _, ok := range []DeliveryArea{{42.02, 23.09, 5}, {42.02, 23.09, 0}, {-90, 180, 100}} {
		if err := ok.Validate(); err != nil {
			t.Errorf("%v: %v", ok, err)
		}
	}
	for _, bad := range []DeliveryArea{{91, 23, 5}, {42, 181, 5}, {42, 23, -1}, {42, 23, 101}, {math.NaN(), 23, 5}} {
		if bad.Validate() == nil {
			t.Errorf("%v should not be accepted", bad)
		}
	}
}
