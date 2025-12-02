package testtools

import (
	"database/sql"
	"fmt"
	"testing"
	"time"

	"bank-bug-server-tests/client/apiclient/accounts"
	"bank-bug-server-tests/client/apiclient/health"
	"bank-bug-server-tests/client/apiclient/transactions"
	"bank-bug-server-tests/client/apiclient/users"
	"bank-bug-server-tests/client/models"
)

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
func AssertHealthResponse(t *testing.T, resp *health.GetHealthOK) {
	t.Helper()

	if resp == nil {
		t.Fatal("health response should not be nil")
	}

	if resp.Payload == nil {
		t.Fatal("health response payload should not be nil")
	}

	AssertHealthPayload(t, resp.Payload.Status, resp.Payload.Timestamp, int(resp.Payload.Uptime))
}

// AssertHealthPayload validates a health response payload
func AssertHealthPayload(t *testing.T, status string, timestamp string, uptime int) {
	t.Helper()

	if status != "ok" {
		t.Errorf("expected status 'ok', got '%s'", status)
	}

	if timestamp == "" {
		t.Error("timestamp should not be empty")
	} else {
		// Validate timestamp format (RFC3339)
		_, err := time.Parse(time.RFC3339, timestamp)
		if err != nil {
			t.Errorf("invalid timestamp format: %v", err)
		}
	}

	if uptime < 0 {
		t.Errorf("uptime should be non-negative, got %d", uptime)
	}
}

// AssertNoDBChanges checks that a database query returns no rows
// This is used to verify that read-only operations don't modify data
func AssertNoDBChanges(t *testing.T, query string, args ...interface{}) {
	t.Helper()
	// This will be implemented when we have database access in assertions
	// For now, it's a placeholder
}

// AssertCreateUserResponse validates a create user response wrapper
func AssertCreateUserResponse(t *testing.T, resp *users.PostUsersCreated) {
	t.Helper()

	if resp == nil {
		t.Fatal("create user response should not be nil")
	}

	if resp.Payload == nil {
		t.Fatal("create user response payload should not be nil")
	}

	AssertCreateUserPayload(t, resp.Payload.Message, resp.Payload.UserID)
}

// AssertCreateUserPayload validates a create user response payload
func AssertCreateUserPayload(t *testing.T, message string, userID int64) {
	t.Helper()

	if message == "" {
		t.Error("message should not be empty")
	}

	if userID <= 0 {
		t.Errorf("userID should be positive, got %d", userID)
	}
}

// GetDBSnapshot captures a snapshot of database state for comparison
func GetDBSnapshot(t *testing.T, db *sql.DB) map[string]int {
	t.Helper()

	snapshot := make(map[string]int)

	// Count records in each table
	tables := []string{"users", "accounts", "cards", "transactions"}

	for _, table := range tables {
		var count int
		query := fmt.Sprintf(QueryCountTableRecords, table)
		if err := db.QueryRow(query).Scan(&count); err != nil {
			t.Fatalf("failed to count records in %s: %v", table, err)
		}
		snapshot[table] = count
	}

	return snapshot
}

// VerifyNoDBChanges compares two snapshots and fails if they differ
func VerifyNoDBChanges(t *testing.T, initial, final map[string]int) {
	t.Helper()

	for table, initialCount := range initial {
		finalCount, exists := final[table]
		if !exists {
			t.Errorf("table %s missing in final snapshot", table)
			continue
		}

		if initialCount != finalCount {
			t.Errorf("table %s: record count changed from %d to %d (operation should not modify database)",
				table, initialCount, finalCount)
		}
	}
}

// AssertGetUsersResponse validates a get users response wrapper
func AssertGetUsersResponse(t *testing.T, resp *users.GetUsersOK) {
	t.Helper()

	if resp == nil {
		t.Fatal("get users response should not be nil")
	}

	// Payload can be nil for empty array, but we should initialize it as empty slice
	// go-swagger may leave Payload as nil when server returns empty array []
	if resp.Payload == nil {
		resp.Payload = []*models.MainUser{}
	}

	AssertGetUsersPayload(t, resp.Payload)
}

// AssertGetUsersPayload validates a get users response payload
func AssertGetUsersPayload(t *testing.T, users []*models.MainUser) {
	t.Helper()

	if users == nil {
		t.Error("users list should not be nil")
		return
	}

	// Users list can be empty, but each user should have valid data
	for i, user := range users {
		if user == nil {
			t.Errorf("user at index %d should not be nil", i)
			continue
		}
		if user.UserID <= 0 {
			t.Errorf("user at index %d: userID should be positive, got %d", i, user.UserID)
		}
		if user.Username == "" {
			t.Errorf("user at index %d: username should not be empty", i)
		}
	}
}

// AssertGetUserByIDResponse validates a get user by ID response wrapper
func AssertGetUserByIDResponse(t *testing.T, resp *users.GetUsersUserIDOK) {
	t.Helper()

	if resp == nil {
		t.Fatal("get user by ID response should not be nil")
	}

	if resp.Payload == nil {
		t.Fatal("get user by ID response payload should not be nil")
	}

	AssertGetUserByIDPayload(t, resp.Payload)
}

// AssertGetUserByIDPayload validates a get user by ID response payload
func AssertGetUserByIDPayload(t *testing.T, user *models.MainUserWithAccounts) {
	t.Helper()

	if user == nil {
		t.Error("user should not be nil")
		return
	}

	if user.UserID <= 0 {
		t.Errorf("userID should be positive, got %d", user.UserID)
	}

	if user.Username == "" {
		t.Error("username should not be empty")
	}

	// Accounts can be nil or empty, but if present, should be valid
	if user.Accounts != nil {
		for i, account := range user.Accounts {
			if account == nil {
				t.Errorf("account at index %d should not be nil", i)
				continue
			}
			if account.AccountID <= 0 {
				t.Errorf("account at index %d: accountID should be positive, got %d", i, account.AccountID)
			}
		}
	}
}

// VerifyUserInDB checks that the user exists in the database with correct data
func VerifyUserInDB(t *testing.T, db *sql.DB, userID int64, expectedUsername string) {
	t.Helper()

	var dbUsername string
	err := db.QueryRow(QuerySelectUserByID, userID).Scan(&dbUsername)
	if err == sql.ErrNoRows {
		t.Errorf("user with ID %d was not found in database", userID)
		return
	}
	if err != nil {
		t.Fatalf("failed to query user: %v", err)
	}

	if dbUsername != expectedUsername {
		t.Errorf("expected username '%s', got '%s'", expectedUsername, dbUsername)
	}
}

// AssertCreateAccountResponse validates a create account response wrapper
func AssertCreateAccountResponse(t *testing.T, resp *accounts.PostAccountsCreated) {
	t.Helper()

	if resp == nil {
		t.Fatal("create account response should not be nil")
	}

	if resp.Payload == nil {
		t.Fatal("create account response payload should not be nil")
	}

	AssertCreateAccountPayload(t, resp.Payload.Message, resp.Payload.AccountID, resp.Payload.CardNumber)
}

// AssertCreateAccountPayload validates a create account response payload
func AssertCreateAccountPayload(t *testing.T, message string, accountID int64, cardNumber string) {
	t.Helper()

	if message == "" {
		t.Error("message should not be empty")
	}

	if accountID <= 0 {
		t.Errorf("accountID should be positive, got %d", accountID)
	}

	if cardNumber == "" {
		t.Error("cardNumber should not be empty")
	}
}

// VerifyAccountInDBWithMoney checks that the account exists in the database with correct data using Money type
func VerifyAccountInDBWithMoney(t *testing.T, db *sql.DB, accountID int64, expectedUserID int64, expectedType string, expectedBalance Money, expectedStatus string) {
	t.Helper()

	var userID int64
	var accountType string
	var balanceValue interface{} // PostgreSQL may return BIGINT as string
	var status string

	err := db.QueryRow(QuerySelectAccountByID, accountID).Scan(&userID, &accountType, &balanceValue, &status)
	if err == sql.ErrNoRows {
		t.Errorf("account with ID %d was not found in database", accountID)
		return
	}
	if err != nil {
		t.Fatalf("failed to query account: %v", err)
	}

	// Convert balance to int64 (cents)
	var balanceCents int64
	switch v := balanceValue.(type) {
	case int64:
		balanceCents = v
	case int32:
		balanceCents = int64(v)
	case int:
		balanceCents = int64(v)
	case []uint8:
		// PostgreSQL returns BIGINT as []uint8 (string) in some cases
		var i int64
		if _, err := fmt.Sscanf(string(v), "%d", &i); err != nil {
			t.Fatalf("failed to parse balance value %v as int64: %v", string(v), err)
		}
		balanceCents = i
	case string:
		// PostgreSQL may return BIGINT as string
		var i int64
		if _, err := fmt.Sscanf(v, "%d", &i); err != nil {
			t.Fatalf("failed to parse balance value %v as int64: %v", v, err)
		}
		balanceCents = i
	default:
		t.Fatalf("unexpected balance type %T: %v", balanceValue, balanceValue)
	}

	if userID != expectedUserID {
		t.Errorf("expected userID %d, got %d", expectedUserID, userID)
	}

	if accountType != expectedType {
		t.Errorf("expected accountType '%s', got '%s'", expectedType, accountType)
	}

	// Convert DB int64 (cents) to Money and compare precisely (no tolerance needed)
	actualBalance := Money(balanceCents)
	if actualBalance != expectedBalance {
		t.Errorf("expected balance %s (%d cents), got %s (%d cents)", expectedBalance, int64(expectedBalance), actualBalance, int64(actualBalance))
	}

	if status != expectedStatus {
		t.Errorf("expected status '%s', got '%s'", expectedStatus, status)
	}
}

// VerifyCardInDB checks that the card exists in the database with correct data
func VerifyCardInDB(t *testing.T, db *sql.DB, cardID int64, expectedAccountID int64, expectedCardNumber string, expectedStatus string) {
	t.Helper()

	var accountID int64
	var cardNumber string
	var status string

	err := db.QueryRow(QuerySelectCardByID, cardID).Scan(&accountID, &cardNumber, &status)
	if err == sql.ErrNoRows {
		t.Errorf("card with ID %d was not found in database", cardID)
		return
	}
	if err != nil {
		t.Fatalf("failed to query card: %v", err)
	}

	if accountID != expectedAccountID {
		t.Errorf("expected accountID %d, got %d", expectedAccountID, accountID)
	}

	if cardNumber != expectedCardNumber {
		t.Errorf("expected cardNumber '%s', got '%s'", expectedCardNumber, cardNumber)
	}

	if status != expectedStatus {
		t.Errorf("expected status '%s', got '%s'", expectedStatus, status)
	}
}

// VerifyAccountCreation verifies that exactly one account and one card were added to the database
func VerifyAccountCreation(t *testing.T, initial, final map[string]int) {
	t.Helper()

	initialAccounts := initial["accounts"]
	finalAccounts := final["accounts"]
	if finalAccounts != initialAccounts+1 {
		t.Errorf("expected accounts count to increase by 1 (from %d to %d), but got %d",
			initialAccounts, initialAccounts+1, finalAccounts)
	}

	initialCards := initial["cards"]
	finalCards := final["cards"]
	if finalCards != initialCards+1 {
		t.Errorf("expected cards count to increase by 1 (from %d to %d), but got %d",
			initialCards, initialCards+1, finalCards)
	}

	// Verify other tables were not modified
	otherTables := []string{"users", "transactions"}
	for _, table := range otherTables {
		initialCount := initial[table]
		finalCount := final[table]
		if initialCount != finalCount {
			t.Errorf("table %s: record count changed from %d to %d (create account should not modify %s)",
				table, initialCount, finalCount, table)
		}
	}
}

// AssertGetAccountByIDResponse validates a get account by ID response wrapper
func AssertGetAccountByIDResponse(t *testing.T, resp *accounts.GetAccountsAccountIDOK) {
	t.Helper()

	if resp == nil {
		t.Fatal("get account by ID response should not be nil")
	}

	if resp.Payload == nil {
		t.Fatal("get account by ID response payload should not be nil")
	}

	AssertGetAccountByIDPayload(t, resp.Payload)
}

// AssertGetAccountByIDPayload validates a get account by ID response payload
func AssertGetAccountByIDPayload(t *testing.T, account *models.MainAccountWithCards) {
	t.Helper()

	if account == nil {
		t.Error("account should not be nil")
		return
	}

	if account.AccountID <= 0 {
		t.Errorf("accountID should be positive, got %d", account.AccountID)
	}

	if account.UserID <= 0 {
		t.Errorf("userID should be positive, got %d", account.UserID)
	}

	if account.AccountType != "debit" && account.AccountType != "investment" {
		t.Errorf("accountType should be 'debit' or 'investment', got '%s'", account.AccountType)
	}

	if account.Status != "active" && account.Status != "blocked" {
		t.Errorf("status should be 'active' or 'blocked', got '%s'", account.Status)
	}

	// Validate balance is a valid decimal string
	if account.Balance != "" {
		_, err := ParseMoneyFromString(account.Balance)
		if err != nil {
			t.Errorf("balance should be a valid decimal string, got '%s': %v", account.Balance, err)
		}
	}

	// Cards can be nil or empty, but if present, should be valid
	if account.Cards != nil {
		for i, card := range account.Cards {
			if card == nil {
				t.Errorf("card at index %d should not be nil", i)
				continue
			}
			if card.CardID <= 0 {
				t.Errorf("card at index %d: cardID should be positive, got %d", i, card.CardID)
			}
			if card.CardNumber == "" {
				t.Errorf("card at index %d: cardNumber should not be empty", i)
			}
		}
	}
}

// VerifyAccountWithCardsInDB checks that the account exists in the database with expected number of cards
func VerifyAccountWithCardsInDB(t *testing.T, db *sql.DB, accountID int64, expectedCardsCount int) {
	t.Helper()

	var count int
	err := db.QueryRow(QueryCountCardsByAccount, accountID).Scan(&count)
	if err != nil {
		t.Fatalf("failed to count cards for account %d: %v", accountID, err)
	}

	if count != expectedCardsCount {
		t.Errorf("expected %d cards for account %d, got %d", expectedCardsCount, accountID, count)
	}
}

// AssertGetAccountByCardNumberResponse validates a get account by card number response wrapper
func AssertGetAccountByCardNumberResponse(t *testing.T, resp *accounts.GetAccountsCardCardNumberOK) {
	t.Helper()

	if resp == nil {
		t.Fatal("get account by card number response should not be nil")
	}

	if resp.Payload == nil {
		t.Fatal("get account by card number response payload should not be nil")
	}

	// Same validation as AssertGetAccountByIDPayload
	AssertGetAccountByIDPayload(t, resp.Payload)
}

// AssertTransferResponse validates a transfer response wrapper
func AssertTransferResponse(t *testing.T, resp *transactions.PostTransactionsTransferOK) {
	t.Helper()

	if resp == nil {
		t.Fatal("transfer response should not be nil")
	}

	if resp.Payload == nil {
		t.Fatal("transfer response payload should not be nil")
	}

	AssertTransferPayload(t, resp.Payload)
}

// AssertTransferPayload validates a transfer response payload
func AssertTransferPayload(t *testing.T, response map[string]string) {
	t.Helper()

	if response == nil {
		t.Error("transfer response payload should not be nil")
		return
	}

	// Check for common response fields
	if message, ok := response["message"]; ok {
		if message == "" {
			t.Error("message should not be empty")
		}
	}
}

// VerifyTransferInDBWithMoney checks that the transaction exists in the database with correct data using Money type
func VerifyTransferInDBWithMoney(t *testing.T, db *sql.DB, sourceAccountID int64, destAccountID int64, amount Money) {
	t.Helper()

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
		t.Errorf("transaction from account %d to account %d with amount %s (%d cents) was not found in database",
			sourceAccountID, destAccountID, amount, amountCents)
		return
	}
	if err != nil {
		t.Fatalf("failed to query transaction: %v", err)
	}

	// Convert amount to int64 (cents)
	var transAmountCents int64
	switch v := transAmountValue.(type) {
	case int64:
		transAmountCents = v
	case int32:
		transAmountCents = int64(v)
	case int:
		transAmountCents = int64(v)
	case []uint8:
		// PostgreSQL returns BIGINT as []uint8 (string) in some cases
		var i int64
		if _, err := fmt.Sscanf(string(v), "%d", &i); err != nil {
			t.Fatalf("failed to parse transaction amount value %v as int64: %v", string(v), err)
		}
		transAmountCents = i
	case string:
		// PostgreSQL may return BIGINT as string
		var i int64
		if _, err := fmt.Sscanf(v, "%d", &i); err != nil {
			t.Fatalf("failed to parse transaction amount value %v as int64: %v", v, err)
		}
		transAmountCents = i
	default:
		t.Fatalf("unexpected transaction amount type %T: %v", transAmountValue, transAmountValue)
	}

	if srcAccountID != sourceAccountID {
		t.Errorf("expected source_account_id %d, got %d", sourceAccountID, srcAccountID)
	}

	if dstAccountID != destAccountID {
		t.Errorf("expected destination_account_id %d, got %d", destAccountID, dstAccountID)
	}

	// Convert DB int64 (cents) to Money and compare precisely (exact match)
	actualAmount := Money(transAmountCents)
	if actualAmount != amount {
		t.Errorf("expected amount %s (%d cents), got %s (%d cents)", amount, int64(amount), actualAmount, int64(actualAmount))
	}

	if status != "completed" {
		t.Errorf("expected status 'completed', got '%s'", status)
	}
}

// VerifyAccountBalanceWithMoney checks that the account has the expected balance using Money type
func VerifyAccountBalanceWithMoney(t *testing.T, db *sql.DB, accountID int64, expectedBalance Money) {
	t.Helper()

	// PostgreSQL may return BIGINT as string, so we scan into interface{} and parse
	var balanceValue interface{}
	err := db.QueryRow(QuerySelectAccountBalance, accountID).Scan(&balanceValue)
	if err == sql.ErrNoRows {
		t.Errorf("account with ID %d was not found in database", accountID)
		return
	}
	if err != nil {
		t.Fatalf("failed to query account balance: %v", err)
	}

	// Convert to int64 (cents)
	var balanceCents int64
	switch v := balanceValue.(type) {
	case int64:
		balanceCents = v
	case int32:
		balanceCents = int64(v)
	case int:
		balanceCents = int64(v)
	case []uint8:
		// PostgreSQL returns BIGINT as []uint8 (string) in some cases
		var i int64
		if _, err := fmt.Sscanf(string(v), "%d", &i); err != nil {
			t.Fatalf("failed to parse balance value %v as int64: %v", string(v), err)
		}
		balanceCents = i
	case string:
		// PostgreSQL may return BIGINT as string
		var i int64
		if _, err := fmt.Sscanf(v, "%d", &i); err != nil {
			t.Fatalf("failed to parse balance value %v as int64: %v", v, err)
		}
		balanceCents = i
	default:
		t.Fatalf("unexpected balance type %T: %v", balanceValue, balanceValue)
	}

	// Convert DB int64 (cents) to Money and compare precisely (exact match)
	actualBalance := Money(balanceCents)
	if actualBalance != expectedBalance {
		t.Errorf("expected balance %s (%d cents) for account %d, got %s (%d cents)", expectedBalance, int64(expectedBalance), accountID, actualBalance, int64(actualBalance))
	}
}

// VerifyNoNegativeBalances checks that no account has a negative balance (banking invariant)
func VerifyNoNegativeBalances(t *testing.T, db *sql.DB) {
	t.Helper()

	var count int
	err := db.QueryRow(QuerySelectNegativeBalances).Scan(&count)
	if err != nil {
		t.Fatalf("failed to check for negative balances: %v", err)
	}

	if count > 0 {
		t.Errorf("found %d accounts with negative balance (banking invariant violation)", count)
	}
}

// VerifyBalanceConsistencyWithMoney checks that the total balance is consistent using Money type
func VerifyBalanceConsistencyWithMoney(t *testing.T, db *sql.DB, initialTotalBalance, finalTotalBalance Money) {
	t.Helper()

	if initialTotalBalance != finalTotalBalance {
		t.Errorf("total balance changed from %s (%d cents) to %s (%d cents) (should be consistent for transfers)",
			initialTotalBalance, int64(initialTotalBalance), finalTotalBalance, int64(finalTotalBalance))
	}
}

// GetAccountBalanceMoney retrieves the current balance of an account as Money type
// This is a convenience wrapper around GetAccountBalanceMoneySafe that uses t.Fatalf on error
// For use in regular tests (not property-based tests)
func GetAccountBalanceMoney(t *testing.T, db *sql.DB, accountID int64) Money {
	t.Helper()
	money, err := GetAccountBalanceMoneySafe(db, accountID)
	if err != nil {
		t.Fatalf("failed to get account balance: %v", err)
	}
	return money
}

// GetTotalBalanceMoney retrieves the sum of all account balances as Money type
// This is a convenience wrapper around GetTotalBalanceMoneySafe that uses t.Fatalf on error
// For use in regular tests (not property-based tests)
func GetTotalBalanceMoney(t *testing.T, db *sql.DB) Money {
	t.Helper()
	money, err := GetTotalBalanceMoneySafe(db)
	if err != nil {
		t.Fatalf("failed to get total balance: %v", err)
	}
	return money
}

// GetAccountBalanceMoneySafe retrieves the current balance of an account as Money type (safe for use in property tests)
// Returns error instead of using t.Fatalf, so it can be used inside prop.ForAll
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
	var balanceCents int64
	switch v := balanceValue.(type) {
	case int64:
		balanceCents = v
	case int32:
		balanceCents = int64(v)
	case int:
		balanceCents = int64(v)
	case []uint8:
		var i int64
		if _, err := fmt.Sscanf(string(v), "%d", &i); err != nil {
			return Money(0), fmt.Errorf("failed to parse balance value %v as int64: %w", string(v), err)
		}
		balanceCents = i
	case string:
		var i int64
		if _, err := fmt.Sscanf(v, "%d", &i); err != nil {
			return Money(0), fmt.Errorf("failed to parse balance value %v as int64: %w", v, err)
		}
		balanceCents = i
	default:
		return Money(0), fmt.Errorf("unexpected balance type %T: %v", balanceValue, balanceValue)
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
	var totalBalanceCents int64
	switch v := totalBalanceValue.(type) {
	case int64:
		totalBalanceCents = v
	case int32:
		totalBalanceCents = int64(v)
	case int:
		totalBalanceCents = int64(v)
	case []uint8:
		var i int64
		if _, err := fmt.Sscanf(string(v), "%d", &i); err != nil {
			return Money(0), fmt.Errorf("failed to parse total balance value %v as int64: %w", string(v), err)
		}
		totalBalanceCents = i
	case string:
		var i int64
		if _, err := fmt.Sscanf(v, "%d", &i); err != nil {
			return Money(0), fmt.Errorf("failed to parse total balance value %v as int64: %w", v, err)
		}
		totalBalanceCents = i
	default:
		return Money(0), fmt.Errorf("unexpected total balance type %T: %v", totalBalanceValue, totalBalanceValue)
	}

	return Money(totalBalanceCents), nil
}
