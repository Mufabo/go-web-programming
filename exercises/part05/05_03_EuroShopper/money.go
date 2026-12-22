package main

import (
	"fmt"
)

// Cents is an amount of money in cents. Money is never stored in a
// floating-point number, because floats cannot represent most decimal
// fractions exactly: in float64, 0.1 + 0.2 is not 0.3.
type Cents int64

// String formats the amount with two decimals, for example 12.30.
// Templates call it automatically when they print a Cents value.
func (c Cents) String() string {
	sign := ""
	if c < 0 {
		sign, c = "-", -c
	}
	return fmt.Sprintf("%s%d.%02d", sign, c/100, c%100)
}
