package main

import (
	"slices"
	"testing"
)

func TestSum(t *testing.T) {

	checkSums := func(t *testing.T, got, expected int) {
		t.Helper()
		if got != expected {
			t.Errorf("got %v expected %v", got, expected)
		}
	}

	t.Run("collection of 5 numbers", func(t *testing.T) {
		numbers := [5]int{1, 2, 3, 4, 5}

		got := SumArr(numbers)
		expected := 15

		checkSums(t, got, expected)
	})

	t.Run("collection of any size", func(t *testing.T) {
		numbers := []int{1, 2, 3}

		got := SumSlice(numbers)
		expected := 6

		checkSums(t, got, expected)

	})
}

func TestSumAll(t *testing.T) {
	t.Run("sum all arrays in argument", func(t *testing.T) {
		got := SumAll([]int{1, 2}, []int{0, 9})
		expected := []int{3, 9}

		if !slices.Equal(got, expected) {
			t.Errorf("got %v expected %v", got, expected)
		}
	})
}

func TestSumAllTails(t *testing.T) {

	checkSums := func(t *testing.T, got, want []int) {
		t.Helper()
		if !slices.Equal(got, want) {
			t.Errorf("got %v want %v", got, want)
		}
	}

	t.Run("make the sums of tails of", func(t *testing.T) {
		got := SumAllTails([]int{1, 2}, []int{0, 9})
		want := []int{2, 9}
		checkSums(t, got, want)
	})

	t.Run("safely sum empty slices", func(t *testing.T) {
		got := SumAllTails([]int{}, []int{3, 4, 5})
		want := []int{0, 9}
		checkSums(t, got, want)
	})

}

func TestClone(t *testing.T) {

	t.Run("clone is same size as original", func(t *testing.T) {
		original := []int{1, 2, 3}
		clone := Clone(original)

		if len(original) != len(clone) {
			t.Fatalf("clone length mismatch: got %d, want %d", len(clone), len(original))
		}
	})

	t.Run("clone has same contents as original", func(t *testing.T) {
		original := []int{1, 2, 3}
		clone := Clone(original)

		if !slices.Equal(original, clone) {
			t.Fatalf("clone content mismatch: got %v, want %v", clone, original)
		}
	})

	t.Run("clone does not affect original", func(t *testing.T) {
		original := []int{1, 2, 3}
		clone := Clone(original)

		clone[0] = 55555
		if original[0] == 55555 {
			t.Error("reference leak: clone shares same underlying array with source")
		}
	})

}
