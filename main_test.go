package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		wantLen  int
		positive bool // требовать ли положительные числа
	}{
		{
			name:     "zero size",
			size:     0,
			wantLen:  0,
			positive: false,
		},
		{
			name:     "negative size",
			size:     -5,
			wantLen:  0,
			positive: false,
		},
		{
			name:     "size 5",
			size:     5,
			wantLen:  5,
			positive: true,
		},
		{
			name:     "large size",
			size:     1000,
			wantLen:  1000,
			positive: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			if len(got) != tt.wantLen {
				t.Errorf("expected length %d, got %d", tt.wantLen, len(got))
			}
			if tt.positive {
				for i, v := range got {
					if v < 0 {
						t.Errorf("expected positive numbers, got negative at index %d: %d", i, v)
					}
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "empty slice",
			data: []int{},
			want: 0,
		},
		{
			name: "single element",
			data: []int{42},
			want: 42,
		},
		{
			name: "two elements, max last",
			data: []int{1, 5},
			want: 5,
		},
		{
			name: "two elements, max first",
			data: []int{10, 3},
			want: 10,
		},
		{
			name: "multiple elements",
			data: []int{3, 1, 4, 1, 5, 9, 2},
			want: 9,
		},
		{
			name: "all equal",
			data: []int{7, 7, 7},
			want: 7,
		},
		{
			name: "with zeros",
			data: []int{0, 0, 5, 0},
			want: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("maximum() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "empty slice",
			data: []int{},
			want: 0,
		},
		{
			name: "single element",
			data: []int{42},
			want: 42,
		},
		{
			name: "small slice (less than 8)",
			data: []int{10, 20, 30},
			want: 30,
		},
		{
			name: "normal slice, 8+ elements",
			data: []int{1, 3, 5, 9, 2, 8, 7, 6, 4},
			want: 9,
		},
		{
			name: "all equal",
			data: []int{5, 5, 5, 5, 5, 5, 5, 5},
			want: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxChunks(tt.data); got != tt.want {
				t.Errorf("maxChunks() = %d, want %d", got, tt.want)
			}
		})
	}
}
