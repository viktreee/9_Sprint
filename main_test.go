package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{"negative size", -1, 0},
		{"zero size", 0, 0},
		{"one element", 1, 1},
		{"multiple elements", 100, 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := generateRandomElements(tt.size)
			if len(data) != tt.want {
				t.Fatalf("len = %d, want %d", len(data), tt.want)
			}
			for i, value := range data {
				if value <= 0 {
					t.Errorf("data[%d] = %d, want a positive integer", i, value)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	testMaximum(t, maximum)
}

func TestMaxChunks(t *testing.T) {
	testMaximum(t, maxChunks)

	// Move the maximum through every chunk, including the remainder.
	data := make([]int, 2*CHUNKS+3)
	for i := range data {
		data[i] = 1
		if got := maxChunks(data); got != 1 {
			t.Errorf("maximum at index %d: got %d, want 1", i, got)
		}
		data[i] = 0
	}
}

func testMaximum(t *testing.T, findMax func([]int) int) {
	t.Helper()
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"nil", nil, 0},
		{"empty", []int{}, 0},
		{"single", []int{7}, 7},
		{"first is largest", []int{9, 5, 1}, 9},
		{"last is largest", []int{1, 5, 9}, 9},
		{"equal elements", []int{3, 3, 3}, 3},
		{"negative elements", []int{-8, -4, -9}, -4},
		{"eight elements", []int{1, 2, 7, 4, 3, 2, 7, 5}, 7},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := findMax(tt.data); got != tt.want {
				t.Errorf("maximum of %v = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}
