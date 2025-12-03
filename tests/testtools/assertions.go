package testtools

import (
	"database/sql"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/go-openapi/runtime"

	"bank-bug-server-tests/client/apiclient/accounts"
	"bank-bug-server-tests/client/apiclient/health"
	"bank-bug-server-tests/client/apiclient/transactions"
	"bank-bug-server-tests/client/apiclient/users"
	"bank-bug-server-tests/client/models"
)

// getStatusCodeFromError extracts HTTP status code from error
// Works with *runtime.APIError and go-swagger response types (PostAccountsBadRequest, etc.)
func getStatusCodeFromError(err error) (int, bool) {
	if err == nil {
		return 0, false
	}

	// Try runtime.APIError first
	if apiErr, ok := err.(*runtime.APIError); ok {
		return apiErr.Code, true
	}

	// Try to get Code() method using reflection (for go-swagger response types)
	// First try on the error value itself (might be a pointer)
	errValue := reflect.ValueOf(err)
	codeMethod := errValue.MethodByName("Code")
	if !codeMethod.IsValid() && errValue.Kind() == reflect.Ptr {
		// If it's a pointer and method not found, try on the value
		errValue = errValue.Elem()
		codeMethod = errValue.MethodByName("Code")
	}

	if codeMethod.IsValid() && codeMethod.Type().NumIn() == 0 && codeMethod.Type().NumOut() == 1 {
		results := codeMethod.Call(nil)
		if len(results) == 1 {
			if code, ok := results[0].Interface().(int); ok {
				return code, true
			}
		}
	}

	return 0, false
}

// Standard assertion functions using testing.TB interface
// All assertions use standard Go code (if/else with tb.Errorf/tb.Fatalf)
// No magic BDD frameworks - just plain Go

// ExpectNil checks that value is nil
// Handles both typed and untyped nil values correctly
func ExpectNil(tb testing.TB, value interface{}, msg string, args ...interface{}) {
	tb.Helper()
	if value == nil {
		return
	}

	// Check if it's a typed nil (e.g., (*Type)(nil))
	rv := reflect.ValueOf(value)
	if rv.Kind() == reflect.Ptr && rv.IsNil() {
		return
	}
	if rv.Kind() == reflect.Interface && rv.IsNil() {
		return
	}

	formattedMsg := fmt.Sprintf(msg, args...)
	tb.Errorf("expected nil, got %v: %s", value, formattedMsg)
}

// ExpectNotNil checks that value is not nil
func ExpectNotNil(tb testing.TB, value interface{}, msg string, args ...interface{}) {
	tb.Helper()
	if value == nil {
		formattedMsg := fmt.Sprintf(msg, args...)
		tb.Errorf("expected non-nil value, got nil: %s", formattedMsg)
	}
}

// ExpectError checks that error is not nil
func ExpectError(tb testing.TB, err error, msg string, args ...interface{}) {
	tb.Helper()
	if err == nil {
		formattedMsg := fmt.Sprintf(msg, args...)
		tb.Errorf("expected error, got nil: %s", formattedMsg)
	}
}

// ExpectEqual checks that expected equals actual
func ExpectEqual(tb testing.TB, expected, actual interface{}, msg string, args ...interface{}) {
	tb.Helper()
	if !reflect.DeepEqual(expected, actual) {
		formattedMsg := fmt.Sprintf(msg, args...)
		tb.Errorf("expected %v, got %v: %s", expected, actual, formattedMsg)
	}
}

// ExpectNotEqual checks that expected does not equal actual
func ExpectNotEqual(tb testing.TB, expected, actual interface{}, msg string, args ...interface{}) {
	tb.Helper()
	if reflect.DeepEqual(expected, actual) {
		formattedMsg := fmt.Sprintf(msg, args...)
		tb.Errorf("expected values to differ, but both are %v: %s", expected, formattedMsg)
	}
}

// ExpectTrue checks that condition is true
func ExpectTrue(tb testing.TB, condition bool, msg string, args ...interface{}) {
	tb.Helper()
	if !condition {
		formattedMsg := fmt.Sprintf(msg, args...)
		tb.Errorf("expected condition to be true: %s", formattedMsg)
	}
}

// ExpectFalse checks that condition is false
func ExpectFalse(tb testing.TB, condition bool, msg string, args ...interface{}) {
	tb.Helper()
	if condition {
		formattedMsg := fmt.Sprintf(msg, args...)
		tb.Errorf("expected condition to be false: %s", formattedMsg)
	}
}

// ExpectGreaterThan checks that actual > expected
func ExpectGreaterThan(tb testing.TB, actual, expected int64, msg string, args ...interface{}) {
	tb.Helper()
	if actual <= expected {
		formattedMsg := fmt.Sprintf(msg, args...)
		tb.Errorf("expected %d > %d: %s", actual, expected, formattedMsg)
	}
}

// ExpectGreaterThanOrEqual checks that actual >= expected
func ExpectGreaterThanOrEqual(tb testing.TB, actual, expected int64, msg string, args ...interface{}) {
	tb.Helper()
	if actual < expected {
		formattedMsg := fmt.Sprintf(msg, args...)
		tb.Errorf("expected %d >= %d: %s", actual, expected, formattedMsg)
	}
}

// ExpectLessThan checks that actual < expected
func ExpectLessThan(tb testing.TB, actual, expected int64, msg string, args ...interface{}) {
	tb.Helper()
	if actual >= expected {
		formattedMsg := fmt.Sprintf(msg, args...)
		tb.Errorf("expected %d < %d: %s", actual, expected, formattedMsg)
	}
}

// ExpectLessThanOrEqual checks that actual <= expected
func ExpectLessThanOrEqual(tb testing.TB, actual, expected int64, msg string, args ...interface{}) {
	tb.Helper()
	if actual > expected {
		formattedMsg := fmt.Sprintf(msg, args...)
		tb.Errorf("expected %d <= %d: %s", actual, expected, formattedMsg)
	}
}

// ExpectAPIError checks that an error has the expected status code
// Works with both *runtime.APIError and go-swagger response types (PostAccountsBadRequest, etc.)
func ExpectAPIError(tb testing.TB, err error, expectedCode int, msg string, args ...interface{}) {
	tb.Helper()
	if err == nil {
		formattedMsg := fmt.Sprintf(msg, args...)
		tb.Errorf("expected error with status code %d, got nil: %s", expectedCode, formattedMsg)
		return
	}

	actualCode, ok := getStatusCodeFromError(err)
	if !ok {
		formattedMsg := fmt.Sprintf(msg, args...)
		tb.Errorf("expected error with Code() method (APIError or go-swagger response), got %T: %s", err, formattedMsg)
		return
	}

	if actualCode != expectedCode {
		formattedMsg := fmt.Sprintf(msg, args...)
		tb.Errorf("expected status code %d, got %d: %s", expectedCode, actualCode, formattedMsg)
	}
}

// ExpectAPIErrorRange checks that an error has status code in the expected range
// Works with both *runtime.APIError and go-swagger response types (PostAccountsBadRequest, etc.)
func ExpectAPIErrorRange(tb testing.TB, err error, minCode int, maxCode int, msg string, args ...interface{}) {
	tb.Helper()
	if err == nil {
		formattedMsg := fmt.Sprintf(msg, args...)
		tb.Errorf("expected error with status code in range [%d, %d), got nil: %s", minCode, maxCode, formattedMsg)
		return
	}

	actualCode, ok := getStatusCodeFromError(err)
	if !ok {
		formattedMsg := fmt.Sprintf(msg, args...)
		tb.Errorf("expected error with Code() method (APIError or go-swagger response), got %T: %s", err, formattedMsg)
		return
	}

	if actualCode < minCode {
		formattedMsg := fmt.Sprintf(msg, args...)
		tb.Errorf("expected status code >= %d, got %d: %s", minCode, actualCode, formattedMsg)
	}
	if maxCode > 0 && actualCode >= maxCode {
		formattedMsg := fmt.Sprintf(msg, args...)
		tb.Errorf("expected status code < %d, got %d: %s", maxCode, actualCode, formattedMsg)
	}
}

// convertInterfaceToInt64 converts a PostgreSQL BIGINT value (which may be returned as various types) to int64
// This eliminates code duplication across multiple functions that need to parse balance/amount values
func convertInterfaceToInt64(value interface{}) (int64, error) {
	switch v := value.(type) {
	case int64:
		return v, nil
	case int32:
		return int64(v), nil
	case int:
		return int64(v), nil
	case []uint8:
		// PostgreSQL returns BIGINT as []uint8 (string) in some cases
		var i int64
		if _, err := fmt.Sscanf(string(v), "%d", &i); err != nil {
			return 0, fmt.Errorf("failed to parse value %v as int64: %w", string(v), err)
		}
		return i, nil
	case string:
		// PostgreSQL may return BIGINT as string
		var i int64
		if _, err := fmt.Sscanf(v, "%d", &i); err != nil {
			return 0, fmt.Errorf("failed to parse value %v as int64: %w", v, err)
		}
		return i, nil
	default:
		return 0, fmt.Errorf("unexpected value type %T: %v", value, value)
	}
}

// ParseMoneyFromString parses a decimal string (e.g., "123.45") into Money
func ParseMoneyFromString(s string) (Money, error) {
	return NewMoneyFromString(s, 2)
}

// MustParseMoneyFromString parses a decimal string into Money, panics on error
func MustParseMoneyFromString(s string) Money {
	m, err := NewMoneyFromString(s, 2)
	if err != nil {
		panic(fmt.Sprintf("failed to parse money string %s: %v", s, err))
	}
	return m
}

// AssertHealthResponse validates a health response wrapper
func AssertHealthResponse(tb testing.TB, resp *health.GetHealthOK) {
	tb.Helper()

	if resp == nil {
		tb.Fatal("health response should not be nil")
	}

	if resp.Payload == nil {
		tb.Fatal("health response payload should not be nil")
	}

	AssertHealthPayload(tb, resp.Payload.Status, resp.Payload.Timestamp, int(resp.Payload.Uptime))
}

// AssertHealthPayload validates a health response payload
func AssertHealthPayload(tb testing.TB, status string, timestamp string, uptime int) {
	tb.Helper()

	if status != "ok" {
		tb.Errorf("expected status 'ok', got '%s'", status)
	}

	if timestamp == "" {
		tb.Error("timestamp should not be empty")
	} else {
		// Validate timestamp format (RFC3339)
		_, err := time.Parse(time.RFC3339, timestamp)
		if err != nil {
			tb.Errorf("invalid timestamp format: %v", err)
		}
	}

	if uptime < 0 {
		tb.Errorf("uptime should be non-negative, got %d", uptime)
	}
}

// AssertCreateUserResponse validates a create user response wrapper
func AssertCreateUserResponse(tb testing.TB, resp *users.PostUsersCreated) {
	tb.Helper()

	if resp == nil {
		tb.Fatal("create user response should not be nil")
	}

	if resp.Payload == nil {
		tb.Fatal("create user response payload should not be nil")
	}

	AssertCreateUserPayload(tb, resp.Payload.Message, resp.Payload.UserID)
}

// AssertCreateUserPayload validates a create user response payload
func AssertCreateUserPayload(tb testing.TB, message string, userID int64) {
	tb.Helper()

	if message == "" {
		tb.Error("message should not be empty")
	}

	if userID <= 0 {
		tb.Errorf("userID should be positive, got %d", userID)
	}
}

// GetDBSnapshot captures a snapshot of database state for comparison
func GetDBSnapshot(tb testing.TB, db *sql.DB) map[string]int {
	tb.Helper()

	snapshot := make(map[string]int)

	// Count records in each table
	tables := []string{"users", "accounts", "cards", "transactions"}

	for _, table := range tables {
		var count int
		query := fmt.Sprintf(QueryCountTableRecords, table)
		if err := db.QueryRow(query).Scan(&count); err != nil {
			tb.Fatalf("failed to count records in %s: %v", table, err)
		}
		snapshot[table] = count
	}

	return snapshot
}

// VerifyNoDBChanges compares two snapshots and fails if they differ
func VerifyNoDBChanges(tb testing.TB, initial, final map[string]int) {
	tb.Helper()

	for table, initialCount := range initial {
		finalCount, exists := final[table]
		if !exists {
			tb.Errorf("table %s missing in final snapshot", table)
			continue
		}

		if initialCount != finalCount {
			tb.Errorf("table %s: record count changed from %d to %d (operation should not modify database)",
				table, initialCount, finalCount)
		}
	}
}

// AssertGetUsersResponse validates a get users response wrapper
func AssertGetUsersResponse(tb testing.TB, resp *users.GetUsersOK) {
	tb.Helper()

	if resp == nil {
		tb.Fatal("get users response should not be nil")
	}

	// Payload can be nil for empty array, but we should initialize it as empty slice
	// go-swagger may leave Payload as nil when server returns empty array []
	if resp.Payload == nil {
		resp.Payload = []*models.MainUser{}
	}

	AssertGetUsersPayload(tb, resp.Payload)
}

// AssertGetUsersPayload validates a get users response payload
func AssertGetUsersPayload(tb testing.TB, users []*models.MainUser) {
	tb.Helper()

	if users == nil {
		tb.Error("users list should not be nil")
		return
	}

	// Users list can be empty, but each user should have valid data
	for i, user := range users {
		if user == nil {
			tb.Errorf("user at index %d should not be nil", i)
			continue
		}
		if user.UserID <= 0 {
			tb.Errorf("user at index %d: userID should be positive, got %d", i, user.UserID)
		}
		if user.Username == "" {
			tb.Errorf("user at index %d: username should not be empty", i)
		}
	}
}

// AssertGetUserByIDResponse validates a get user by ID response wrapper
func AssertGetUserByIDResponse(tb testing.TB, resp *users.GetUsersUserIDOK) {
	tb.Helper()

	if resp == nil {
		tb.Fatal("get user by ID response should not be nil")
	}

	if resp.Payload == nil {
		tb.Fatal("get user by ID response payload should not be nil")
	}

	AssertGetUserByIDPayload(tb, resp.Payload)
}

// AssertGetUserByIDPayload validates a get user by ID response payload
func AssertGetUserByIDPayload(tb testing.TB, user *models.MainUserWithAccounts) {
	tb.Helper()

	if user == nil {
		tb.Error("user should not be nil")
		return
	}

	if user.UserID <= 0 {
		tb.Errorf("userID should be positive, got %d", user.UserID)
	}

	if user.Username == "" {
		tb.Error("username should not be empty")
	}

	// Accounts can be nil or empty, but if present, should be valid
	if user.Accounts != nil {
		for i, account := range user.Accounts {
			if account == nil {
				tb.Errorf("account at index %d should not be nil", i)
				continue
			}
			if account.AccountID <= 0 {
				tb.Errorf("account at index %d: accountID should be positive, got %d", i, account.AccountID)
			}
		}
	}
}

// VerifyUserInDB checks that the user exists in the database with correct data
func VerifyUserInDB(tb testing.TB, db *sql.DB, userID int64, expectedUsername string) {
	tb.Helper()

	var dbUsername string
	err := db.QueryRow(QuerySelectUserByID, userID).Scan(&dbUsername)
	if err == sql.ErrNoRows {
		tb.Errorf("user with ID %d was not found in database", userID)
		return
	}
	if err != nil {
		tb.Fatalf("failed to query user: %v", err)
	}

	if dbUsername != expectedUsername {
		tb.Errorf("expected username '%s', got '%s'", expectedUsername, dbUsername)
	}
}

// AssertCreateAccountResponse validates a create account response wrapper
func AssertCreateAccountResponse(tb testing.TB, resp *accounts.PostAccountsCreated) {
	tb.Helper()

	if resp == nil {
		tb.Fatal("create account response should not be nil")
	}

	if resp.Payload == nil {
		tb.Fatal("create account response payload should not be nil")
	}

	AssertCreateAccountPayload(tb, resp.Payload.Message, resp.Payload.AccountID, resp.Payload.CardNumber)
}

// AssertCreateAccountPayload validates a create account response payload
func AssertCreateAccountPayload(tb testing.TB, message string, accountID int64, cardNumber string) {
	tb.Helper()

	if message == "" {
		tb.Error("message should not be empty")
	}

	if accountID <= 0 {
		tb.Errorf("accountID should be positive, got %d", accountID)
	}

	if cardNumber == "" {
		tb.Error("cardNumber should not be empty")
	}
}

// VerifyAccountInDBWithMoney checks that the account exists in the database with correct data using Money type
func VerifyAccountInDBWithMoney(tb testing.TB, db *sql.DB, accountID int64, expectedUserID int64, expectedType string, expectedBalance Money, expectedStatus string) {
	tb.Helper()

	var userID int64
	var accountType string
	var balanceValue interface{} // PostgreSQL may return BIGINT as string
	var status string

	err := db.QueryRow(QuerySelectAccountByID, accountID).Scan(&userID, &accountType, &balanceValue, &status)
	if err == sql.ErrNoRows {
		tb.Errorf("account with ID %d was not found in database", accountID)
		return
	}
	if err != nil {
		tb.Fatalf("failed to query account: %v", err)
	}

	// Convert balance to int64 (cents)
	balanceCents, err := convertInterfaceToInt64(balanceValue)
	if err != nil {
		tb.Fatalf("failed to convert balance value: %v", err)
	}

	if userID != expectedUserID {
		tb.Errorf("expected userID %d, got %d", expectedUserID, userID)
	}

	if accountType != expectedType {
		tb.Errorf("expected accountType '%s', got '%s'", expectedType, accountType)
	}

	// Convert DB int64 (cents) to Money and compare precisely (no tolerance needed)
	actualBalance := Money(balanceCents)
	if actualBalance != expectedBalance {
		tb.Errorf("expected balance %s (%d cents), got %s (%d cents)", expectedBalance, int64(expectedBalance), actualBalance, int64(actualBalance))
	}

	if status != expectedStatus {
		tb.Errorf("expected status '%s', got '%s'", expectedStatus, status)
	}
}

// VerifyCardInDB checks that the card exists in the database with correct data
func VerifyCardInDB(tb testing.TB, db *sql.DB, cardID int64, expectedAccountID int64, expectedCardNumber string, expectedStatus string) {
	tb.Helper()

	var accountID int64
	var cardNumber string
	var status string

	err := db.QueryRow(QuerySelectCardByID, cardID).Scan(&accountID, &cardNumber, &status)
	if err == sql.ErrNoRows {
		tb.Errorf("card with ID %d was not found in database", cardID)
		return
	}
	if err != nil {
		tb.Fatalf("failed to query card: %v", err)
	}

	if accountID != expectedAccountID {
		tb.Errorf("expected accountID %d, got %d", expectedAccountID, accountID)
	}

	if cardNumber != expectedCardNumber {
		tb.Errorf("expected cardNumber '%s', got '%s'", expectedCardNumber, cardNumber)
	}

	if status != expectedStatus {
		tb.Errorf("expected status '%s', got '%s'", expectedStatus, status)
	}
}

// VerifyUserCreation verifies that exactly one user was added to the database
func VerifyUserCreation(tb testing.TB, initial, final map[string]int) {
	tb.Helper()

	initialUsers := initial["users"]
	finalUsers := final["users"]
	if finalUsers != initialUsers+1 {
		tb.Errorf("expected users count to increase by 1 (from %d to %d), but got %d",
			initialUsers, initialUsers+1, finalUsers)
	}

	// Verify other tables were not modified
	otherTables := []string{"accounts", "cards", "transactions"}
	for _, table := range otherTables {
		initialCount := initial[table]
		finalCount := final[table]
		if initialCount != finalCount {
			tb.Errorf("table %s: record count changed from %d to %d (create user should not modify %s)",
				table, initialCount, finalCount, table)
		}
	}
}

// VerifyAccountCreation verifies that exactly one account and one card were added to the database
func VerifyAccountCreation(tb testing.TB, initial, final map[string]int) {
	tb.Helper()

	initialAccounts := initial["accounts"]
	finalAccounts := final["accounts"]
	if finalAccounts != initialAccounts+1 {
		tb.Errorf("expected accounts count to increase by 1 (from %d to %d), but got %d",
			initialAccounts, initialAccounts+1, finalAccounts)
	}

	initialCards := initial["cards"]
	finalCards := final["cards"]
	if finalCards != initialCards+1 {
		tb.Errorf("expected cards count to increase by 1 (from %d to %d), but got %d",
			initialCards, initialCards+1, finalCards)
	}

	// Verify other tables were not modified
	otherTables := []string{"users", "transactions"}
	for _, table := range otherTables {
		initialCount := initial[table]
		finalCount := final[table]
		if initialCount != finalCount {
			tb.Errorf("table %s: record count changed from %d to %d (create account should not modify %s)",
				table, initialCount, finalCount, table)
		}
	}
}

// AssertGetAccountByIDResponse validates a get account by ID response wrapper
func AssertGetAccountByIDResponse(tb testing.TB, resp *accounts.GetAccountsAccountIDOK) {
	tb.Helper()

	if resp == nil {
		tb.Fatal("get account by ID response should not be nil")
	}

	if resp.Payload == nil {
		tb.Fatal("get account by ID response payload should not be nil")
	}

	AssertGetAccountByIDPayload(tb, resp.Payload)
}

// AssertGetAccountByIDPayload validates a get account by ID response payload
func AssertGetAccountByIDPayload(tb testing.TB, account *models.MainAccountWithCards) {
	tb.Helper()

	if account == nil {
		tb.Error("account should not be nil")
		return
	}

	if account.AccountID <= 0 {
		tb.Errorf("accountID should be positive, got %d", account.AccountID)
	}

	if account.UserID <= 0 {
		tb.Errorf("userID should be positive, got %d", account.UserID)
	}

	if account.AccountType != "debit" && account.AccountType != "investment" {
		tb.Errorf("accountType should be 'debit' or 'investment', got '%s'", account.AccountType)
	}

	if account.Status != "active" && account.Status != "blocked" {
		tb.Errorf("status should be 'active' or 'blocked', got '%s'", account.Status)
	}

	// Validate balance is a valid decimal string
	if account.Balance != "" {
		_, err := ParseMoneyFromString(account.Balance)
		if err != nil {
			tb.Errorf("balance should be a valid decimal string, got '%s': %v", account.Balance, err)
		}
	}

	// Cards can be nil or empty, but if present, should be valid
	if account.Cards != nil {
		for i, card := range account.Cards {
			if card == nil {
				tb.Errorf("card at index %d should not be nil", i)
				continue
			}
			if card.CardID <= 0 {
				tb.Errorf("card at index %d: cardID should be positive, got %d", i, card.CardID)
			}
			if card.CardNumber == "" {
				tb.Errorf("card at index %d: cardNumber should not be empty", i)
			}
		}
	}
}

// VerifyAccountWithCardsInDB checks that the account exists in the database with expected number of cards
func VerifyAccountWithCardsInDB(tb testing.TB, db *sql.DB, accountID int64, expectedCardsCount int) {
	tb.Helper()

	var count int
	err := db.QueryRow(QueryCountCardsByAccount, accountID).Scan(&count)
	if err != nil {
		tb.Fatalf("failed to count cards for account %d: %v", accountID, err)
	}

	if count != expectedCardsCount {
		tb.Errorf("expected %d cards for account %d, got %d", expectedCardsCount, accountID, count)
	}
}

// AssertGetAccountByCardNumberResponse validates a get account by card number response wrapper
func AssertGetAccountByCardNumberResponse(tb testing.TB, resp *accounts.GetAccountsCardCardNumberOK) {
	tb.Helper()

	if resp == nil {
		tb.Fatal("get account by card number response should not be nil")
	}

	if resp.Payload == nil {
		tb.Fatal("get account by card number response payload should not be nil")
	}

	// Same validation as AssertGetAccountByIDPayload
	AssertGetAccountByIDPayload(tb, resp.Payload)
}

// AssertTransferResponse validates a transfer response wrapper
func AssertTransferResponse(tb testing.TB, resp *transactions.PostTransactionsTransferOK) {
	tb.Helper()

	if resp == nil {
		tb.Fatal("transfer response should not be nil")
	}

	if resp.Payload == nil {
		tb.Fatal("transfer response payload should not be nil")
	}

	AssertTransferPayload(tb, resp.Payload)
}

// AssertTransferPayload validates a transfer response payload
func AssertTransferPayload(tb testing.TB, response map[string]string) {
	tb.Helper()

	if response == nil {
		tb.Error("transfer response payload should not be nil")
		return
	}

	// Check for common response fields
	if message, ok := response["message"]; ok {
		if message == "" {
			tb.Error("message should not be empty")
		}
	}
}

// VerifyTransferInDBWithMoney checks that the transaction exists in the database with correct data using Money type
func VerifyTransferInDBWithMoney(tb testing.TB, db *sql.DB, sourceAccountID int64, destAccountID int64, amount Money) {
	tb.Helper()

	var transactionID int64
	var srcAccountID int64
	var dstAccountID int64
	var transAmountValue interface{} // PostgreSQL may return BIGINT as string
	var status string

	// Use exact comparison since amount is stored as BIGINT (cents)
	amountCents := int64(amount)
	err := db.QueryRow(QuerySelectTransaction, sourceAccountID, destAccountID, amountCents).Scan(
		&transactionID, &srcAccountID, &dstAccountID, &transAmountValue, &status)
	if err == sql.ErrNoRows {
		tb.Errorf("transaction from account %d to account %d with amount %s (%d cents) was not found in database",
			sourceAccountID, destAccountID, amount, amountCents)
		return
	}
	if err != nil {
		tb.Fatalf("failed to query transaction: %v", err)
	}

	// Convert amount to int64 (cents)
	transAmountCents, err := convertInterfaceToInt64(transAmountValue)
	if err != nil {
		tb.Fatalf("failed to convert transaction amount value: %v", err)
	}

	if srcAccountID != sourceAccountID {
		tb.Errorf("expected source_account_id %d, got %d", sourceAccountID, srcAccountID)
	}

	if dstAccountID != destAccountID {
		tb.Errorf("expected destination_account_id %d, got %d", destAccountID, dstAccountID)
	}

	// Convert DB int64 (cents) to Money and compare precisely (exact match)
	actualAmount := Money(transAmountCents)
	if actualAmount != amount {
		tb.Errorf("expected amount %s (%d cents), got %s (%d cents)", amount, int64(amount), actualAmount, int64(actualAmount))
	}

	if status != "completed" {
		tb.Errorf("expected status 'completed', got '%s'", status)
	}
}

// VerifyAccountBalanceWithMoney checks that the account has the expected balance using Money type
func VerifyAccountBalanceWithMoney(tb testing.TB, db *sql.DB, accountID int64, expectedBalance Money) {
	tb.Helper()

	// PostgreSQL may return BIGINT as string, so we scan into interface{} and parse
	var balanceValue interface{}
	err := db.QueryRow(QuerySelectAccountBalance, accountID).Scan(&balanceValue)
	if err == sql.ErrNoRows {
		tb.Errorf("account with ID %d was not found in database", accountID)
		return
	}
	if err != nil {
		tb.Fatalf("failed to query account balance: %v", err)
	}

	// Convert to int64 (cents)
	balanceCents, err := convertInterfaceToInt64(balanceValue)
	if err != nil {
		tb.Fatalf("failed to convert balance value: %v", err)
	}

	// Convert DB int64 (cents) to Money and compare precisely (exact match)
	actualBalance := Money(balanceCents)
	if actualBalance != expectedBalance {
		tb.Errorf("expected balance %s (%d cents) for account %d, got %s (%d cents)", expectedBalance, int64(expectedBalance), accountID, actualBalance, int64(actualBalance))
	}
}

// VerifyNoNegativeBalances checks that no account has a negative balance (banking invariant)
func VerifyNoNegativeBalances(tb testing.TB, db *sql.DB) {
	tb.Helper()

	var count int
	err := db.QueryRow(QuerySelectNegativeBalances).Scan(&count)
	if err != nil {
		tb.Fatalf("failed to check for negative balances: %v", err)
	}

	if count > 0 {
		tb.Errorf("found %d accounts with negative balance (banking invariant violation)", count)
	}
}

// VerifyBalanceConsistencyWithMoney checks that the total balance is consistent using Money type
func VerifyBalanceConsistencyWithMoney(tb testing.TB, db *sql.DB, initialTotalBalance, finalTotalBalance Money) {
	tb.Helper()

	if initialTotalBalance != finalTotalBalance {
		tb.Errorf("total balance changed from %s (%d cents) to %s (%d cents) (should be consistent for transfers)",
			initialTotalBalance, int64(initialTotalBalance), finalTotalBalance, int64(finalTotalBalance))
	}
}

// GetAccountBalanceMoney retrieves the current balance of an account as Money type
// This is a convenience wrapper around GetAccountBalanceMoneySafe that uses tb.Fatalf on error
// For use in regular tests (not property-based tests)
func GetAccountBalanceMoney(tb testing.TB, db *sql.DB, accountID int64) Money {
	tb.Helper()
	money, err := GetAccountBalanceMoneySafe(db, accountID)
	if err != nil {
		tb.Fatalf("failed to get account balance: %v", err)
	}
	return money
}

// GetTotalBalanceMoney retrieves the sum of all account balances as Money type
// This is a convenience wrapper around GetTotalBalanceMoneySafe that uses tb.Fatalf on error
// For use in regular tests (not property-based tests)
func GetTotalBalanceMoney(tb testing.TB, db *sql.DB) Money {
	tb.Helper()
	money, err := GetTotalBalanceMoneySafe(db)
	if err != nil {
		tb.Fatalf("failed to get total balance: %v", err)
	}
	return money
}

// GetAccountBalanceMoneySafe retrieves the current balance of an account as Money type (safe for use in property tests)
// Returns error instead of using tb.Fatalf, so it can be used inside prop.ForAll
func GetAccountBalanceMoneySafe(db *sql.DB, accountID int64) (Money, error) {
	var balanceValue interface{}
	err := db.QueryRow(QuerySelectAccountBalance, accountID).Scan(&balanceValue)
	if err == sql.ErrNoRows {
		return Money(0), fmt.Errorf("account with ID %d was not found in database", accountID)
	}
	if err != nil {
		return Money(0), fmt.Errorf("failed to query account balance: %w", err)
	}

	// Convert to int64 (cents)
	balanceCents, err := convertInterfaceToInt64(balanceValue)
	if err != nil {
		return Money(0), fmt.Errorf("failed to convert balance value: %w", err)
	}

	return Money(balanceCents), nil
}

// GetTotalBalanceMoneySafe retrieves the sum of all account balances as Money type (safe for use in property tests)
// Returns error instead of using t.Fatalf, so it can be used inside prop.ForAll
func GetTotalBalanceMoneySafe(db *sql.DB) (Money, error) {
	var totalBalanceValue interface{}
	err := db.QueryRow(QuerySelectTotalBalance).Scan(&totalBalanceValue)
	if err != nil {
		return Money(0), fmt.Errorf("failed to query total balance: %w", err)
	}

	if totalBalanceValue == nil {
		return Money(0), nil
	}

	// Convert to int64 (cents)
	totalBalanceCents, err := convertInterfaceToInt64(totalBalanceValue)
	if err != nil {
		return Money(0), fmt.Errorf("failed to convert total balance value: %w", err)
	}

	return Money(totalBalanceCents), nil
}
