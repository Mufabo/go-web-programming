package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Cents is an amount of money in cents. Money is never stored in a
// floating-point number, because floats cannot represent most decimal
// fractions exactly: in float64, 0.1 + 0.2 is not 0.3.
type Cents int64

// maxCents is the largest amount, and the largest balance, that the bank
// accepts: one trillion in whole units of money, which is 100 trillion
// cents (100_000_000_000_000). Without a limit, a large enough amount would
// overflow int64 -- in Go, 100 times a huge positive number can come out
// negative -- and SQLite would turn a balance that overflows into a
// floating-point number. With amounts and balances both at most maxCents,
// no sum or product in the program comes near the limits of int64. The
// CHECK on account.balance (balanceCheck in db.go) uses the same number.
const maxCents Cents = 1_000_000_000_000_00

// String formats the amount with two decimals, for example 12.30.
// Templates call it automatically when they print a Cents value.
func (c Cents) String() string {
	sign := ""
	if c < 0 {
		sign, c = "-", -c
	}
	return fmt.Sprintf("%s%d.%02d", sign, c/100, c%100)
}

// parseCents parses an amount such as "12", "12.3" or "12.30".
func parseCents(s string) (Cents, error) {
	whole, fraction, _ := strings.Cut(strings.TrimSpace(s), ".")
	if len(fraction) > 2 {
		return 0, errors.New("at most two decimals")
	}
	units, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return 0, err
	}
	cents := int64(0)
	if fraction != "" {
		if cents, err = strconv.ParseInt((fraction + "0")[:2], 10, 64); err != nil || cents < 0 {
			return 0, errors.New("invalid decimals")
		}
	}
	if units < 0 || strings.HasPrefix(whole, "-") {
		return 0, errors.New("the amount must not be negative")
	}
	// Compare before multiplying: once units*100 has overflowed, it is
	// too late to notice.
	if units > int64(maxCents/100) {
		return 0, errors.New("the amount is too large")
	}
	amount := Cents(units*100 + cents)
	if amount > maxCents {
		return 0, errors.New("the amount is too large")
	}
	return amount, nil
}
