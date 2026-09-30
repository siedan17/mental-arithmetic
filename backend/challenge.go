package main

import (
	"math"
	"math/rand/v2"
)

// Operation symbols, as shown in the UI.
const (
	Add = "+"
	Sub = "-"
	Mul = "*"
	Div = ":"
)

var operations = []string{Add, Sub, Mul, Div}

// MaxNumber is the largest operand; operands are drawn from 1 to MaxNumber.
const MaxNumber = 100

// Tolerance: an answer within 5 % of the exact result counts as correct,
// so divisions like 83 : 7 can be answered with a good estimate.
const Tolerance = 0.05

// Challenge is one calculation, e.g. 12 * 7.
type Challenge struct {
	A  int    `json:"a"`
	B  int    `json:"b"`
	Op string `json:"op"`
}

// NewChallenge picks two numbers from 1 to MaxNumber and one of the four operations,
// each with the same chance.
func NewChallenge() Challenge {
	return Challenge{
		A:  rand.IntN(MaxNumber) + 1,
		B:  rand.IntN(MaxNumber) + 1,
		Op: operations[rand.IntN(len(operations))],
	}
}

// Result returns the exact result. ok is false for an unknown operation or a division by zero.
func (c Challenge) Result() (result float64, ok bool) {
	a, b := float64(c.A), float64(c.B)
	switch c.Op {
	case Add:
		return a + b, true
	case Sub:
		return a - b, true
	case Mul:
		return a * b, true
	case Div:
		if b == 0 {
			return 0, false
		}
		return a / b, true
	}
	return 0, false
}

// IsCorrect reports whether answer is within Tolerance of result. The bound is
// inclusive, so an exact answer is always correct, also when the result is 0.
func IsCorrect(result, answer float64) bool {
	return math.Abs(answer-result) <= Tolerance*math.Abs(result)
}
