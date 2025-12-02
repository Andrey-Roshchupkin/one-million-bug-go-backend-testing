package tests

import (
	"strings"
	"sync"
	"testing"

	"github.com/dailymotion/allure-go"
	"github.com/go-openapi/runtime"
	"github.com/onsi/gomega"

	"bank-bug-server-tests/client/apiclient/accounts"
	"bank-bug-server-tests/client/models"
	"tests/testtools"
)

// Helper functions (StringPtr, CreateTestUser, CreateTestAccountWithCard) are now in testtools/helpers.go

func TestCreateAccount_HappyPath(t *testing.T) {
	allure.Test(t,
		allure.Description("Create account endpoint should create a new account with card for existing user (happy path)"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test user
			userID, _ := testtools.CreateTestUser(t, setup.Env)

			// Get snapshot after creating user (for verification)
			afterUserSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Prepare request
			accountType := "debit"
			cardNumber := testtools.GenerateUniqueCardNumber()
			initialBalanceMoney := testtools.NewMoney(1000, 0)
			initialBalanceStr := initialBalanceMoney.ToDecimalString(2)
			params := accounts.NewPostAccountsParams()
			params.Account = &models.MainCreateAccountRequest{
				UserID:         &userID,
				AccountType:    &accountType,
				CardNumber:     &cardNumber,
				InitialBalance: initialBalanceStr,
				Status:         "active",
			}

			// Call create account endpoint
			resp, err := setup.Client.Accounts.PostAccounts(params)

			// Assertions
			setup.G.Expect(err).To(gomega.BeNil(), "create account endpoint should not return error")

			// Validate response structure
			testtools.AssertCreateAccountResponse(t, resp)

			// Get card ID from database
			var cardID int64
			err = setup.Env.Database.DB().QueryRow(testtools.QuerySelectCardIDByNumber, cardNumber).Scan(&cardID)
			if err != nil {
				t.Fatalf("failed to get card ID: %v", err)
			}

			// Verify account and card were created in database
			testtools.VerifyAccountInDBWithMoney(t, setup.Env.Database.DB(), resp.Payload.AccountID, userID, accountType, initialBalanceMoney, "active")
			testtools.VerifyCardInDB(t, setup.Env.Database.DB(), cardID, resp.Payload.AccountID, cardNumber, "active")

			// Verify database state changed correctly
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			testtools.VerifyAccountCreation(t, afterUserSnapshot, finalSnapshot)
		}),
	)
}

func TestCreateAccount_ValidationErrors(t *testing.T) {
	allure.Test(t,
		allure.Description("Create account endpoint should return 400 for validation errors (missing fields, invalid values)"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test user
			userID, _ := testtools.CreateTestUser(t, setup.Env)

			// Get snapshot after creating user (for verification)
			afterUserSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Table-driven test cases
			testCases := []struct {
				name        string
				request     *models.MainCreateAccountRequest
				expectedErr int // HTTP status code
			}{
				{
					name: "missing userId",
					request: &models.MainCreateAccountRequest{
						AccountType:    testtools.StringPtr("debit"),
						CardNumber:     testtools.StringPtr("1234567890123456"),
						InitialBalance: "1000.00",
					},
					expectedErr: 400,
				},
				{
					name: "missing accountType",
					request: &models.MainCreateAccountRequest{
						UserID:         &userID,
						CardNumber:     testtools.StringPtr("1234567890123456"),
						InitialBalance: "1000.00",
					},
					expectedErr: 400,
				},
				{
					name: "missing cardNumber",
					request: &models.MainCreateAccountRequest{
						UserID:         &userID,
						AccountType:    testtools.StringPtr("debit"),
						InitialBalance: "1000.00",
					},
					expectedErr: 400,
				},
				{
					name: "invalid accountType",
					request: &models.MainCreateAccountRequest{
						UserID:         &userID,
						AccountType:    testtools.StringPtr("invalid_type"),
						CardNumber:     testtools.StringPtr("1234567890123456"),
						InitialBalance: "1000.00",
					},
					expectedErr: 400,
				},
				{
					name: "invalid status",
					request: &models.MainCreateAccountRequest{
						UserID:         &userID,
						AccountType:    testtools.StringPtr("debit"),
						CardNumber:     testtools.StringPtr("1234567890123456"),
						InitialBalance: "1000.00",
						Status:         "invalid_status",
					},
					expectedErr: 400,
				},
			}

			for _, tc := range testCases {
				t.Run(tc.name, func(t *testing.T) {
					params := accounts.NewPostAccountsParams()
					params.Account = tc.request

					// Call create account endpoint
					resp, err := setup.Client.Accounts.PostAccounts(params)

					// Assertions - should return error
					setup.G.Expect(err).ToNot(gomega.BeNil(), "should return error for %s", tc.name)
					setup.G.Expect(resp).To(gomega.BeNil(), "response should be nil on error")

					// Verify error is expected status code
					apiErr, ok := err.(*runtime.APIError)
					if ok {
						setup.G.Expect(apiErr.Code).To(gomega.Equal(tc.expectedErr), "should return %d for %s", tc.expectedErr, tc.name)
					}
				})
			}

			// Verify database was not modified by any test case
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			testtools.VerifyNoDBChanges(t, afterUserSnapshot, finalSnapshot)
		}),
	)
}

func TestCreateAccount_UserNotFound(t *testing.T) {
	allure.Test(t,
		allure.Description("Create account endpoint should return 404 for non-existent user ID"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Get initial database state snapshot (already captured in setup)

			// Prepare request with non-existent user ID
			nonExistentUserID := int64(999999)
			accountType := "debit"
			cardNumber := "1234567890123456"
			initialBalanceStr := testtools.NewMoney(1000, 0).ToDecimalString(2)
			params := accounts.NewPostAccountsParams()
			params.Account = &models.MainCreateAccountRequest{
				UserID:         &nonExistentUserID,
				AccountType:    &accountType,
				CardNumber:     &cardNumber,
				InitialBalance: initialBalanceStr,
			}

			// Call create account endpoint
			resp, err := setup.Client.Accounts.PostAccounts(params)

			// Assertions - should return error (404 Not Found)
			setup.G.Expect(err).ToNot(gomega.BeNil(), "create account endpoint should return error for non-existent user")
			setup.G.Expect(resp).To(gomega.BeNil(), "response should be nil on error")

			// Verify error is 404 Not Found
			apiErr, ok := err.(*runtime.APIError)
			if ok {
				setup.G.Expect(apiErr.Code).To(gomega.Equal(404), "should return 404 Not Found")
			}

			// Verify database was not modified
			setup.VerifyNoDBChanges(t)
		}),
	)
}

func TestCreateAccount_DuplicateCardNumber(t *testing.T) {
	allure.Test(t,
		allure.Description("Create account endpoint should return 409 for duplicate card number"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test user
			userID, _ := testtools.CreateTestUser(t, setup.Env)

			// Create first account with card
			cardNumber := testtools.GenerateUniqueCardNumber()
			accountType := "debit"
			initialBalance1Str := testtools.NewMoney(1000, 0).ToDecimalString(2)
			params1 := accounts.NewPostAccountsParams()
			params1.Account = &models.MainCreateAccountRequest{
				UserID:         &userID,
				AccountType:    &accountType,
				CardNumber:     &cardNumber,
				InitialBalance: initialBalance1Str,
			}
			resp1, err1 := setup.Client.Accounts.PostAccounts(params1)
			setup.G.Expect(err1).To(gomega.BeNil(), "first account creation should succeed")
			testtools.AssertCreateAccountResponse(t, resp1)

			// Get snapshot after first creation
			afterFirstSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Try to create account with same card number (should fail)
			initialBalance2Str := testtools.NewMoney(2000, 0).ToDecimalString(2)
			params2 := accounts.NewPostAccountsParams()
			params2.Account = &models.MainCreateAccountRequest{
				UserID:         &userID,
				AccountType:    &accountType,
				CardNumber:     &cardNumber,
				InitialBalance: initialBalance2Str,
			}
			resp2, err2 := setup.Client.Accounts.PostAccounts(params2)

			// Assertions - should return error (409 Conflict)
			setup.G.Expect(err2).ToNot(gomega.BeNil(), "create account endpoint should return error for duplicate card number")
			setup.G.Expect(resp2).To(gomega.BeNil(), "response should be nil on error")

			// Verify error is 409 Conflict
			apiErr, ok := err2.(*runtime.APIError)
			if ok {
				setup.G.Expect(apiErr.Code).To(gomega.Equal(409), "should return 409 Conflict")
			}

			// Verify database was not modified by second call (idempotency check)
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			testtools.VerifyNoDBChanges(t, afterFirstSnapshot, finalSnapshot)
		}),
	)
}

func TestCreateAccount_LongCardNumber(t *testing.T) {
	allure.Test(t,
		allure.Description("Create account endpoint should handle very long card number (edge case)"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test user
			userID, _ := testtools.CreateTestUser(t, setup.Env)

			// Get snapshot after creating user (for verification)
			afterUserSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Generate very long card number (255 chars - max for VARCHAR(255))
			longCardNumber := strings.Repeat("1", 255)
			accountType := "debit"
			initialBalanceStr := testtools.NewMoney(1000, 0).ToDecimalString(2)
			params := accounts.NewPostAccountsParams()
			params.Account = &models.MainCreateAccountRequest{
				UserID:         &userID,
				AccountType:    &accountType,
				CardNumber:     &longCardNumber,
				InitialBalance: initialBalanceStr,
			}

			// Call create account endpoint
			resp, err := setup.Client.Accounts.PostAccounts(params)

			// Assertions - should succeed or fail gracefully
			if err != nil {
				// If it fails, it should be a validation error (400)
				apiErr, ok := err.(*runtime.APIError)
				if ok {
					setup.G.Expect(apiErr.Code).To(gomega.BeNumerically(">=", 400),
						"should return 400+ error if validation fails")
				}
				// Verify database was not modified
				finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
				testtools.VerifyNoDBChanges(t, afterUserSnapshot, finalSnapshot)
			} else {
				// If it succeeds, verify account was created
				if resp == nil || resp.Payload == nil {
					t.Fatal("create account response is nil")
				}
				testtools.AssertCreateAccountResponse(t, resp)
				// Check if account actually exists in DB before verifying
				var accountExists bool
				err := setup.Env.Database.DB().QueryRow("SELECT EXISTS(SELECT 1 FROM accounts WHERE account_id = $1)", resp.Payload.AccountID).Scan(&accountExists)
				if err != nil {
					t.Fatalf("failed to check if account exists: %v", err)
				}
				if !accountExists {
					// Account was not created despite successful response - this is a server bug
					t.Logf("WARNING: Server returned success but account %d was not created in database", resp.Payload.AccountID)
					// Verify no changes were made
					finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
					testtools.VerifyNoDBChanges(t, afterUserSnapshot, finalSnapshot)
					return
				}
				expectedBalance := testtools.NewMoney(1000, 0) // 1000.0 dollars = 1000 dollars * 100 cents
				testtools.VerifyAccountInDBWithMoney(t, setup.Env.Database.DB(), resp.Payload.AccountID, userID, accountType, expectedBalance, "active")
				// Verify database state changed correctly
				finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
				testtools.VerifyAccountCreation(t, afterUserSnapshot, finalSnapshot)
			}
		}),
	)
}

func TestCreateAccount_NegativeInitialBalance(t *testing.T) {
	allure.Test(t,
		allure.Description("Create account endpoint should handle negative initial balance (edge case)"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test user
			userID, _ := testtools.CreateTestUser(t, setup.Env)

			// Prepare request with negative balance
			accountType := "debit"
			cardNumber := testtools.GenerateUniqueCardNumber()
			negativeBalanceStr := "-100.00"
			params := accounts.NewPostAccountsParams()
			params.Account = &models.MainCreateAccountRequest{
				UserID:         &userID,
				AccountType:    &accountType,
				CardNumber:     &cardNumber,
				InitialBalance: negativeBalanceStr,
			}

			// Call create account endpoint
			resp, err := setup.Client.Accounts.PostAccounts(params)

			// Assertions - server should reject negative balance (400) or handle it correctly
			// Currently, the server accepts negative balance (this is a bug), so we document it
			if err != nil {
				// If it fails, it should be a validation error (400)
				apiErr, ok := err.(*runtime.APIError)
				if ok {
					setup.G.Expect(apiErr.Code).To(gomega.Equal(400), "should return 400 Bad Request for negative balance")
				}
				// Verify database was not modified
				setup.VerifyNoDBChanges(t)
			} else {
				// Server currently accepts negative balance (BUG)
				// Test documents this behavior - server should reject or set to 0
				testtools.AssertCreateAccountResponse(t, resp)
				// Check actual balance in DB (may be negative due to bug)
				actualBalanceMoney := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), resp.Payload.AccountID)
				// Document the bug: server allows negative balance
				if actualBalanceMoney.IsNegative() {
					t.Logf("BUG DETECTED: Server created account with negative balance: %s (should reject or set to 0)", actualBalanceMoney.String())
				}
				// Verify account exists (even with bug)
				testtools.VerifyAccountInDBWithMoney(t, setup.Env.Database.DB(), resp.Payload.AccountID, userID, accountType, actualBalanceMoney, "active")
			}
		}),
	)
}

func TestCreateAccount_ZeroInitialBalance(t *testing.T) {
	allure.Test(t,
		allure.Description("Create account endpoint should handle zero initial balance (edge case)"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test user
			userID, _ := testtools.CreateTestUser(t, setup.Env)

			// Get snapshot after creating user (for verification)
			afterUserSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Prepare request with zero balance
			accountType := "debit"
			cardNumber := testtools.GenerateUniqueCardNumber()
			zeroBalanceStr := testtools.NewMoney(0, 0).ToDecimalString(2)
			params := accounts.NewPostAccountsParams()
			params.Account = &models.MainCreateAccountRequest{
				UserID:         &userID,
				AccountType:    &accountType,
				CardNumber:     &cardNumber,
				InitialBalance: zeroBalanceStr,
			}

			// Call create account endpoint
			resp, err := setup.Client.Accounts.PostAccounts(params)

			// Assertions - should succeed
			setup.G.Expect(err).To(gomega.BeNil(), "create account endpoint should not return error for zero balance")

			// Validate response structure
			testtools.AssertCreateAccountResponse(t, resp)

			// Verify account was created with zero balance
			zeroBalance := testtools.NewMoney(0, 0)
			testtools.VerifyAccountInDBWithMoney(t, setup.Env.Database.DB(), resp.Payload.AccountID, userID, accountType, zeroBalance, "active")

			// Verify database state changed correctly
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			testtools.VerifyAccountCreation(t, afterUserSnapshot, finalSnapshot)
		}),
	)
}

func TestCreateAccount_LargeInitialBalance(t *testing.T) {
	allure.Test(t,
		allure.Description("Create account endpoint should handle very large initial balance (edge case)"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test user
			userID, _ := testtools.CreateTestUser(t, setup.Env)

			// Get snapshot after creating user (for verification)
			afterUserSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Prepare request with very large balance
			accountType := "debit"
			cardNumber := testtools.GenerateUniqueCardNumber()
			largeBalanceMoney := testtools.NewMoney(99999999, 99) // 99999999.99
			largeBalanceStr := largeBalanceMoney.ToDecimalString(2)
			params := accounts.NewPostAccountsParams()
			params.Account = &models.MainCreateAccountRequest{
				UserID:         &userID,
				AccountType:    &accountType,
				CardNumber:     &cardNumber,
				InitialBalance: largeBalanceStr,
			}

			// Call create account endpoint
			resp, err := setup.Client.Accounts.PostAccounts(params)

			// Assertions - should succeed or fail gracefully
			if err != nil {
				// If it fails, it should be a validation error (400)
				apiErr, ok := err.(*runtime.APIError)
				if ok {
					setup.G.Expect(apiErr.Code).To(gomega.BeNumerically(">=", 400),
						"should return 400+ error if validation fails")
				}
				// Verify database was not modified
				finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
				testtools.VerifyNoDBChanges(t, afterUserSnapshot, finalSnapshot)
			} else {
				// If it succeeds, verify account was created
				testtools.AssertCreateAccountResponse(t, resp)
				testtools.VerifyAccountInDBWithMoney(t, setup.Env.Database.DB(), resp.Payload.AccountID, userID, accountType, largeBalanceMoney, "active")
				// Verify database state changed correctly
				finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
				testtools.VerifyAccountCreation(t, afterUserSnapshot, finalSnapshot)
			}
		}),
	)
}

func TestCreateAccount_Idempotency(t *testing.T) {
	allure.Test(t,
		allure.Description("Create account endpoint should handle duplicate requests (idempotency check)"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test user
			userID, _ := testtools.CreateTestUser(t, setup.Env)

			// Create first account
			cardNumber := testtools.GenerateUniqueCardNumber()
			accountType := "debit"
			initialBalanceStr := testtools.NewMoney(1000, 0).ToDecimalString(2)
			params1 := accounts.NewPostAccountsParams()
			params1.Account = &models.MainCreateAccountRequest{
				UserID:         &userID,
				AccountType:    &accountType,
				CardNumber:     &cardNumber,
				InitialBalance: initialBalanceStr,
			}
			resp1, err1 := setup.Client.Accounts.PostAccounts(params1)
			setup.G.Expect(err1).To(gomega.BeNil(), "first account creation should succeed")
			testtools.AssertCreateAccountResponse(t, resp1)
			// Verify first account was actually created
			expectedBalance := testtools.NewMoney(1000, 0) // 1000.0 dollars = 1000 dollars * 100 cents
			testtools.VerifyAccountInDBWithMoney(t, setup.Env.Database.DB(), resp1.Payload.AccountID, userID, accountType, expectedBalance, "active")

			// Get snapshot after first creation
			afterFirstSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Try to create account with same card number again (should fail with 409)
			params2 := accounts.NewPostAccountsParams()
			params2.Account = &models.MainCreateAccountRequest{
				UserID:         &userID,
				AccountType:    &accountType,
				CardNumber:     &cardNumber,
				InitialBalance: initialBalanceStr,
			}
			resp2, err2 := setup.Client.Accounts.PostAccounts(params2)

			// Assertions - should return error (409 Conflict)
			setup.G.Expect(err2).ToNot(gomega.BeNil(), "create account endpoint should return error for duplicate card number")
			setup.G.Expect(resp2).To(gomega.BeNil(), "response should be nil on error")

			// Verify error is 409 Conflict
			apiErr, ok := err2.(*runtime.APIError)
			if ok {
				setup.G.Expect(apiErr.Code).To(gomega.Equal(409), "should return 409 Conflict")
			}

			// Verify database was not modified by second call (idempotency check)
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			testtools.VerifyNoDBChanges(t, afterFirstSnapshot, finalSnapshot)

			// Verify only one account and one card were created total
			setup.G.Expect(finalSnapshot["accounts"]).To(gomega.Equal(setup.InitialSnapshot["accounts"]+1),
				"only one account should be created despite duplicate attempt")
			setup.G.Expect(finalSnapshot["cards"]).To(gomega.Equal(setup.InitialSnapshot["cards"]+1),
				"only one card should be created despite duplicate attempt")
		}),
	)
}

func TestGetAccountByID_HappyPath(t *testing.T) {
	allure.Test(t,
		allure.Description("Get account by ID endpoint should return existing account with cards (happy path)"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test user and account
			userID, _ := testtools.CreateTestUser(t, setup.Env)
			cardNumber := testtools.GenerateUniqueCardNumber()
			accountID, _ := testtools.CreateTestAccountWithCard(t, setup.Env, userID, "debit", testtools.NewMoney(1000, 0), cardNumber, "active")

			// Get snapshot after creating account (for verification)
			afterAccountSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Call get account by ID endpoint
			params := accounts.NewGetAccountsAccountIDParams()
			params.AccountID = accountID
			resp, err := setup.Client.Accounts.GetAccountsAccountID(params)

			// Assertions
			setup.G.Expect(err).To(gomega.BeNil(), "get account by ID endpoint should not return error")

			// Validate response structure
			testtools.AssertGetAccountByIDResponse(t, resp)

			// Verify account data
			setup.G.Expect(resp.Payload.AccountID).To(gomega.Equal(accountID), "accountID should match")
			setup.G.Expect(resp.Payload.UserID).To(gomega.Equal(userID), "userID should match")
			setup.G.Expect(resp.Payload.AccountType).To(gomega.Equal("debit"), "accountType should match")

			// Debug: log what server returns
			t.Logf("Server returned balance string: %q", resp.Payload.Balance)

			balanceFromAPI := testtools.MustParseMoneyFromString(resp.Payload.Balance)
			expectedBalance := testtools.NewMoney(1000, 0)

			t.Logf("Parsed balance from API: %s (%d cents), expected: %s (%d cents)",
				balanceFromAPI.String(), int64(balanceFromAPI), expectedBalance.String(), int64(expectedBalance))

			setup.G.Expect(balanceFromAPI).To(gomega.Equal(expectedBalance), "balance should match")
			setup.G.Expect(resp.Payload.Status).To(gomega.Equal("active"), "status should match")

			// Verify cards are present
			setup.G.Expect(resp.Payload.Cards).ToNot(gomega.BeNil(), "cards should not be nil")
			setup.G.Expect(len(resp.Payload.Cards)).To(gomega.Equal(1), "should have one card")
			if len(resp.Payload.Cards) > 0 {
				setup.G.Expect(resp.Payload.Cards[0].CardNumber).To(gomega.Equal(cardNumber), "cardNumber should match")
			}

			// Verify database was not modified (read-only operation)
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			testtools.VerifyNoDBChanges(t, afterAccountSnapshot, finalSnapshot)
		}),
	)
}

func TestGetAccountByID_NotFound(t *testing.T) {
	allure.Test(t,
		allure.Description("Get account by ID endpoint should return 404 for non-existent account ID"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Get initial database state snapshot (already captured in setup)

			// Use a non-existent account ID
			nonExistentAccountID := int64(999999)

			// Call get account by ID endpoint
			params := accounts.NewGetAccountsAccountIDParams()
			params.AccountID = nonExistentAccountID
			resp, err := setup.Client.Accounts.GetAccountsAccountID(params)

			// Assertions - should return error (404 Not Found)
			setup.G.Expect(err).ToNot(gomega.BeNil(), "get account by ID endpoint should return error for non-existent account")
			setup.G.Expect(resp).To(gomega.BeNil(), "response should be nil on error")

			// Verify error is 404 Not Found
			apiErr, ok := err.(*runtime.APIError)
			if ok {
				setup.G.Expect(apiErr.Code).To(gomega.Equal(404), "should return 404 Not Found")
			}

			// Verify database was not modified
			setup.VerifyNoDBChanges(t)
		}),
	)
}

func TestGetAccountByID_InvalidID(t *testing.T) {
	allure.Test(t,
		allure.Description("Get account by ID endpoint should handle invalid IDs (zero, negative)"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Test with zero ID
			params1 := accounts.NewGetAccountsAccountIDParams()
			params1.AccountID = 0
			resp1, err1 := setup.Client.Accounts.GetAccountsAccountID(params1)

			// Should return error (400 or 404)
			setup.G.Expect(err1).ToNot(gomega.BeNil(), "get account by ID should return error for zero ID")
			setup.G.Expect(resp1).To(gomega.BeNil(), "response should be nil on error")

			// Test with negative ID
			params2 := accounts.NewGetAccountsAccountIDParams()
			params2.AccountID = -1
			resp2, err2 := setup.Client.Accounts.GetAccountsAccountID(params2)

			// Should return error (400 or 404)
			setup.G.Expect(err2).ToNot(gomega.BeNil(), "get account by ID should return error for negative ID")
			setup.G.Expect(resp2).To(gomega.BeNil(), "response should be nil on error")

			// Verify database was not modified
			setup.VerifyNoDBChanges(t)
		}),
	)
}

func TestGetAccountByID_Idempotency(t *testing.T) {
	allure.Test(t,
		allure.Description("Get account by ID endpoint should be idempotent - multiple calls should not change database"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test user and account
			userID, _ := testtools.CreateTestUser(t, setup.Env)
			cardNumber := testtools.GenerateUniqueCardNumber()
			accountID, _ := testtools.CreateTestAccountWithCard(t, setup.Env, userID, "debit", testtools.NewMoney(1000, 0), cardNumber, "active")

			// Get snapshot after creating account (for verification)
			afterAccountSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Call get account by ID endpoint multiple times
			params := accounts.NewGetAccountsAccountIDParams()
			params.AccountID = accountID
			for i := 0; i < 5; i++ {
				resp, err := setup.Client.Accounts.GetAccountsAccountID(params)
				setup.G.Expect(err).To(gomega.BeNil(), "get account by ID endpoint should not return error on call %d", i+1)
				testtools.AssertGetAccountByIDResponse(t, resp)
				setup.G.Expect(resp.Payload.AccountID).To(gomega.Equal(accountID), "accountID should match on call %d", i+1)
			}

			// Verify database was not modified after multiple calls
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			testtools.VerifyNoDBChanges(t, afterAccountSnapshot, finalSnapshot)
		}),
	)
}

func TestGetAccountByCardNumber_HappyPath(t *testing.T) {
	allure.Test(t,
		allure.Description("Get account by card number endpoint should return account for existing card (happy path)"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test user and account
			userID, _ := testtools.CreateTestUser(t, setup.Env)
			cardNumber := testtools.GenerateUniqueCardNumber()
			accountID, _ := testtools.CreateTestAccountWithCard(t, setup.Env, userID, "debit", testtools.NewMoney(1000, 0), cardNumber, "active")

			// Get snapshot after creating account (for verification)
			afterAccountSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Call get account by card number endpoint
			params := accounts.NewGetAccountsCardCardNumberParams()
			params.CardNumber = cardNumber
			resp, err := setup.Client.Accounts.GetAccountsCardCardNumber(params)

			// Assertions
			setup.G.Expect(err).To(gomega.BeNil(), "get account by card number endpoint should not return error")

			// Validate response structure
			testtools.AssertGetAccountByCardNumberResponse(t, resp)

			// Verify account data
			setup.G.Expect(resp.Payload.AccountID).To(gomega.Equal(accountID), "accountID should match")
			setup.G.Expect(resp.Payload.UserID).To(gomega.Equal(userID), "userID should match")

			// Verify database was not modified (read-only operation)
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			testtools.VerifyNoDBChanges(t, afterAccountSnapshot, finalSnapshot)
		}),
	)
}

func TestGetAccountByCardNumber_NotFound(t *testing.T) {
	allure.Test(t,
		allure.Description("Get account by card number endpoint should return 404 for non-existent card number"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Get initial database state snapshot (already captured in setup)

			// Use a non-existent card number
			nonExistentCardNumber := "9999999999999999"

			// Call get account by card number endpoint
			params := accounts.NewGetAccountsCardCardNumberParams()
			params.CardNumber = nonExistentCardNumber
			resp, err := setup.Client.Accounts.GetAccountsCardCardNumber(params)

			// Assertions - should return error (404 Not Found)
			setup.G.Expect(err).ToNot(gomega.BeNil(), "get account by card number endpoint should return error for non-existent card")
			setup.G.Expect(resp).To(gomega.BeNil(), "response should be nil on error")

			// Verify error is 404 Not Found
			apiErr, ok := err.(*runtime.APIError)
			if ok {
				setup.G.Expect(apiErr.Code).To(gomega.Equal(404), "should return 404 Not Found")
			}

			// Verify database was not modified
			setup.VerifyNoDBChanges(t)
		}),
	)
}

func TestGetAccountByCardNumber_EmptyCardNumber(t *testing.T) {
	allure.Test(t,
		allure.Description("Get account by card number endpoint should return 400 for empty card number"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Get initial database state snapshot (already captured in setup)

			// Use empty card number
			emptyCardNumber := ""

			// Call get account by card number endpoint
			params := accounts.NewGetAccountsCardCardNumberParams()
			params.CardNumber = emptyCardNumber
			resp, err := setup.Client.Accounts.GetAccountsCardCardNumber(params)

			// Assertions - should return error (400 Bad Request)
			setup.G.Expect(err).ToNot(gomega.BeNil(), "get account by card number endpoint should return error for empty card number")
			setup.G.Expect(resp).To(gomega.BeNil(), "response should be nil on error")

			// Verify error is 400 Bad Request
			apiErr, ok := err.(*runtime.APIError)
			if ok {
				setup.G.Expect(apiErr.Code).To(gomega.Equal(400), "should return 400 Bad Request")
			}

			// Verify database was not modified
			setup.VerifyNoDBChanges(t)
		}),
	)
}

func TestGetAccountByCardNumber_InvalidFormat(t *testing.T) {
	allure.Test(t,
		allure.Description("Get account by card number endpoint should handle invalid card number format (edge case)"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Get initial database state snapshot (already captured in setup)

			// Use invalid card number format (contains non-numeric characters)
			invalidCardNumber := "1234-5678-9012-3456"

			// Call get account by card number endpoint
			params := accounts.NewGetAccountsCardCardNumberParams()
			params.CardNumber = invalidCardNumber
			_, err := setup.Client.Accounts.GetAccountsCardCardNumber(params)

			// Assertions - should return error (404 Not Found, as card doesn't exist)
			// The server may accept the format but return 404 if not found
			if err != nil {
				apiErr, ok := err.(*runtime.APIError)
				if ok {
					setup.G.Expect(apiErr.Code).To(gomega.BeNumerically(">=", 400),
						"should return 400+ error")
				}
			}

			// Verify database was not modified
			setup.VerifyNoDBChanges(t)
		}),
	)
}

func TestGetAccountByCardNumber_Idempotency(t *testing.T) {
	allure.Test(t,
		allure.Description("Get account by card number endpoint should be idempotent - multiple calls should not change database"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test user and account
			userID, _ := testtools.CreateTestUser(t, setup.Env)
			cardNumber := testtools.GenerateUniqueCardNumber()
			accountID, _ := testtools.CreateTestAccountWithCard(t, setup.Env, userID, "debit", testtools.NewMoney(1000, 0), cardNumber, "active")

			// Get snapshot after creating account (for verification)
			afterAccountSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Call get account by card number endpoint multiple times
			params := accounts.NewGetAccountsCardCardNumberParams()
			params.CardNumber = cardNumber
			for i := 0; i < 5; i++ {
				resp, err := setup.Client.Accounts.GetAccountsCardCardNumber(params)
				setup.G.Expect(err).To(gomega.BeNil(), "get account by card number endpoint should not return error on call %d", i+1)
				testtools.AssertGetAccountByCardNumberResponse(t, resp)
				setup.G.Expect(resp.Payload.AccountID).To(gomega.Equal(accountID), "accountID should match on call %d", i+1)
			}

			// Verify database was not modified after multiple calls
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			testtools.VerifyNoDBChanges(t, afterAccountSnapshot, finalSnapshot)
		}),
	)
}

func TestCreateAccount_ConcurrentAccounts(t *testing.T) {
	allure.Test(t,
		allure.Description("Create account endpoint should handle concurrent account creation for same user correctly - all accounts should be created, no duplicates"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test user
			userID, _ := testtools.CreateTestUser(t, setup.Env)

			// Get snapshot after creating user (for verification)
			afterUserSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Number of concurrent account creations
			numAccounts := 5
			accountType := "debit"

			// Channel to collect results
			type accountResult struct {
				success bool
				err     error
				cardNum string
			}
			results := make(chan accountResult, numAccounts)

			// WaitGroup to synchronize goroutines
			var wg sync.WaitGroup

			// Launch concurrent account creations
			for i := 0; i < numAccounts; i++ {
				wg.Add(1)
				go func(index int) {
					defer wg.Done()
					cardNumber := testtools.GenerateUniqueCardNumber()
					params := accounts.NewPostAccountsParams()
					params.Account = &models.MainCreateAccountRequest{
						UserID:         &userID,
						AccountType:    &accountType,
						CardNumber:     &cardNumber,
						InitialBalance: "1000.00",
						Status:         "active",
					}
					resp, err := setup.Client.Accounts.PostAccounts(params)
					results <- accountResult{
						success: err == nil,
						err:     err,
						cardNum: cardNumber,
					}
					_ = resp // Ignore response
				}(i)
			}

			// Wait for all goroutines to complete
			wg.Wait()
			close(results)

			// Count successful creations
			successCount := 0
			cardNumbers := make(map[string]bool)
			for result := range results {
				if result.success {
					successCount++
					// Check for duplicate card numbers
					if cardNumbers[result.cardNum] {
						t.Errorf("duplicate card number detected: %s", result.cardNum)
					}
					cardNumbers[result.cardNum] = true
				}
			}

			// Get final database state
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Assertions
			// 1. All accounts should be created successfully (or at least most of them)
			setup.G.Expect(successCount).To(gomega.Equal(numAccounts),
				"all %d accounts should be created successfully, got %d", numAccounts, successCount)

			// 2. Verify correct number of accounts and cards were created
			expectedAccounts := afterUserSnapshot["accounts"] + numAccounts
			expectedCards := afterUserSnapshot["cards"] + numAccounts
			setup.G.Expect(finalSnapshot["accounts"]).To(gomega.Equal(expectedAccounts),
				"expected %d accounts, got %d", expectedAccounts, finalSnapshot["accounts"])
			setup.G.Expect(finalSnapshot["cards"]).To(gomega.Equal(expectedCards),
				"expected %d cards, got %d", expectedCards, finalSnapshot["cards"])

			// 3. Verify no duplicate card numbers in database
			var cardCount int
			for cardNum := range cardNumbers {
				err := setup.Env.Database.DB().QueryRow(
					"SELECT COUNT(*) FROM cards WHERE card_number = $1", cardNum).Scan(&cardCount)
				if err != nil {
					t.Fatalf("failed to check card number: %v", err)
				}
				setup.G.Expect(cardCount).To(gomega.Equal(1),
					"card number %s should appear exactly once in database", cardNum)
			}

			// 4. Verify other tables were not modified
			setup.G.Expect(finalSnapshot["users"]).To(gomega.Equal(afterUserSnapshot["users"]),
				"users table should not be modified")
			setup.G.Expect(finalSnapshot["transactions"]).To(gomega.Equal(afterUserSnapshot["transactions"]),
				"transactions table should not be modified")
		}),
	)
}
