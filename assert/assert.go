package assert

import "testing"

func True(t *testing.T, actual bool) {
	if !actual {
		t.Errorf("expected assertion to be true")
	}
}

func False(t *testing.T, actual bool) {
	if actual {
		t.Errorf("expected assertion to be false")
	}
}
