package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	t.Run("zero size", func(t *testing.T) {
		got := generateRandomElements(0)
		if got == nil {
			t.Fatal("expected non-nil empty slice")
		}
		if len(got) != 0 {
			t.Fatalf("len = %d, want 0", len(got))
		}
	})

	t.Run("negative size", func(t *testing.T) {
		got := generateRandomElements(-1)
		if len(got) != 0 {
			t.Fatalf("len = %d, want 0", len(got))
		}
	})

	t.Run("positive size", func(t *testing.T) {
		const n = 100
		got := generateRandomElements(n)
		if len(got) != n {
			t.Fatalf("len = %d, want %d", len(got), n)
		}
		for i, v := range got {
			if v <= 0 {
				t.Fatalf("element %d = %d, want positive", i, v)
			}
		}
	})
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "empty slice", data: []int{}, want: 0},
		{name: "nil slice", data: nil, want: 0},
		{name: "single element", data: []int{42}, want: 42},
		{name: "multiple elements", data: []int{1, 5, 3, 9, 2}, want: 9},
		{name: "all equal", data: []int{7, 7, 7}, want: 7},
		{name: "max at start", data: []int{10, 1, 2}, want: 10},
		{name: "max at end", data: []int{1, 2, 10}, want: 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Fatalf("maximum() = %d, want %d", got, tt.want)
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
		{name: "empty slice", data: []int{}, want: 0},
		{name: "single element", data: []int{99}, want: 99},
		{name: "fewer than chunks", data: []int{3, 1, 4}, want: 4},
		{name: "multiple elements", data: []int{1, 5, 3, 9, 2, 8, 7, 6, 4}, want: 9},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxChunks(tt.data); got != tt.want {
				t.Fatalf("maxChunks() = %d, want %d", got, tt.want)
			}
		})
	}

	t.Run("matches sequential maximum", func(t *testing.T) {
		data := generateRandomElements(10_000)
		if got, want := maxChunks(data), maximum(data); got != want {
			t.Fatalf("maxChunks() = %d, maximum() = %d", got, want)
		}
	})
}
