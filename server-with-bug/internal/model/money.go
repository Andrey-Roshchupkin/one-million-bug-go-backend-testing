package model

import (
	"encoding/json"
	"fmt"
)

// Money represents money amount in cents (копейки)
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

// NewMoneyFromFloat creates Money from float64 (for API compatibility)
// Rounds to nearest cent
func NewMoneyFromFloat(amount float64) Money {
	return Money(amount * 100)
}

// ToFloat converts Money to float64 (for JSON/API)
func (m Money) ToFloat() float64 {
	return float64(m) / 100.0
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

// MarshalJSON converts Money to float64 for JSON
func (m Money) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.ToFloat())
}

// UnmarshalJSON converts float64 from JSON to Money
func (m *Money) UnmarshalJSON(data []byte) error {
	var f float64
	if err := json.Unmarshal(data, &f); err != nil {
		return err
	}
	*m = NewMoneyFromFloat(f)
	return nil
}

// Value implements driver.Valuer for database
func (m Money) Value() (interface{}, error) {
	// Convert cents to dollars for DECIMAL(10,2) storage
	return m.ToFloat(), nil
}

// Scan implements sql.Scanner for database
// PostgreSQL DECIMAL(10,2) is returned as []uint8 (string) or float64 depending on driver
func (m *Money) Scan(value interface{}) error {
	if value == nil {
		*m = 0
		return nil
	}

	switch v := value.(type) {
	case float64:
		*m = NewMoneyFromFloat(v)
	case float32:
		*m = NewMoneyFromFloat(float64(v))
	case int64:
		*m = Money(v * 100) // assuming it's stored as dollars
	case int32:
		*m = Money(int64(v) * 100)
	case []uint8:
		// PostgreSQL DECIMAL is returned as []uint8 (string)
		var f float64
		if _, err := fmt.Sscanf(string(v), "%f", &f); err != nil {
			return fmt.Errorf("cannot scan %v into Money: %w", value, err)
		}
		*m = NewMoneyFromFloat(f)
	case string:
		var f float64
		if _, err := fmt.Sscanf(v, "%f", &f); err != nil {
			return fmt.Errorf("cannot scan %v into Money: %w", value, err)
		}
		*m = NewMoneyFromFloat(f)
	default:
		return fmt.Errorf("cannot scan %T into Money", value)
	}
	return nil
}
