package p0001containerwithmostwater

import "testing"

func TestMaxArea(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{"Standard Case", []int{1, 8, 6, 2, 5, 4, 8, 3, 7}, 49},
	}

	for _, tt := range tests {
		// Use t.Run to isolate each test case
		t.Run(tt.name, func(t *testing.T) {
			got := MaxArea(tt.input)
			if got != tt.expected {
				t.Errorf("MaxArea(%v) = %d; wanted %d", tt.input, got, tt.expected)
			}
		})
	}
}
