package model

import (
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
)

// Money represents money amount in cents
// 1 dollar = 100 cents
// Example: 100.50 dollars = 10050 cents
type Money int64

// NewMoney creates Money from dollars and cents
func NewMoney(dollars int64, cents int64) Money {
	if cents < 0 || cents >= 100 {
		panic(fmt.Sprintf("cents must be between 0 and 99, got %d", cents))
	}
	return Money(dollars*100 + cents)
}

// NewMoneyFromString creates Money from decimal string (e.g., "123.45")
// Uses math/big for precise conversion to integer cents
func NewMoneyFromString(s string, decimals int) (Money, error) {
	s = strings.TrimSpace(s)

	// Create big.Rat from string (strict conversion)
	r := new(big.Rat)
	if _, ok := r.SetString(s); !ok {
		return 0, fmt.Errorf("invalid decimal string: %s", s)
	}

	// Multiply by 10^decimals
	mult := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	r.Mul(r, new(big.Rat).SetInt(mult))

	// Convert to integer (will be exact if string is correct)
	result := new(big.Int)
	result.Div(r.Num(), r.Denom())

	// Check if result fits in int64
	if !result.IsInt64() {
		return 0, fmt.Errorf("value too large for int64: %s", s)
	}

	return Money(result.Int64()), nil
}

// ToDecimalString converts Money to decimal string (e.g., "123.45")
// Uses math/big for precise conversion to decimal string
func (m Money) ToDecimalString(decimals int) string {
	minor := big.NewInt(int64(m))

	// numerator = minor
	// denominator = 10^decimals
	den := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	r := new(big.Rat).SetFrac(minor, den)

	return r.FloatString(decimals) // output with fixed number of decimal places
}

// Dollars returns dollars part
func (m Money) Dollars() int64 {
	return int64(m) / 100
}

// Cents returns cents part (0-99)
func (m Money) Cents() int64 {
	c := int64(m) % 100
	if c < 0 {
		c += 100
	}
	return c
}

// String returns formatted string (e.g., "100.50")
func (m Money) String() string {
	return fmt.Sprintf("%d.%02d", m.Dollars(), m.Cents())
}

// Add adds two Money amounts
func (m Money) Add(other Money) Money {
	return m + other
}

// Sub subtracts two Money amounts
func (m Money) Sub(other Money) Money {
	return m - other
}

// Mul multiplies Money by integer factor
func (m Money) Mul(factor int64) Money {
	return m * Money(factor)
}

// Negate returns negative Money amount
func (m Money) Negate() Money {
	return -m
}

// IsPositive checks if amount is positive
func (m Money) IsPositive() bool {
	return m > 0
}

// IsZero checks if amount is zero
func (m Money) IsZero() bool {
	return m == 0
}

// IsNegative checks if amount is negative
func (m Money) IsNegative() bool {
	return m < 0
}

// Compare compares two Money amounts
// Returns: -1 if m < other, 0 if m == other, 1 if m > other
func (m Money) Compare(other Money) int {
	if m < other {
		return -1
	}
	if m > other {
		return 1
	}
	return 0
}

// MarshalJSON converts Money to decimal string for JSON
// Example: Money(12345) -> "123.45"
func (m Money) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.ToDecimalString(2))
}

// UnmarshalJSON converts decimal string from JSON to Money
// Example: "123.45" -> Money(12345)
func (m *Money) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	money, err := NewMoneyFromString(s, 2)
	if err != nil {
		return fmt.Errorf("failed to parse money string %s: %w", s, err)
	}

	*m = money
	return nil
}

// Value implements driver.Valuer for database
func (m Money) Value() (interface{}, error) {
	// Store directly as BIGINT (cents) in database
	return int64(m), nil
}

// Scan implements sql.Scanner for database
// PostgreSQL BIGINT is returned as int64 or []uint8 (string representation)
// All values are stored as cents (int64)
func (m *Money) Scan(value interface{}) error {
	if value == nil {
		*m = 0
		return nil
	}

	switch v := value.(type) {
	case int64:
		*m = Money(v) // Direct assignment - stored as cents
		return nil
	case int32:
		*m = Money(int64(v))
		return nil
	case int:
		*m = Money(int64(v))
		return nil
	case []uint8:
		// PostgreSQL may return BIGINT as []uint8 (string representation of integer)
		// Parse as int64 (cents)
		var i int64
		if _, err := fmt.Sscanf(string(v), "%d", &i); err != nil {
			return fmt.Errorf("cannot scan []uint8 %v into Money (expected int64 string): %w", string(v), err)
		}
		*m = Money(i)
		return nil
	case string:
		// PostgreSQL may return BIGINT as string
		// Parse as int64 (cents)
		var i int64
		if _, err := fmt.Sscanf(v, "%d", &i); err != nil {
			return fmt.Errorf("cannot scan string %s into Money (expected int64 string): %w", v, err)
		}
		*m = Money(i)
		return nil
	default:
		return fmt.Errorf("cannot scan %T into Money (expected int64 or string representation of int64)", value)
	}
}
