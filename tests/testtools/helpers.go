package testtools

import (
	"fmt"
	"strings"
	"testing"
	"time"

	httptransport "github.com/go-openapi/runtime/client"
	"github.com/go-openapi/strfmt"
	"github.com/onsi/gomega"

	"bank-bug-server-tests/client/apiclient"
	"bank-bug-server-tests/client/apiclient/accounts"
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
	G               *gomega.WithT
	Client          *apiclient.BankBugAPI
	InitialSnapshot map[string]int
}

// SetupTest creates a complete test setup with environment, gomega, client, and initial DB snapshot
// This eliminates the repetitive setup code in every test
func SetupTest(t *testing.T) *TestSetup {
	t.Helper()

	env := testinfra.NewEnvironment(t)
	g := gomega.NewWithT(t)
	client := CreateAPIClient(env)
	initialSnapshot := GetDBSnapshot(t, env.Database.DB())

	return &TestSetup{
		Env:             env,
		G:               g,
		Client:          client,
		InitialSnapshot: initialSnapshot,
	}
}

// SetupTestWithoutSnapshot creates a test setup without initial DB snapshot
// Use this when you don't need to track DB changes
func SetupTestWithoutSnapshot(t *testing.T) *TestSetup {
	t.Helper()

	env := testinfra.NewEnvironment(t)
	g := gomega.NewWithT(t)
	client := CreateAPIClient(env)

	return &TestSetup{
		Env:             env,
		G:               g,
		Client:          client,
		InitialSnapshot: nil,
	}
}

// VerifyNoDBChanges is a convenience method to verify DB hasn't changed
// Only works if InitialSnapshot was captured
func (s *TestSetup) VerifyNoDBChanges(t *testing.T) {
	t.Helper()
	if s.InitialSnapshot == nil {
		t.Fatal("InitialSnapshot is nil, cannot verify DB changes. Use SetupTest() instead of SetupTestWithoutSnapshot()")
	}
	finalSnapshot := GetDBSnapshot(t, s.Env.Database.DB())
	VerifyNoDBChanges(t, s.InitialSnapshot, finalSnapshot)
}

// CreateTestUser is a helper function to create a test user for use in other tests
func CreateTestUser(t *testing.T, env *testinfra.Environment) (userID int64, username string) {
	t.Helper()

	client := CreateAPIClient(env)

	username = fmt.Sprintf("test_user_%d", time.Now().UnixNano())
	params := users.NewPostUsersParams()
	params.User = &models.MainCreateUserRequest{
		Username: &username,
	}

	resp, err := client.Users.PostUsers(params)
	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	if resp == nil || resp.Payload == nil {
		t.Fatal("create user response is nil")
	}

	return resp.Payload.UserID, username
}

// CreateTestAccountWithCard is a helper function to create a test account with card
func CreateTestAccountWithCard(t *testing.T, env *testinfra.Environment, userID int64, accountType string, initialBalance Money, cardNumber string, status string) (accountID int64, cardID int64) {
	t.Helper()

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
		t.Fatalf("failed to create test account: %v", err)
	}

	if resp == nil || resp.Payload == nil {
		t.Fatal("create account response is nil")
	}

	// Get card ID from database (response doesn't include CardID)
	var dbCardID int64
	err = env.Database.DB().QueryRow(QuerySelectCardIDByNumber, cardNumber).Scan(&dbCardID)
	if err != nil {
		t.Fatalf("failed to get card ID from database: %v", err)
	}

	return resp.Payload.AccountID, dbCardID
}
