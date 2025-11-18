package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	t.Run("zero size returns empty slice", func(t *testing.T) {
		result := generateRandomElements(0)
		if len(result) != 0 {
			t.Errorf("expected empty slice for size 0, got %d elements", len(result))
		}
	})

	t.Run("positive size returns correct length", func(t *testing.T) {
		size := 100
		result := generateRandomElements(size)
		if len(result) != size {
			t.Errorf("expected %d elements, got %d", size, len(result))
		}
		for _, v := range result {
			if v <= 0 {
				t.Errorf("expected positive numbers, got %d", v)
			}
		}
	})
}

func TestMaximum(t *testing.T) {
	t.Run("empty slice returns 0", func(t *testing.T) {
		result := maximum([]int{})
		if result != 0 {
			t.Errorf("expected 0 for empty slice, got %d", result)
		}
	})

	t.Run("single element returns that element", func(t *testing.T) {
		result := maximum([]int{42})
		if result != 42 {
			t.Errorf("expected 42, got %d", result)
		}
	})

	t.Run("multiple elements returns max", func(t *testing.T) {
		result := maximum([]int{3, 1, 4, 1, 5, 9, 2})
		if result != 9 {
			t.Errorf("expected 9, got %d", result)
		}
	})

	t.Run("all equal elements", func(t *testing.T) {
		result := maximum([]int{7, 7, 7})
		if result != 7 {
			t.Errorf("expected 7, got %d", result)
		}
	})
}

func TestMaxChunks(t *testing.T) {
	t.Run("empty slice returns 0", func(t *testing.T) {
		result := maxChunks([]int{})
		if result != 0 {
			t.Errorf("expected 0, got %d", result)
		}
	})

	t.Run("single element returns element", func(t *testing.T) {
		result := maxChunks([]int{42})
		if result != 42 {
			t.Errorf("expected 42, got %d", result)
		}
	})

	t.Run("large slice returns correct max", func(t *testing.T) {
		data := []int{1, 3, 5, 9, 2, 8, 7, 6, 4}
		result := maxChunks(data)
		expected := 9
		if result != expected {
			t.Errorf("expected %d, got %d", expected, result)
		}
	})

	t.Run("small slice (less than 8)", func(t *testing.T) {
		data := []int{10, 20, 30}
		result := maxChunks(data)
		expected := 30
		if result != expected {
			t.Errorf("expected %d, got %d", expected, result)
		}
	})
}
