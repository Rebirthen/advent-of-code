package main

import "testing"

func TestCalculate(t *testing.T) {
	tests := []struct {
		name     string
		program  string
		expected int

	}{
		{name: "obbvb", program: "obbvb", expected: 16},
		{name: "roygbv", program: "roygbv", expected: 11},
		{name: "vbgyor", program: "vbgyor", expected: 30},
		{name: "vvvvvv", program: "vvvvvv", expected: 35},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual := calculate(test.program)
			if actual != test.expected {
				t.Fatalf("calculate(%q) = %d, want %d", test.program, actual, test.expected)
			}
		})
	}
}

func TestCalculate2(t *testing.T) {
	tests := []struct {
		name     string
		program  string
		expected int

	}{
		{name: "vrvbvg", program: "vrvbvg", expected: 33},
		{name: "groovyyoyo", program: "groovyyoyo", expected: 55},
		{name: "roygbvroygbvroygbv", program: "roygbvroygbvroygbv", expected: 103},

	}
	
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual := calculate2(test.program)
			if actual != test.expected {
				t.Fatalf("calculate2(%q) = %d, want %d", test.program, actual, test.expected)
			}
		})
	}
}
