package main

import "testing"

func TestAdd(t *testing.T) {
	tests := []struct {
		name     string
		a, b     int
		expected int
	}{
		{
			name:     "one plus one",
			a:        1,
			b:        1,
			expected: 2,
		},
		{
			name:     "zero plus zero",
			a:        0,
			b:        0,
			expected: 0,
		},
		{
			name:     "negative plus positive",
			a:        -5,
			b:        5,
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Add(tt.a, tt.b)
			if got != tt.expected {
				t.Errorf("Add(%d, %d) = %d; want %d", tt.a, tt.b, got, tt.expected)
			}
		})
	}
}
