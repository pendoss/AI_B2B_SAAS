// Package calc implements the basic arithmetic for the starter service.
// Replace it with your real domain logic.
package calc

import "errors"

var (
	ErrDivByZero = errors.New("division by zero")
	ErrUnknownOp = errors.New("unknown op (want: add|sub|mul|div)")
)

// Eval applies op to a and b.
func Eval(op string, a, b float64) (float64, error) {
	switch op {
	case "add":
		return a + b, nil
	case "sub":
		return a - b, nil
	case "mul":
		return a * b, nil
	case "div":
		if b == 0 {
			return 0, ErrDivByZero
		}
		return a / b, nil
	default:
		return 0, ErrUnknownOp
	}
}
