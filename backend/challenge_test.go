package main

import "testing"

func TestNewChallenge(t *testing.T) {
	seen := map[string]bool{}
	for range 1000 {
		c := NewChallenge()
		if c.A < 1 || c.A > MaxNumber || c.B < 1 || c.B > MaxNumber {
			t.Fatalf("operand out of range: %+v", c)
		}
		if _, ok := c.Result(); !ok {
			t.Fatalf("challenge without result: %+v", c)
		}
		seen[c.Op] = true
	}
	if len(seen) != len(operations) {
		t.Errorf("not all operations drawn: %v", seen)
	}
}

func TestResult(t *testing.T) {
	tests := []struct {
		c    Challenge
		want float64
		ok   bool
	}{
		{Challenge{12, 7, Add}, 19, true},
		{Challenge{12, 70, Sub}, -58, true},
		{Challenge{12, 7, Mul}, 84, true},
		{Challenge{84, 8, Div}, 10.5, true},
		{Challenge{1, 0, Div}, 0, false},
		{Challenge{1, 2, "^"}, 0, false},
	}
	for _, tt := range tests {
		got, ok := tt.c.Result()
		if got != tt.want || ok != tt.ok {
			t.Errorf("%+v.Result() = %v, %v; want %v, %v", tt.c, got, ok, tt.want, tt.ok)
		}
	}
}

func TestIsCorrect(t *testing.T) {
	tests := []struct {
		result, answer float64
		want           bool
	}{
		{84, 84, true},
		{84, 80, true},   // 4.8 % off
		{84, 79, false},  // 6 % off
		{-58, -56, true}, // negative results work the same way
		{-58, 58, false},
		{0, 0, true}, // was never correct with the strict bound in the prototype
		{0, 1, false},
		{11.857, 11.9, true},
	}
	for _, tt := range tests {
		if got := IsCorrect(tt.result, tt.answer); got != tt.want {
			t.Errorf("IsCorrect(%v, %v) = %v; want %v", tt.result, tt.answer, got, tt.want)
		}
	}
}
