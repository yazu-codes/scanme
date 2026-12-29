package dto

import "errors"

// DeliveryArea is where a place is and how far it usually delivers. Guests
// further away get a warning, they can still order.
type DeliveryArea struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
	// 0 means no limit.
	RadiusKm float64 `json:"radius_km"`
}

const maxRadiusKm = 100

func (a DeliveryArea) Validate() error {
	if !(a.Lat >= -90 && a.Lat <= 90 && a.Lng >= -180 && a.Lng <= 180) {
		return errors.New("lat and lng must be a point on the map")
	}
	if !(a.RadiusKm >= 0 && a.RadiusKm <= maxRadiusKm) {
		return errors.New("radius_km must be between 0 and 100")
	}
	return nil
}
