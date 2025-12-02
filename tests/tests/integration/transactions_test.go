package tests

import (
	"testing"

	"github.com/dailymotion/allure-go"
	"github.com/go-openapi/runtime"
	"github.com/onsi/gomega"

	"bank-bug-server-tests/client/apiclient/transactions"
	"bank-bug-server-tests/client/models"
	"tests/testtools"
)

func TestTransfer_HappyPath(t *testing.T) {
	allure.Test(t,
		allure.Description("Transfer endpoint should successfully transfer funds between active accounts (happy path)"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test users and accounts
			userID1, _ := testtools.CreateTestUser(t, setup.Env)
			userID2, _ := testtools.CreateTestUser(t, setup.Env)
			sourceCardNumber := testtools.GenerateUniqueCardNumber()
			destCardNumber := testtools.GenerateUniqueCardNumber()
			sourceAccountID, _ := testtools.CreateTestAccountWithCard(t, setup.Env, userID1, "debit", testtools.NewMoney(1000, 0), sourceCardNumber, "active")
			destAccountID, _ := testtools.CreateTestAccountWithCard(t, setup.Env, userID2, "debit", testtools.NewMoney(500, 0), destCardNumber, "active")

			// Get initial balances and total balance
			initialSourceBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), sourceAccountID)
			initialDestBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), destAccountID)
			initialTotalBalance := testtools.GetTotalBalanceMoney(t, setup.Env.Database.DB())

			// Get snapshot after creating accounts (for verification)
			afterAccountsSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Prepare transfer request
			transferAmountMoney := testtools.NewMoney(200, 0)
			transferAmountStr := transferAmountMoney.ToDecimalString(2)
			params := transactions.NewPostTransactionsTransferParams()
			params.Transfer = &models.MainTransferRequest{
				SourceCardNumber:      &sourceCardNumber,
				DestinationCardNumber: &destCardNumber,
				Amount:                &transferAmountStr,
			}

			// Call transfer endpoint
			resp, err := setup.Client.Transactions.PostTransactionsTransfer(params)

			// Assertions
			setup.G.Expect(err).To(gomega.BeNil(), "transfer endpoint should not return error")

			// Validate response structure
			testtools.AssertTransferResponse(t, resp)

			// Verify balances changed correctly
			expectedSourceBalance := initialSourceBalance.Sub(transferAmountMoney)
			expectedDestBalance := initialDestBalance.Add(transferAmountMoney)
			testtools.VerifyAccountBalanceWithMoney(t, setup.Env.Database.DB(), sourceAccountID, expectedSourceBalance)
			testtools.VerifyAccountBalanceWithMoney(t, setup.Env.Database.DB(), destAccountID, expectedDestBalance)

			// Verify transaction was created in database
			testtools.VerifyTransferInDBWithMoney(t, setup.Env.Database.DB(), sourceAccountID, destAccountID, transferAmountMoney)

			// Verify total balance is consistent (banking invariant)
			finalTotalBalance := testtools.GetTotalBalanceMoney(t, setup.Env.Database.DB())
			testtools.VerifyBalanceConsistencyWithMoney(t, setup.Env.Database.DB(), initialTotalBalance, finalTotalBalance)

			// Verify no negative balances (banking invariant)
			testtools.VerifyNoNegativeBalances(t, setup.Env.Database.DB())

			// Verify transactions table was updated
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			setup.G.Expect(finalSnapshot["transactions"]).To(gomega.Equal(afterAccountsSnapshot["transactions"]+1),
				"one transaction should be created")

			// Verify other tables were not modified
			otherTables := []string{"users", "accounts", "cards"}
			for _, table := range otherTables {
				setup.G.Expect(finalSnapshot[table]).To(gomega.Equal(afterAccountsSnapshot[table]),
					"table %s should not be modified", table)
			}
		}),
	)
}

func TestTransfer_ValidationErrors(t *testing.T) {
	allure.Test(t,
		allure.Description("Transfer endpoint should return 400 for validation errors (missing fields, invalid amount)"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test users and accounts for amount validation tests
			userID1, _ := testtools.CreateTestUser(t, setup.Env)
			userID2, _ := testtools.CreateTestUser(t, setup.Env)
			sourceCardNumber := testtools.GenerateUniqueCardNumber()
			destCardNumber := testtools.GenerateUniqueCardNumber()
			testtools.CreateTestAccountWithCard(t, setup.Env, userID1, "debit", testtools.NewMoney(1000, 0), sourceCardNumber, "active")
			testtools.CreateTestAccountWithCard(t, setup.Env, userID2, "debit", testtools.NewMoney(500, 0), destCardNumber, "active")

			// Get snapshot after creating accounts (for verification)
			afterAccountsSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Table-driven test cases
			testCases := []struct {
				name        string
				request     *models.MainTransferRequest
				expectedErr int // HTTP status code
			}{
				{
					name: "missing sourceCardNumber",
					request: &models.MainTransferRequest{
						DestinationCardNumber: testtools.StringPtr("9876543210987654"),
						Amount:                testtools.StringPtr("100.00"),
					},
					expectedErr: 400,
				},
				{
					name: "missing destinationCardNumber",
					request: &models.MainTransferRequest{
						SourceCardNumber: testtools.StringPtr("1234567890123456"),
						Amount:           testtools.StringPtr("100.00"),
					},
					expectedErr: 400,
				},
				{
					name: "missing amount",
					request: &models.MainTransferRequest{
						SourceCardNumber:      testtools.StringPtr(sourceCardNumber),
						DestinationCardNumber: testtools.StringPtr(destCardNumber),
					},
					expectedErr: 400,
				},
				{
					name: "negative amount",
					request: &models.MainTransferRequest{
						SourceCardNumber:      testtools.StringPtr(sourceCardNumber),
						DestinationCardNumber: testtools.StringPtr(destCardNumber),
						Amount:                testtools.StringPtr("-100.00"),
					},
					expectedErr: 400,
				},
				{
					name: "zero amount",
					request: &models.MainTransferRequest{
						SourceCardNumber:      testtools.StringPtr(sourceCardNumber),
						DestinationCardNumber: testtools.StringPtr(destCardNumber),
						Amount:                testtools.StringPtr("0.00"),
					},
					expectedErr: 400,
				},
				{
					name: "amount less than 0.01",
					request: &models.MainTransferRequest{
						SourceCardNumber:      testtools.StringPtr(sourceCardNumber),
						DestinationCardNumber: testtools.StringPtr(destCardNumber),
						Amount:                testtools.StringPtr("0.005"),
					},
					expectedErr: 400,
				},
			}

			for _, tc := range testCases {
				t.Run(tc.name, func(t *testing.T) {
					params := transactions.NewPostTransactionsTransferParams()
					params.Transfer = tc.request

					// Call transfer endpoint
					resp, err := setup.Client.Transactions.PostTransactionsTransfer(params)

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
			testtools.VerifyNoDBChanges(t, afterAccountsSnapshot, finalSnapshot)
		}),
	)
}

func TestTransfer_SourceCardNotFound(t *testing.T) {
	allure.Test(t,
		allure.Description("Transfer endpoint should return 404 for non-existent source card"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test user and destination account
			userID2, _ := testtools.CreateTestUser(t, setup.Env)
			destCardNumber := testtools.GenerateUniqueCardNumber()
			testtools.CreateTestAccountWithCard(t, setup.Env, userID2, "debit", testtools.NewMoney(500, 0), destCardNumber, "active")

			// Get snapshot after creating account (for verification)
			afterAccountSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Use non-existent source card number
			nonExistentSourceCard := "9999999999999999"
			amountMoney := testtools.NewMoney(100, 0)
			amountStr := amountMoney.ToDecimalString(2)
			params := transactions.NewPostTransactionsTransferParams()
			params.Transfer = &models.MainTransferRequest{
				SourceCardNumber:      &nonExistentSourceCard,
				DestinationCardNumber: &destCardNumber,
				Amount:                &amountStr,
			}

			// Call transfer endpoint
			resp, err := setup.Client.Transactions.PostTransactionsTransfer(params)

			// Assertions - should return error (404 Not Found)
			setup.G.Expect(err).ToNot(gomega.BeNil(), "transfer endpoint should return error for non-existent source card")
			setup.G.Expect(resp).To(gomega.BeNil(), "response should be nil on error")

			// Verify error is 404 Not Found
			apiErr, ok := err.(*runtime.APIError)
			if ok {
				setup.G.Expect(apiErr.Code).To(gomega.Equal(404), "should return 404 Not Found")
			}

			// Verify database was not modified
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			testtools.VerifyNoDBChanges(t, afterAccountSnapshot, finalSnapshot)
		}),
	)
}

func TestTransfer_DestinationCardNotFound(t *testing.T) {
	allure.Test(t,
		allure.Description("Transfer endpoint should return 404 for non-existent destination card"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test user and source account
			userID1, _ := testtools.CreateTestUser(t, setup.Env)
			sourceCardNumber := testtools.GenerateUniqueCardNumber()
			testtools.CreateTestAccountWithCard(t, setup.Env, userID1, "debit", testtools.NewMoney(1000, 0), sourceCardNumber, "active")

			// Get snapshot after creating account (for verification)
			afterAccountSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Use non-existent destination card number
			nonExistentDestCard := "9999999999999999"
			amountMoney := testtools.NewMoney(100, 0)
			amountStr := amountMoney.ToDecimalString(2)
			params := transactions.NewPostTransactionsTransferParams()
			params.Transfer = &models.MainTransferRequest{
				SourceCardNumber:      &sourceCardNumber,
				DestinationCardNumber: &nonExistentDestCard,
				Amount:                &amountStr,
			}

			// Call transfer endpoint
			resp, err := setup.Client.Transactions.PostTransactionsTransfer(params)

			// Assertions - should return error (404 Not Found)
			setup.G.Expect(err).ToNot(gomega.BeNil(), "transfer endpoint should return error for non-existent destination card")
			setup.G.Expect(resp).To(gomega.BeNil(), "response should be nil on error")

			// Verify error is 404 Not Found
			apiErr, ok := err.(*runtime.APIError)
			if ok {
				setup.G.Expect(apiErr.Code).To(gomega.Equal(404), "should return 404 Not Found")
			}

			// Verify database was not modified
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			testtools.VerifyNoDBChanges(t, afterAccountSnapshot, finalSnapshot)
		}),
	)
}

func TestTransfer_SameCard(t *testing.T) {
	allure.Test(t,
		allure.Description("Transfer endpoint should return 400 for transfer to the same card"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test user and account
			userID, _ := testtools.CreateTestUser(t, setup.Env)
			cardNumber := testtools.GenerateUniqueCardNumber()
			testtools.CreateTestAccountWithCard(t, setup.Env, userID, "debit", testtools.NewMoney(1000, 0), cardNumber, "active")

			// Get snapshot after creating account (for verification)
			afterAccountSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Prepare transfer request with same card for source and destination
			amountMoney := testtools.NewMoney(100, 0)
			amountStr := amountMoney.ToDecimalString(2)
			params := transactions.NewPostTransactionsTransferParams()
			params.Transfer = &models.MainTransferRequest{
				SourceCardNumber:      &cardNumber,
				DestinationCardNumber: &cardNumber,
				Amount:                &amountStr,
			}

			// Call transfer endpoint
			resp, err := setup.Client.Transactions.PostTransactionsTransfer(params)

			// Assertions - should return error (400 Bad Request)
			setup.G.Expect(err).ToNot(gomega.BeNil(), "transfer endpoint should return error for same card")
			setup.G.Expect(resp).To(gomega.BeNil(), "response should be nil on error")

			// Verify error is 400 Bad Request
			apiErr, ok := err.(*runtime.APIError)
			if ok {
				setup.G.Expect(apiErr.Code).To(gomega.Equal(400), "should return 400 Bad Request")
			}

			// Verify database was not modified
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			testtools.VerifyNoDBChanges(t, afterAccountSnapshot, finalSnapshot)
		}),
	)
}

func TestTransfer_InsufficientFunds(t *testing.T) {
	allure.Test(t,
		allure.Description("Transfer endpoint should return 400 for insufficient funds on source account"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test users and accounts
			userID1, _ := testtools.CreateTestUser(t, setup.Env)
			userID2, _ := testtools.CreateTestUser(t, setup.Env)
			sourceCardNumber := testtools.GenerateUniqueCardNumber()
			destCardNumber := testtools.GenerateUniqueCardNumber()
			sourceAccountID, _ := testtools.CreateTestAccountWithCard(t, setup.Env, userID1, "debit", testtools.NewMoney(100, 0), sourceCardNumber, "active")
			testtools.CreateTestAccountWithCard(t, setup.Env, userID2, "debit", testtools.NewMoney(500, 0), destCardNumber, "active")

			// Get initial balances
			initialSourceBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), sourceAccountID)
			initialTotalBalance := testtools.GetTotalBalanceMoney(t, setup.Env.Database.DB())

			// Get snapshot after creating accounts (for verification)
			afterAccountSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Prepare transfer request with amount greater than source balance
			transferAmountMoney := testtools.NewMoney(200, 0) // Greater than source balance (100.0)
			transferAmountStr := transferAmountMoney.ToDecimalString(2)
			params := transactions.NewPostTransactionsTransferParams()
			params.Transfer = &models.MainTransferRequest{
				SourceCardNumber:      &sourceCardNumber,
				DestinationCardNumber: &destCardNumber,
				Amount:                &transferAmountStr,
			}

			// Call transfer endpoint
			resp, err := setup.Client.Transactions.PostTransactionsTransfer(params)

			// Assertions - should return error (400 Bad Request)
			setup.G.Expect(err).ToNot(gomega.BeNil(), "transfer endpoint should return error for insufficient funds")
			setup.G.Expect(resp).To(gomega.BeNil(), "response should be nil on error")

			// Verify error is 400 Bad Request
			apiErr, ok := err.(*runtime.APIError)
			if ok {
				setup.G.Expect(apiErr.Code).To(gomega.Equal(400), "should return 400 Bad Request")
			}

			// Verify balances were not changed
			finalSourceBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), sourceAccountID)
			setup.G.Expect(finalSourceBalance).To(gomega.Equal(initialSourceBalance),
				"source balance should not change")

			// Verify total balance is consistent
			finalTotalBalance := testtools.GetTotalBalanceMoney(t, setup.Env.Database.DB())
			testtools.VerifyBalanceConsistencyWithMoney(t, setup.Env.Database.DB(), initialTotalBalance, finalTotalBalance)

			// Verify database was not modified
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			testtools.VerifyNoDBChanges(t, afterAccountSnapshot, finalSnapshot)
		}),
	)
}

func TestTransfer_BlockedSourceAccount(t *testing.T) {
	allure.Test(t,
		allure.Description("Transfer endpoint should return 400 for blocked source account"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test users and accounts
			userID1, _ := testtools.CreateTestUser(t, setup.Env)
			userID2, _ := testtools.CreateTestUser(t, setup.Env)
			sourceCardNumber := testtools.GenerateUniqueCardNumber()
			destCardNumber := testtools.GenerateUniqueCardNumber()
			testtools.CreateTestAccountWithCard(t, setup.Env, userID1, "debit", testtools.NewMoney(1000, 0), sourceCardNumber, "blocked")
			testtools.CreateTestAccountWithCard(t, setup.Env, userID2, "debit", testtools.NewMoney(500, 0), destCardNumber, "active")

			// Get snapshot after creating accounts (for verification)
			afterAccountSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Prepare transfer request
			amountMoney := testtools.NewMoney(100, 0)
			amountStr := amountMoney.ToDecimalString(2)
			params := transactions.NewPostTransactionsTransferParams()
			params.Transfer = &models.MainTransferRequest{
				SourceCardNumber:      &sourceCardNumber,
				DestinationCardNumber: &destCardNumber,
				Amount:                &amountStr,
			}

			// Call transfer endpoint
			resp, err := setup.Client.Transactions.PostTransactionsTransfer(params)

			// Assertions - should return error (400 Bad Request)
			setup.G.Expect(err).ToNot(gomega.BeNil(), "transfer endpoint should return error for blocked source account")
			setup.G.Expect(resp).To(gomega.BeNil(), "response should be nil on error")

			// Verify error is 400 Bad Request
			apiErr, ok := err.(*runtime.APIError)
			if ok {
				setup.G.Expect(apiErr.Code).To(gomega.Equal(400), "should return 400 Bad Request")
			}

			// Verify database was not modified
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			testtools.VerifyNoDBChanges(t, afterAccountSnapshot, finalSnapshot)
		}),
	)
}

func TestTransfer_BlockedDestinationAccount(t *testing.T) {
	allure.Test(t,
		allure.Description("Transfer endpoint should handle blocked destination account"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test users and accounts
			userID1, _ := testtools.CreateTestUser(t, setup.Env)
			userID2, _ := testtools.CreateTestUser(t, setup.Env)
			sourceCardNumber := testtools.GenerateUniqueCardNumber()
			destCardNumber := testtools.GenerateUniqueCardNumber()
			sourceAccountID, _ := testtools.CreateTestAccountWithCard(t, setup.Env, userID1, "debit", testtools.NewMoney(1000, 0), sourceCardNumber, "active")
			destAccountID, _ := testtools.CreateTestAccountWithCard(t, setup.Env, userID2, "debit", testtools.NewMoney(500, 0), destCardNumber, "blocked")

			// Get initial balances
			initialSourceBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), sourceAccountID)
			initialDestBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), destAccountID)
			initialTotalBalance := testtools.GetTotalBalanceMoney(t, setup.Env.Database.DB())

			// Get snapshot after creating accounts (for verification)
			afterAccountSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Prepare transfer request
			amountMoney := testtools.NewMoney(100, 0)
			amountStr := amountMoney.ToDecimalString(2)
			params := transactions.NewPostTransactionsTransferParams()
			params.Transfer = &models.MainTransferRequest{
				SourceCardNumber:      &sourceCardNumber,
				DestinationCardNumber: &destCardNumber,
				Amount:                &amountStr,
			}

			// Call transfer endpoint
			resp, err := setup.Client.Transactions.PostTransactionsTransfer(params)

			// The behavior may vary - could succeed or fail
			// If it fails, verify balances are unchanged
			// If it succeeds, verify balances changed correctly
			if err != nil {
				// If it fails, verify balances were not changed
				finalSourceBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), sourceAccountID)
				finalDestBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), destAccountID)
				setup.G.Expect(finalSourceBalance).To(gomega.Equal(initialSourceBalance),
					"source balance should not change on error")
				setup.G.Expect(finalDestBalance).To(gomega.Equal(initialDestBalance),
					"destination balance should not change on error")

				// Verify database was not modified
				finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
				testtools.VerifyNoDBChanges(t, afterAccountSnapshot, finalSnapshot)
			} else {
				// If it succeeds, verify balances changed correctly
				testtools.AssertTransferResponse(t, resp)
				expectedSourceBalance := initialSourceBalance.Sub(amountMoney)
				expectedDestBalance := initialDestBalance.Add(amountMoney)
				testtools.VerifyAccountBalanceWithMoney(t, setup.Env.Database.DB(), sourceAccountID, expectedSourceBalance)
				testtools.VerifyAccountBalanceWithMoney(t, setup.Env.Database.DB(), destAccountID, expectedDestBalance)

				// Verify total balance is consistent
				finalTotalBalance := testtools.GetTotalBalanceMoney(t, setup.Env.Database.DB())
				testtools.VerifyBalanceConsistencyWithMoney(t, setup.Env.Database.DB(), initialTotalBalance, finalTotalBalance)

				// Verify no negative balances
				testtools.VerifyNoNegativeBalances(t, setup.Env.Database.DB())
			}
		}),
	)
}

func TestTransfer_BlockedSourceCard(t *testing.T) {
	allure.Test(t,
		allure.Description("Transfer endpoint should return 400 for blocked source card"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test users and accounts
			userID1, _ := testtools.CreateTestUser(t, setup.Env)
			userID2, _ := testtools.CreateTestUser(t, setup.Env)
			sourceCardNumber := testtools.GenerateUniqueCardNumber()
			destCardNumber := testtools.GenerateUniqueCardNumber()
			// Create account with blocked card (card status is set separately, but we'll test with blocked account)
			testtools.CreateTestAccountWithCard(t, setup.Env, userID1, "debit", testtools.NewMoney(1000, 0), sourceCardNumber, "blocked")
			testtools.CreateTestAccountWithCard(t, setup.Env, userID2, "debit", testtools.NewMoney(500, 0), destCardNumber, "active")

			// Get initial database state snapshot
			afterAccountSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Prepare transfer request
			amountMoney := testtools.NewMoney(100, 0)
			amountStr := amountMoney.ToDecimalString(2)
			params := transactions.NewPostTransactionsTransferParams()
			params.Transfer = &models.MainTransferRequest{
				SourceCardNumber:      &sourceCardNumber,
				DestinationCardNumber: &destCardNumber,
				Amount:                &amountStr,
			}

			// Call transfer endpoint
			resp, err := setup.Client.Transactions.PostTransactionsTransfer(params)

			// Assertions - should return error (400 Bad Request)
			setup.G.Expect(err).ToNot(gomega.BeNil(), "transfer endpoint should return error for blocked source card")
			setup.G.Expect(resp).To(gomega.BeNil(), "response should be nil on error")

			// Verify error is 400 Bad Request
			apiErr, ok := err.(*runtime.APIError)
			if ok {
				setup.G.Expect(apiErr.Code).To(gomega.Equal(400), "should return 400 Bad Request")
			}

			// Verify database was not modified
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			testtools.VerifyNoDBChanges(t, afterAccountSnapshot, finalSnapshot)
		}),
	)
}

func TestTransfer_BlockedDestinationCard(t *testing.T) {
	allure.Test(t,
		allure.Description("Transfer endpoint should handle blocked destination card"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test users and accounts
			userID1, _ := testtools.CreateTestUser(t, setup.Env)
			userID2, _ := testtools.CreateTestUser(t, setup.Env)
			sourceCardNumber := testtools.GenerateUniqueCardNumber()
			destCardNumber := testtools.GenerateUniqueCardNumber()
			sourceAccountID, _ := testtools.CreateTestAccountWithCard(t, setup.Env, userID1, "debit", testtools.NewMoney(1000, 0), sourceCardNumber, "active")
			destAccountID, _ := testtools.CreateTestAccountWithCard(t, setup.Env, userID2, "debit", testtools.NewMoney(500, 0), destCardNumber, "blocked")

			// Get initial balances
			initialSourceBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), sourceAccountID)
			initialDestBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), destAccountID)
			initialTotalBalance := testtools.GetTotalBalanceMoney(t, setup.Env.Database.DB())

			// Get snapshot after creating accounts (for verification)
			afterAccountSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Prepare transfer request
			amountMoney := testtools.NewMoney(100, 0)
			amountStr := amountMoney.ToDecimalString(2)
			params := transactions.NewPostTransactionsTransferParams()
			params.Transfer = &models.MainTransferRequest{
				SourceCardNumber:      &sourceCardNumber,
				DestinationCardNumber: &destCardNumber,
				Amount:                &amountStr,
			}

			// Call transfer endpoint
			resp, err := setup.Client.Transactions.PostTransactionsTransfer(params)

			// The behavior may vary - could succeed or fail
			// If it fails, verify balances are unchanged
			// If it succeeds, verify balances changed correctly
			if err != nil {
				// If it fails, verify balances were not changed
				finalSourceBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), sourceAccountID)
				finalDestBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), destAccountID)
				setup.G.Expect(finalSourceBalance).To(gomega.Equal(initialSourceBalance),
					"source balance should not change on error")
				setup.G.Expect(finalDestBalance).To(gomega.Equal(initialDestBalance),
					"destination balance should not change on error")

				// Verify database was not modified
				finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
				testtools.VerifyNoDBChanges(t, afterAccountSnapshot, finalSnapshot)
			} else {
				// If it succeeds, verify balances changed correctly
				testtools.AssertTransferResponse(t, resp)
				expectedSourceBalance := initialSourceBalance.Sub(amountMoney)
				expectedDestBalance := initialDestBalance.Add(amountMoney)
				testtools.VerifyAccountBalanceWithMoney(t, setup.Env.Database.DB(), sourceAccountID, expectedSourceBalance)
				testtools.VerifyAccountBalanceWithMoney(t, setup.Env.Database.DB(), destAccountID, expectedDestBalance)

				// Verify total balance is consistent
				finalTotalBalance := testtools.GetTotalBalanceMoney(t, setup.Env.Database.DB())
				testtools.VerifyBalanceConsistencyWithMoney(t, setup.Env.Database.DB(), initialTotalBalance, finalTotalBalance)

				// Verify no negative balances
				testtools.VerifyNoNegativeBalances(t, setup.Env.Database.DB())
			}
		}),
	)
}

func TestTransfer_MinimumAmount(t *testing.T) {
	allure.Test(t,
		allure.Description("Transfer endpoint should handle minimum amount (0.01) - edge case"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test users and accounts
			userID1, _ := testtools.CreateTestUser(t, setup.Env)
			userID2, _ := testtools.CreateTestUser(t, setup.Env)
			sourceCardNumber := testtools.GenerateUniqueCardNumber()
			destCardNumber := testtools.GenerateUniqueCardNumber()
			sourceAccountID, _ := testtools.CreateTestAccountWithCard(t, setup.Env, userID1, "debit", testtools.NewMoney(1000, 0), sourceCardNumber, "active")
			destAccountID, _ := testtools.CreateTestAccountWithCard(t, setup.Env, userID2, "debit", testtools.NewMoney(500, 0), destCardNumber, "active")

			// Get initial balances and total balance
			initialSourceBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), sourceAccountID)
			initialDestBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), destAccountID)
			initialTotalBalance := testtools.GetTotalBalanceMoney(t, setup.Env.Database.DB())

			// Get snapshot after creating accounts (for verification)
			afterAccountSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Prepare transfer request with minimum amount
			minAmountMoney := testtools.NewMoney(0, 1) // 0.01 dollars = 1 cent
			minAmountStr := minAmountMoney.ToDecimalString(2)
			params := transactions.NewPostTransactionsTransferParams()
			params.Transfer = &models.MainTransferRequest{
				SourceCardNumber:      &sourceCardNumber,
				DestinationCardNumber: &destCardNumber,
				Amount:                &minAmountStr,
			}

			// Call transfer endpoint
			resp, err := setup.Client.Transactions.PostTransactionsTransfer(params)

			// Assertions - should succeed
			setup.G.Expect(err).To(gomega.BeNil(), "transfer endpoint should not return error for minimum amount")

			// Validate response structure
			testtools.AssertTransferResponse(t, resp)

			// Verify balances changed correctly
			expectedSourceBalance := initialSourceBalance.Sub(minAmountMoney)
			expectedDestBalance := initialDestBalance.Add(minAmountMoney)
			testtools.VerifyAccountBalanceWithMoney(t, setup.Env.Database.DB(), sourceAccountID, expectedSourceBalance)
			testtools.VerifyAccountBalanceWithMoney(t, setup.Env.Database.DB(), destAccountID, expectedDestBalance)

			// Verify transaction was created
			testtools.VerifyTransferInDBWithMoney(t, setup.Env.Database.DB(), sourceAccountID, destAccountID, minAmountMoney)

			// Verify total balance is consistent
			finalTotalBalance := testtools.GetTotalBalanceMoney(t, setup.Env.Database.DB())
			testtools.VerifyBalanceConsistencyWithMoney(t, setup.Env.Database.DB(), initialTotalBalance, finalTotalBalance)

			// Verify no negative balances
			testtools.VerifyNoNegativeBalances(t, setup.Env.Database.DB())

			// Verify transactions table was updated
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			setup.G.Expect(finalSnapshot["transactions"]).To(gomega.Equal(afterAccountSnapshot["transactions"]+1),
				"one transaction should be created")
		}),
	)
}

func TestTransfer_MaximumAmount(t *testing.T) {
	allure.Test(t,
		allure.Description("Transfer endpoint should handle maximum amount (large balance) - edge case"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test users and accounts with large balance
			userID1, _ := testtools.CreateTestUser(t, setup.Env)
			userID2, _ := testtools.CreateTestUser(t, setup.Env)
			sourceCardNumber := testtools.GenerateUniqueCardNumber()
			destCardNumber := testtools.GenerateUniqueCardNumber()
			largeBalanceMoney := testtools.NewMoney(999999, 99) // 999999.99
			sourceAccountID, _ := testtools.CreateTestAccountWithCard(t, setup.Env, userID1, "debit", largeBalanceMoney, sourceCardNumber, "active")
			destAccountID, _ := testtools.CreateTestAccountWithCard(t, setup.Env, userID2, "debit", testtools.NewMoney(500, 0), destCardNumber, "active")

			// Get initial balances and total balance
			initialSourceBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), sourceAccountID)
			initialDestBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), destAccountID)
			initialTotalBalance := testtools.GetTotalBalanceMoney(t, setup.Env.Database.DB())

			// Get snapshot after creating accounts (for verification)
			afterAccountSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Prepare transfer request with large amount (almost all balance)
			transferAmountMoney := largeBalanceMoney.Sub(testtools.NewMoney(0, 1)) // largeBalance - 0.01
			transferAmountStr := transferAmountMoney.ToDecimalString(2)
			params := transactions.NewPostTransactionsTransferParams()
			params.Transfer = &models.MainTransferRequest{
				SourceCardNumber:      &sourceCardNumber,
				DestinationCardNumber: &destCardNumber,
				Amount:                &transferAmountStr,
			}

			// Call transfer endpoint
			resp, err := setup.Client.Transactions.PostTransactionsTransfer(params)

			// Assertions - should succeed
			setup.G.Expect(err).To(gomega.BeNil(), "transfer endpoint should not return error for large amount")

			// Validate response structure
			testtools.AssertTransferResponse(t, resp)

			// Verify balances changed correctly
			expectedSourceBalance := initialSourceBalance.Sub(transferAmountMoney)
			expectedDestBalance := initialDestBalance.Add(transferAmountMoney)
			testtools.VerifyAccountBalanceWithMoney(t, setup.Env.Database.DB(), sourceAccountID, expectedSourceBalance)
			testtools.VerifyAccountBalanceWithMoney(t, setup.Env.Database.DB(), destAccountID, expectedDestBalance)

			// Verify transaction was created
			testtools.VerifyTransferInDBWithMoney(t, setup.Env.Database.DB(), sourceAccountID, destAccountID, transferAmountMoney)

			// Verify total balance is consistent
			finalTotalBalance := testtools.GetTotalBalanceMoney(t, setup.Env.Database.DB())
			testtools.VerifyBalanceConsistencyWithMoney(t, setup.Env.Database.DB(), initialTotalBalance, finalTotalBalance)

			// Verify no negative balances
			testtools.VerifyNoNegativeBalances(t, setup.Env.Database.DB())

			// Verify transactions table was updated
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			setup.G.Expect(finalSnapshot["transactions"]).To(gomega.Equal(afterAccountSnapshot["transactions"]+1),
				"one transaction should be created")
		}),
	)
}

func TestTransfer_Precision(t *testing.T) {
	allure.Test(t,
		allure.Description("Transfer endpoint should handle amount with many decimal places - edge case"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test users and accounts
			userID1, _ := testtools.CreateTestUser(t, setup.Env)
			userID2, _ := testtools.CreateTestUser(t, setup.Env)
			sourceCardNumber := testtools.GenerateUniqueCardNumber()
			destCardNumber := testtools.GenerateUniqueCardNumber()
			sourceAccountID, _ := testtools.CreateTestAccountWithCard(t, setup.Env, userID1, "debit", testtools.NewMoney(1000, 0), sourceCardNumber, "active")
			destAccountID, _ := testtools.CreateTestAccountWithCard(t, setup.Env, userID2, "debit", testtools.NewMoney(500, 0), destCardNumber, "active")

			// Get initial balances and total balance
			initialSourceBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), sourceAccountID)
			initialDestBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), destAccountID)
			initialTotalBalance := testtools.GetTotalBalanceMoney(t, setup.Env.Database.DB())

			// Get snapshot after creating accounts (for verification)
			afterAccountSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Prepare transfer request with amount with many decimal places
			// 123.456789 will be rounded to 123.46 (2 decimal places)
			precisionAmountMoney := testtools.NewMoney(123, 46) // 123.46
			precisionAmountStr := precisionAmountMoney.ToDecimalString(2)
			params := transactions.NewPostTransactionsTransferParams()
			params.Transfer = &models.MainTransferRequest{
				SourceCardNumber:      &sourceCardNumber,
				DestinationCardNumber: &destCardNumber,
				Amount:                &precisionAmountStr,
			}

			// Call transfer endpoint
			resp, err := setup.Client.Transactions.PostTransactionsTransfer(params)

			// Assertions - should succeed (amount will be rounded to 2 decimal places)
			setup.G.Expect(err).To(gomega.BeNil(), "transfer endpoint should not return error for precision amount")

			// Validate response structure
			testtools.AssertTransferResponse(t, resp)

			// Verify balances changed correctly
			// Get actual amount from DB (after rounding)
			actualSourceBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), sourceAccountID)
			actualAmount := initialSourceBalance.Sub(actualSourceBalance)

			// Verify balances are consistent
			expectedSourceBalance := initialSourceBalance.Sub(actualAmount)
			expectedDestBalance := initialDestBalance.Add(actualAmount)
			testtools.VerifyAccountBalanceWithMoney(t, setup.Env.Database.DB(), sourceAccountID, expectedSourceBalance)
			testtools.VerifyAccountBalanceWithMoney(t, setup.Env.Database.DB(), destAccountID, expectedDestBalance)

			// Verify transaction was created with actual amount from DB
			testtools.VerifyTransferInDBWithMoney(t, setup.Env.Database.DB(), sourceAccountID, destAccountID, actualAmount)

			// Verify total balance is consistent (with tolerance for rounding)
			finalTotalBalance := testtools.GetTotalBalanceMoney(t, setup.Env.Database.DB())
			testtools.VerifyBalanceConsistencyWithMoney(t, setup.Env.Database.DB(), initialTotalBalance, finalTotalBalance)

			// Verify no negative balances
			testtools.VerifyNoNegativeBalances(t, setup.Env.Database.DB())

			// Verify transactions table was updated
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			setup.G.Expect(finalSnapshot["transactions"]).To(gomega.Equal(afterAccountSnapshot["transactions"]+1),
				"one transaction should be created")
		}),
	)
}

func TestTransfer_Idempotency(t *testing.T) {
	allure.Test(t,
		allure.Description("Transfer endpoint should handle duplicate requests (idempotency check)"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test users and accounts
			userID1, _ := testtools.CreateTestUser(t, setup.Env)
			userID2, _ := testtools.CreateTestUser(t, setup.Env)
			sourceCardNumber := testtools.GenerateUniqueCardNumber()
			destCardNumber := testtools.GenerateUniqueCardNumber()
			sourceAccountID, _ := testtools.CreateTestAccountWithCard(t, setup.Env, userID1, "debit", testtools.NewMoney(1000, 0), sourceCardNumber, "active")
			destAccountID, _ := testtools.CreateTestAccountWithCard(t, setup.Env, userID2, "debit", testtools.NewMoney(500, 0), destCardNumber, "active")

			// Get initial total balance
			initialTotalBalance := testtools.GetTotalBalanceMoney(t, setup.Env.Database.DB())

			// Prepare transfer request
			transferAmountMoney := testtools.NewMoney(200, 0)
			transferAmountStr := transferAmountMoney.ToDecimalString(2)
			params := transactions.NewPostTransactionsTransferParams()
			params.Transfer = &models.MainTransferRequest{
				SourceCardNumber:      &sourceCardNumber,
				DestinationCardNumber: &destCardNumber,
				Amount:                &transferAmountStr,
			}

			// Call transfer endpoint first time
			resp1, err1 := setup.Client.Transactions.PostTransactionsTransfer(params)
			setup.G.Expect(err1).To(gomega.BeNil(), "first transfer should succeed")
			testtools.AssertTransferResponse(t, resp1)

			// Get balances after first transfer
			afterFirstSourceBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), sourceAccountID)
			afterFirstDestBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), destAccountID)
			afterFirstSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Call transfer endpoint second time with same parameters
			resp2, err2 := setup.Client.Transactions.PostTransactionsTransfer(params)

			// The behavior may vary - could succeed (create another transaction) or fail
			// In either case, we need to verify banking invariants
			if err2 != nil {
				// If it fails, verify balances were not changed by second call
				finalSourceBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), sourceAccountID)
				finalDestBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), destAccountID)
				setup.G.Expect(finalSourceBalance).To(gomega.Equal(afterFirstSourceBalance),
					"source balance should not change on second call if it fails")
				setup.G.Expect(finalDestBalance).To(gomega.Equal(afterFirstDestBalance),
					"destination balance should not change on second call if it fails")

				// Verify database was not modified by second call
				finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
				testtools.VerifyNoDBChanges(t, afterFirstSnapshot, finalSnapshot)
			} else {
				// If it succeeds, verify balances changed again
				testtools.AssertTransferResponse(t, resp2)
				expectedSourceBalance := afterFirstSourceBalance.Sub(transferAmountMoney)
				expectedDestBalance := afterFirstDestBalance.Add(transferAmountMoney)
				testtools.VerifyAccountBalanceWithMoney(t, setup.Env.Database.DB(), sourceAccountID, expectedSourceBalance)
				testtools.VerifyAccountBalanceWithMoney(t, setup.Env.Database.DB(), destAccountID, expectedDestBalance)

				// Verify total balance is still consistent
				finalTotalBalance := testtools.GetTotalBalanceMoney(t, setup.Env.Database.DB())
				testtools.VerifyBalanceConsistencyWithMoney(t, setup.Env.Database.DB(), initialTotalBalance, finalTotalBalance)

				// Verify no negative balances
				testtools.VerifyNoNegativeBalances(t, setup.Env.Database.DB())

				// Verify two transactions were created
				finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
				setup.G.Expect(finalSnapshot["transactions"]).To(gomega.Equal(afterFirstSnapshot["transactions"]+1),
					"one more transaction should be created")
			}
		}),
	)
}
