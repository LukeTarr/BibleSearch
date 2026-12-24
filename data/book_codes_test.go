package data

import "testing"

func TestEzekielBookAbbrev(t *testing.T) {
	if got := BookAbbrevMap["Ezekiel"]; got != "Ezk" {
		t.Errorf("Ezekiel abbreviation = %q, want %q", got, "Ezk")
	}
}
