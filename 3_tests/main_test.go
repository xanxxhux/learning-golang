package main

import "testing"

func TestGetVersion(t *testing.T) {
	t.Run(
		"test returns correct version for platform mobile",
		func(t *testing.T) {
			expected := "Version 0.0.1"
			got := GetVersion(MOBILE)

			assertCorrectMessage(t, got, expected)
		},
	)
	t.Run(
		"test returns correct version for platform desktop",
		func(t *testing.T) {
			expected := "Version 1.0.0"
			got := GetVersion(DESKTOP)

			assertCorrectMessage(t, got, expected)
		},
	)
	t.Run(
		"test handles unknown platforms",
		func(t *testing.T) {
			expected := "Unsupported platform"
			got := GetVersion("an unknown platform")

			assertCorrectMessage(t, got, expected)
		},
	)
	t.Run(
		"test returns info about upcoming platforms",
		func(t *testing.T) {
			expected := "Coming soon"
			got := GetVersion(SMARTWATCH)

			assertCorrectMessage(t, got, expected)
		},
	)
}

func assertCorrectMessage(t testing.TB, got, want string) {
	// t.Helper() marks this function as a test helper which means
	// when a test fails, the error line number will point to
	// where this function was called rather than inside this function
	t.Helper()
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
