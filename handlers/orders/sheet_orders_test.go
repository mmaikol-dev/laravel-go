package orders

import "testing"

func TestSameValueComparesContents(t *testing.T) {
	left := "pending"
	right := "pending"

	if !sameValue(&left, &right) {
		t.Fatal("expected equal values held by different pointers to match")
	}

	right = "delivered"
	if sameValue(&left, &right) {
		t.Fatal("expected different values not to match")
	}

	if !sameValue(nil, nil) {
		t.Fatal("expected two nil values to match")
	}
	if sameValue(nil, &right) {
		t.Fatal("expected nil and non-nil values not to match")
	}
}
