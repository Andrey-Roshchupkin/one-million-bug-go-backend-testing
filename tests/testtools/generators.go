package testtools

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

var (
	randGen  *rand.Rand
	randOnce sync.Once
)

// initRand initializes the random number generator with a time-based seed
func initRand() {
	randOnce.Do(func() {
		randGen = rand.New(rand.NewSource(time.Now().UnixNano()))
	})
}

// GenerateUniqueCardNumber generates a unique card number for testing
// Uses timestamp and random number to ensure uniqueness
func GenerateUniqueCardNumber() string {
	initRand()

	// Use full UnixNano timestamp + random number to ensure uniqueness
	// Format: 16 digits (standard card number length)
	timestamp := time.Now().UnixNano()
	random := randGen.Int63n(1000000) // 0-999999 for more randomness
	// Combine timestamp and random, take last 16 digits
	uniqueID := timestamp + random
	// Format as 16-digit card number
	return fmt.Sprintf("%016d", uniqueID%10000000000000000)
}

// GenerateUniqueCardNumberWithPrefix generates a unique card number with a specific prefix
// Useful for testing different card number patterns
func GenerateUniqueCardNumberWithPrefix(prefix string) string {
	// Ensure prefix doesn't exceed 15 characters (we need at least 1 digit for uniqueness)
	if len(prefix) >= 16 {
		return prefix[:16]
	}

	initRand()

	timestamp := time.Now().UnixNano()
	random := randGen.Int63n(1000000)
	uniqueID := timestamp + random

	// Calculate how many digits we need to fill
	remainingDigits := 16 - len(prefix)
	if remainingDigits <= 0 {
		return prefix[:16]
	}

	// Format the unique part to fill remaining digits
	uniquePart := fmt.Sprintf("%0*d", remainingDigits, uniqueID%int64(pow10(remainingDigits)))

	return prefix + uniquePart
}

// pow10 calculates 10^n for small n values
func pow10(n int) int64 {
	result := int64(1)
	for i := 0; i < n; i++ {
		result *= 10
	}
	return result
}
