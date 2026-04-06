package utils

import "testing"

func TestCountBytes(t *testing.T) {
    tests := []struct {
        input    string
        expected int
    }{
        {"", 0},
        {"abc", 3},
        {"Привет", 12},
        {"Hello 👋", 10},
    }

    for _, test := range tests {
        got := CountBytes(test.input)
        if got != test.expected {
            t.Errorf("CountBytes(%q) = %d, want %d", test.input, got, test.expected)
        }
    }
}
