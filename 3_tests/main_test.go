package main

import "testing"

func TestGetVersion(t *testing.T) {
	expected := "Version 1.0.0"
	got := GetVersion(DESKTOP)

	if expected != got {
		t.Errorf("Expected %q Got %q", expected, got)
	}
}
