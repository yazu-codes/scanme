package model

import (
	"fmt"
	"slices"
	"strings"
)

// OrderTypes are the ways a guest can order, in the order they are offered.
var OrderTypes = []string{"table", "room", "delivery"}

// JoinOrderTypes validates the types and returns them as stored on a menu:
// comma separated, without duplicates. No types means ordering is off.
func JoinOrderTypes(types []string) (string, error) {
	for _, t := range types {
		if !slices.Contains(OrderTypes, t) {
			return "", fmt.Errorf("unknown order type %q", t)
		}
	}
	var enabled []string
	for _, t := range OrderTypes {
		if slices.Contains(types, t) {
			enabled = append(enabled, t)
		}
	}
	return strings.Join(enabled, ","), nil
}

// SplitOrderTypes is the reverse of JoinOrderTypes.
func SplitOrderTypes(stored string) []string {
	if stored == "" {
		return nil
	}
	return strings.Split(stored, ",")
}
