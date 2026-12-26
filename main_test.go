package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{
			name: "positive size",
			size: 10,
		},
		{
			name: "zero size",
			size: 0,
		},
		{
			name: "negative size",
			size: -5,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := generateRandomElements(test.size)

			expectedSize := test.size
			if expectedSize < 0 {
				expectedSize = 0
			}

			if len(result) != expectedSize {
				t.Fatalf("expected length %d, got %d", expectedSize, len(result))
			}

			for _, value := range result {
				if value < 1 || value > 100 {
					t.Errorf("value %d is out of range", value)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{
			name:     "empty slice",
			data:     []int{},
			expected: 0,
		},
		{
			name:     "one element",
			data:     []int{5},
			expected: 5,
		},
		{
			name:     "multiple elements",
			data:     []int{1, 5, 3, 9, 2},
			expected: 9,
		},
		{
			name:     "maximum at the beginning",
			data:     []int{10, 5, 3, 2},
			expected: 10,
		},
		{
			name:     "maximum at the end",
			data:     []int{1, 2, 3, 10},
			expected: 10,
		},
		{
			name:     "equal elements",
			data:     []int{7, 7, 7},
			expected: 7,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := maximum(test.data)

			if result != test.expected {
				t.Errorf("expected %d, got %d", test.expected, result)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{
			name:     "empty slice",
			data:     []int{},
			expected: 0,
		},
		{
			name:     "one element",
			data:     []int{5},
			expected: 5,
		},
		{
			name:     "less than eight elements",
			data:     []int{1, 9, 3, 4},
			expected: 9,
		},
		{
			name:     "eight elements",
			data:     []int{1, 2, 3, 4, 5, 6, 7, 10},
			expected: 10,
		},
		{
			name:     "more than eight elements",
			data:     []int{1, 2, 3, 4, 5, 6, 7, 8, 15, 10},
			expected: 15,
		},
		{
			name:     "maximum in remainder",
			data:     []int{1, 2, 3, 4, 5, 6, 7, 8, 100},
			expected: 100,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := maxChunks(test.data)

			if result != test.expected {
				t.Errorf("expected %d, got %d", test.expected, result)
			}
		})
	}
}
