package testinfra

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// getTestSchema returns the schema used in tests
// Uses the same constant as initializeSchema() to ensure consistency
func getTestSchema() string {
	return testDatabaseSchema
}

// getServerSchema reads the schema from server-fixed/internal/database/database.go
func getServerSchema() (string, error) {
	// Try multiple paths to find server schema file
	possiblePaths := []string{
		filepath.Join("..", "server-fixed", "internal", "database", "database.go"),   // From tests/ directory
		filepath.Join("server-fixed", "internal", "database", "database.go"),         // From workspace root
		filepath.Join("/app", "server-fixed", "internal", "database", "database.go"), // In Docker container
	}

	var serverSchemaPath string
	var found bool
	for _, path := range possiblePaths {
		if _, err := os.Stat(path); err == nil {
			serverSchemaPath = path
			found = true
			break
		}
	}

	if !found {
		return "", fmt.Errorf("server schema file not found. Tried paths: %v", possiblePaths)
	}

	content, err := os.ReadFile(serverSchemaPath)
	if err != nil {
		return "", fmt.Errorf("failed to read server schema file %s: %w", serverSchemaPath, err)
	}

	// Extract schema from GetSchema() function using multiline pattern
	// Pattern: func GetSchema() string { ... return `...` }
	re := regexp.MustCompile(`func GetSchema\(\) string\s*\{[\s\S]*?return\s+\` + "`" + `([\s\S]*?)` + "`" + `\s*\}`)
	matches := re.FindStringSubmatch(string(content))
	if len(matches) < 2 {
		return "", fmt.Errorf("failed to extract schema from GetSchema() function in %s. Make sure GetSchema() function exists and returns a backtick string", serverSchemaPath)
	}

	schema := matches[1]
	schema = strings.TrimSpace(schema)

	return schema, nil
}

// normalizeSchema normalizes schema string for comparison (removes extra whitespace, normalizes quotes, etc.)
func normalizeSchema(schema string) string {
	// Remove leading/trailing whitespace
	schema = strings.TrimSpace(schema)

	// Normalize whitespace: replace multiple spaces/tabs/newlines with single space
	schema = regexp.MustCompile(`\s+`).ReplaceAllString(schema, " ")

	// Remove spaces around parentheses and commas
	schema = regexp.MustCompile(`\s*\(\s*`).ReplaceAllString(schema, "(")
	schema = regexp.MustCompile(`\s*\)\s*`).ReplaceAllString(schema, ")")
	schema = regexp.MustCompile(`\s*,\s*`).ReplaceAllString(schema, ",")

	return schema
}

// VerifySchemaSync checks that test schema matches server schema
// This should be called before running tests to catch schema drift
// Returns an error if schemas don't match, with detailed instructions on how to fix
func VerifySchemaSync() error {
	testSchema := getTestSchema()
	serverSchema, err := getServerSchema()
	if err != nil {
		// If we can't read server schema, warn but don't fail (might be in different environment)
		// This allows tests to run even if server code is not available
		return fmt.Errorf("⚠️  WARNING: Could not verify schema sync: %v\n"+
			"Please manually ensure test schema matches server-fixed/internal/database/database.go:GetSchema()\n"+
			"Test schema location: tests/testinfra/containers.go:testDatabaseSchema", err)
	}

	// Normalize both schemas for comparison
	testSchemaNorm := normalizeSchema(testSchema)
	serverSchemaNorm := normalizeSchema(serverSchema)

	if testSchemaNorm != serverSchemaNorm {
		// Find the first difference to help with debugging
		diffPos := findFirstDifference(testSchemaNorm, serverSchemaNorm)
		contextStart := max(0, diffPos-50)
		contextEnd := min(len(testSchemaNorm), diffPos+50)
		contextEndServer := min(len(serverSchemaNorm), diffPos+50)

		return fmt.Errorf(
			"\n"+
				"━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n"+
				"❌ SCHEMA MISMATCH DETECTED!\n"+
				"━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n\n"+
				"The database schema in tests does NOT match the server schema.\n"+
				"This will cause test failures and database inconsistencies.\n\n"+
				"📍 Locations:\n"+
				"   Server: server-fixed/internal/database/database.go:GetSchema()\n"+
				"   Tests:  tests/testinfra/containers.go:testDatabaseSchema\n\n"+
				"🔧 How to fix:\n"+
				"   1. Open server-fixed/internal/database/database.go\n"+
				"   2. Copy the entire schema string from GetSchema() function\n"+
				"   3. Update the testDatabaseSchema constant in tests/testinfra/containers.go\n"+
				"   4. Re-run tests to verify the fix\n\n"+
				"🔍 First difference found at position ~%d:\n"+
				"   Test schema context:  ...%s...\n"+
				"   Server schema context: ...%s...\n\n"+
				"📋 Full schemas (first 300 chars):\n"+
				"   Test:   %s\n"+
				"   Server: %s\n"+
				"━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n",
			diffPos,
			testSchemaNorm[contextStart:contextEnd],
			serverSchemaNorm[contextStart:contextEndServer],
			testSchemaNorm[:min(300, len(testSchemaNorm))],
			serverSchemaNorm[:min(300, len(serverSchemaNorm))])
	}

	return nil
}

// findFirstDifference finds the first position where two strings differ
func findFirstDifference(s1, s2 string) int {
	minLen := len(s1)
	if len(s2) < minLen {
		minLen = len(s2)
	}
	for i := 0; i < minLen; i++ {
		if s1[i] != s2[i] {
			return i
		}
	}
	// If one string is longer, the difference is at the end
	return minLen
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
