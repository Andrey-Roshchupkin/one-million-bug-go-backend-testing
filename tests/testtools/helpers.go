package testtools

import (
	"fmt"
	"strings"
	"testing"
	"time"

	httptransport "github.com/go-openapi/runtime/client"
	"github.com/go-openapi/strfmt"

	"bank-bug-server-tests/client/apiclient"
	"bank-bug-server-tests/client/apiclient/accounts"
	"bank-bug-server-tests/client/apiclient/transactions"
	"bank-bug-server-tests/client/apiclient/users"
	"bank-bug-server-tests/client/models"
	"tests/testinfra"
)

// StringPtr returns a pointer to the given string
func StringPtr(s string) *string {
	return &s
}

// CreateAPIClient creates an API client for the given environment
// This eliminates code duplication across all tests
func CreateAPIClient(env *testinfra.Environment) *apiclient.BankBugAPI {
	baseURL := strings.TrimPrefix(env.BaseURL, "http://")
	transport := httptransport.New(baseURL, "/api", []string{"http"})
	return apiclient.New(transport, strfmt.Default)
}

// TestSetup contains all common test setup components
// This eliminates code duplication in test setup across all tests
type TestSetup struct {
	Env             *testinfra.Environment
	Client          *apiclient.BankBugAPI
	InitialSnapshot map[string]int
}

// SetupTest creates a complete test setup with environment, client, and initial DB snapshot
// This eliminates the repetitive setup code in every test
func SetupTest(tb testing.TB) *TestSetup {
	tb.Helper()

	env := testinfra.NewEnvironment(tb)
	client := CreateAPIClient(env)
	initialSnapshot := GetDBSnapshot(tb, env.Database.DB())

	return &TestSetup{
		Env:             env,
		Client:          client,
		InitialSnapshot: initialSnapshot,
	}
}

// SetupTestWithoutSnapshot creates a test setup without initial DB snapshot
// Use this when you don't need to track DB changes
func SetupTestWithoutSnapshot(tb testing.TB) *TestSetup {
	tb.Helper()

	env := testinfra.NewEnvironment(tb)
	client := CreateAPIClient(env)

	return &TestSetup{
		Env:             env,
		Client:          client,
		InitialSnapshot: nil,
	}
}

// VerifyNoDBChanges is a convenience method to verify DB hasn't changed
// Only works if InitialSnapshot was captured
func (s *TestSetup) VerifyNoDBChanges(tb testing.TB) {
	tb.Helper()
	if s.InitialSnapshot == nil {
		tb.Fatal("InitialSnapshot is nil, cannot verify DB changes. Use SetupTest() instead of SetupTestWithoutSnapshot()")
	}
	finalSnapshot := GetDBSnapshot(tb, s.Env.Database.DB())
	VerifyNoDBChanges(tb, s.InitialSnapshot, finalSnapshot)
}

// CreateTestUser is a helper function to create a test user for use in other tests
func CreateTestUser(tb testing.TB, env *testinfra.Environment) (userID int64, username string) {
	tb.Helper()

	username = fmt.Sprintf("test_user_%d", time.Now().UnixNano())
	return CreateTestUserWithUsername(tb, env, username)
}

// CreateTestUserWithUsername creates a test user with a specific username
// This is useful for E2E tests where you need to control the username
func CreateTestUserWithUsername(tb testing.TB, env *testinfra.Environment, username string) (userID int64, actualUsername string) {
	tb.Helper()

	client := CreateAPIClient(env)

	params := users.NewPostUsersParams()
	params.User = &models.MainCreateUserRequest{
		Username: &username,
	}

	resp, err := client.Users.PostUsers(params)
	if err != nil {
		tb.Fatalf("failed to create test user: %v", err)
	}

	if resp == nil || resp.Payload == nil {
		tb.Fatal("create user response is nil")
	}

	return resp.Payload.UserID, username
}

// CreateTestAccountWithCard is a helper function to create a test account with card
func CreateTestAccountWithCard(tb testing.TB, env *testinfra.Environment, userID int64, accountType string, initialBalance Money, cardNumber string, status string) (accountID int64, cardID int64) {
	tb.Helper()

	client := CreateAPIClient(env)

	initialBalanceStr := initialBalance.ToDecimalString(2)
	params := accounts.NewPostAccountsParams()
	params.Account = &models.MainCreateAccountRequest{
		UserID:         &userID,
		AccountType:    &accountType,
		CardNumber:     &cardNumber,
		InitialBalance: initialBalanceStr,
		Status:         status,
	}

	resp, err := client.Accounts.PostAccounts(params)
	if err != nil {
		tb.Fatalf("failed to create test account: %v", err)
	}

	if resp == nil || resp.Payload == nil {
		tb.Fatal("create account response is nil")
	}

	// Get card ID from database (response doesn't include CardID)
	var dbCardID int64
	err = env.Database.DB().QueryRow(QuerySelectCardIDByNumber, cardNumber).Scan(&dbCardID)
	if err != nil {
		tb.Fatalf("failed to get card ID from database: %v", err)
	}

	return resp.Payload.AccountID, dbCardID
}

// NewCreateUserParams creates parameters for creating a user
// This eliminates code duplication in test setup
func NewCreateUserParams(username string) *users.PostUsersParams {
	params := users.NewPostUsersParams()
	params.User = &models.MainCreateUserRequest{
		Username: &username,
	}
	return params
}

// NewCreateAccountParams creates parameters for creating an account
// This eliminates code duplication in test setup
func NewCreateAccountParams(userID int64, accountType, cardNumber, initialBalance, status string) *accounts.PostAccountsParams {
	params := accounts.NewPostAccountsParams()
	params.Account = &models.MainCreateAccountRequest{
		UserID:         &userID,
		AccountType:    &accountType,
		CardNumber:     &cardNumber,
		InitialBalance: initialBalance,
		Status:         status,
	}
	return params
}

// NewTransferParams creates parameters for a transfer transaction
// This eliminates code duplication in test setup
func NewTransferParams(sourceCardNumber, destinationCardNumber, amount string) *transactions.PostTransactionsTransferParams {
	params := transactions.NewPostTransactionsTransferParams()
	params.Transfer = &models.MainTransferRequest{
		SourceCardNumber:      &sourceCardNumber,
		DestinationCardNumber: &destinationCardNumber,
		Amount:                &amount,
	}
	return params
}
