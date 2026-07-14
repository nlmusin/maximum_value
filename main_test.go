package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	t.Run("Normal size", func(t *testing.T) {
		size := 100
		res := generateRandomElements(size)
		if len(res) != size {
			t.Errorf("expected slice size %d, got %d", size, len(res))
		}
	})

	t.Run("Zero size", func(t *testing.T) {
		res := generateRandomElements(0)
		if len(res) != 0 {
			t.Errorf("expected empty slice for size 0, got slice of length %d", len(res))
		}
	})
	t.Run("Negative size", func(t *testing.T) {
		res := generateRandomElements(-5)
		if len(res) != 0 {
			t.Errorf("expected empty slice for negative size, got slice of length %d", len(res))
		}
	})
}
func TestMaximum(t *testing.T) {
	t.Run("Normal slice", func(t *testing.T) {
		data := []int{1, 5, 20, 3, 8}
		expected := 20
		res := maximum(data)
		if res != expected {
			t.Errorf("expected maximum to be %d, got %d", expected, res)
		}
	})

	t.Run("Single element", func(t *testing.T) {
		data := []int{42}
		expected := 42
		res := maximum(data)
		if res != expected {
			t.Errorf("expected maximum to be %d, got %d", expected, res)
		}
	})

	t.Run("Empty slice", func(t *testing.T) {
		var data []int
		expected := 0
		res := maximum(data)
		if res != expected {
			t.Errorf("expected 0 for empty slice, got %d", res)
		}
	})
}

func TestMaxChunks(t *testing.T) {
	t.Run("Normal slice", func(t *testing.T) {
		data := []int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100, 150, 10, 20, 30, 40, 50}
		expected := 150
		res := maxChunks(data)
		if res != expected {
			t.Errorf("expected maximum to be %d, got %d", expected, res)
		}
	})

	t.Run("Slice size less than CHUNKS count", func(t *testing.T) {
		data := []int{5, 12, 3}
		expected := 12
		res := maxChunks(data)
		if res != expected {
			t.Errorf("expected maximum to be %d, got %d", expected, res)
		}
	})

	t.Run("Empty slice", func(t *testing.T) {
		var data []int
		expected := 0
		res := maxChunks(data)
		if res != expected {
			t.Errorf("expected 0 for empty slice, got %d", res)
		}
	})
}
