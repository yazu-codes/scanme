package model

import "testing"

func TestJoinOrderTypes(t *testing.T) {
	got, err := JoinOrderTypes([]string{"delivery", "table", "table"})
	if err != nil || got != "table,delivery" {
		t.Fatalf("got %q, %v", got, err)
	}
	if got, err := JoinOrderTypes(nil); err != nil || got != "" {
		t.Fatalf("no types: got %q, %v", got, err)
	}
	if _, err := JoinOrderTypes([]string{"table,room"}); err == nil {
		t.Fatal("an unknown type was accepted")
	}
	if got := SplitOrderTypes(""); len(got) != 0 {
		t.Fatalf("off: got %v", got)
	}
}
