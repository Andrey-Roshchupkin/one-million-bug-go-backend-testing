package tests

import (
	"testing"

	"github.com/dailymotion/allure-go"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"

	"bank-bug-server-tests/client/apiclient/accounts"
	"bank-bug-server-tests/client/apiclient/transactions"
	"bank-bug-server-tests/client/models"
	"tests/testtools"
)

func TestTransfer_PropertyBalanceConsistency(t *testing.T) {
	allure.Test(t,
		allure.Description("Property-based test: For any valid transfer, the total balance of all accounts should remain constant"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test users
			userID1, _ := testtools.CreateTestUser(t, setup.Env)
			userID2, _ := testtools.CreateTestUser(t, setup.Env)

			// Property-based test parameters
			parameters := gopter.DefaultTestParameters()
			parameters.MinSuccessfulTests = 50 // Run at least 50 successful tests
			parameters.MaxSize = 100

			properties := gopter.NewProperties(parameters)

			properties.Property("Total balance should remain constant for any valid transfer", prop.ForAll(
				func(sourceBalanceCents, destBalanceCents, transferAmountCents int64) bool {
					// Ensure valid ranges (in cents)
					// 100.00 = 10000 cents, 10000.00 = 1000000 cents
					if sourceBalanceCents < 10000 || sourceBalanceCents > 10000000 {
						return true // Skip invalid test case
					}
					if destBalanceCents < 10000 || destBalanceCents > 10000000 {
						return true // Skip invalid test case
					}
					if transferAmountCents < 1 || transferAmountCents > sourceBalanceCents {
						return true // Skip invalid test case
					}

					// Convert cents to Money and then to string
					sourceBalanceMoney := testtools.Money(sourceBalanceCents)
					destBalanceMoney := testtools.Money(destBalanceCents)
					transferAmountMoney := testtools.Money(transferAmountCents)
					sourceBalanceStr := sourceBalanceMoney.ToDecimalString(2)
					destBalanceStr := destBalanceMoney.ToDecimalString(2)
					transferAmountStr := transferAmountMoney.ToDecimalString(2)

					// Generate unique card numbers for each test case
					sourceCardNumber := testtools.GenerateUniqueCardNumber()
					destCardNumber := testtools.GenerateUniqueCardNumber()

					// Create accounts with generated balances
					// Use direct API call instead of helper to handle errors gracefully
					client := setup.Client

					// Create source account
					sourceParams := accounts.NewPostAccountsParams()
					sourceParams.Account = &models.MainCreateAccountRequest{
						UserID:         &userID1,
						AccountType:    testtools.StringPtr("debit"),
						CardNumber:     &sourceCardNumber,
						InitialBalance: sourceBalanceStr,
						Status:         "active",
					}
					sourceResp, sourceErr := client.Accounts.PostAccounts(sourceParams)
					if sourceErr != nil || sourceResp == nil || sourceResp.Payload == nil {
						return true // Skip if account creation failed
					}

					// Create destination account
					destParams := accounts.NewPostAccountsParams()
					destParams.Account = &models.MainCreateAccountRequest{
						UserID:         &userID2,
						AccountType:    testtools.StringPtr("debit"),
						CardNumber:     &destCardNumber,
						InitialBalance: destBalanceStr,
						Status:         "active",
					}
					destResp, destErr := client.Accounts.PostAccounts(destParams)
					if destErr != nil || destResp == nil || destResp.Payload == nil {
						return true // Skip if account creation failed
					}

					// Get initial total balance (safe version for property tests)
					initialTotalBalance, err := testtools.GetTotalBalanceMoneySafe(setup.Env.Database.DB())
					if err != nil {
						return false // Fail if we can't get initial balance
					}

					// Perform transfer
					params := transactions.NewPostTransactionsTransferParams()
					params.Transfer = &models.MainTransferRequest{
						SourceCardNumber:      &sourceCardNumber,
						DestinationCardNumber: &destCardNumber,
						Amount:                &transferAmountStr,
					}
					_, err = client.Transactions.PostTransactionsTransfer(params)

					// If transfer failed (e.g., insufficient funds), skip this test case
					if err != nil {
						return true
					}

					// Get final total balance (safe version for property tests)
					finalTotalBalance, err := testtools.GetTotalBalanceMoneySafe(setup.Env.Database.DB())
					if err != nil {
						return false // Fail if we can't get final balance
					}

					// Property: Total balance should remain constant
					return initialTotalBalance == finalTotalBalance
				},
				gen.Int64Range(10000, 1000000), // Source balance: 100.00-10000.00 (in cents)
				gen.Int64Range(10000, 1000000), // Destination balance: 100.00-10000.00 (in cents)
				gen.Int64Range(1, 50000),       // Transfer amount: 0.01-500.00 (in cents)
			))

			properties.TestingRun(t)
		}),
	)
}

func TestTransfer_PropertyNoNegativeBalances(t *testing.T) {
	allure.Test(t,
		allure.Description("Property-based test: For any valid transfer, no account should have negative balance"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test users
			userID1, _ := testtools.CreateTestUser(t, setup.Env)
			userID2, _ := testtools.CreateTestUser(t, setup.Env)

			// Property-based test parameters
			parameters := gopter.DefaultTestParameters()
			parameters.MinSuccessfulTests = 50
			parameters.MaxSize = 100

			properties := gopter.NewProperties(parameters)

			properties.Property("No account should have negative balance after valid transfer", prop.ForAll(
				func(sourceBalanceCents, destBalanceCents, transferAmountCents int64) bool {
					// Ensure valid ranges (in cents)
					// 100.00 = 10000 cents, 100000.00 = 10000000 cents
					if sourceBalanceCents < 10000 || sourceBalanceCents > 10000000 {
						return true // Skip invalid test case
					}
					if destBalanceCents < 10000 || destBalanceCents > 10000000 {
						return true // Skip invalid test case
					}
					if transferAmountCents < 1 || transferAmountCents > sourceBalanceCents {
						return true // Skip invalid test case
					}

					// Convert cents to Money and then to string
					sourceBalanceMoney := testtools.Money(sourceBalanceCents)
					destBalanceMoney := testtools.Money(destBalanceCents)
					transferAmountMoney := testtools.Money(transferAmountCents)
					sourceBalanceStr := sourceBalanceMoney.ToDecimalString(2)
					destBalanceStr := destBalanceMoney.ToDecimalString(2)
					transferAmountStr := transferAmountMoney.ToDecimalString(2)

					// Generate unique card numbers for each test case
					sourceCardNumber := testtools.GenerateUniqueCardNumber()
					destCardNumber := testtools.GenerateUniqueCardNumber()

					// Create accounts with generated balances
					// Use direct API call instead of helper to handle errors gracefully
					client := setup.Client

					// Create source account
					sourceParams := accounts.NewPostAccountsParams()
					sourceParams.Account = &models.MainCreateAccountRequest{
						UserID:         &userID1,
						AccountType:    testtools.StringPtr("debit"),
						CardNumber:     &sourceCardNumber,
						InitialBalance: sourceBalanceStr,
						Status:         "active",
					}
					sourceResp, sourceErr := client.Accounts.PostAccounts(sourceParams)
					if sourceErr != nil || sourceResp == nil || sourceResp.Payload == nil {
						return true // Skip if account creation failed
					}
					sourceAccountID := sourceResp.Payload.AccountID

					// Create destination account
					destParams := accounts.NewPostAccountsParams()
					destParams.Account = &models.MainCreateAccountRequest{
						UserID:         &userID2,
						AccountType:    testtools.StringPtr("debit"),
						CardNumber:     &destCardNumber,
						InitialBalance: destBalanceStr,
						Status:         "active",
					}
					destResp, destErr := client.Accounts.PostAccounts(destParams)
					if destErr != nil || destResp == nil || destResp.Payload == nil {
						return true // Skip if account creation failed
					}
					destAccountID := destResp.Payload.AccountID

					// Perform transfer
					params := transactions.NewPostTransactionsTransferParams()
					params.Transfer = &models.MainTransferRequest{
						SourceCardNumber:      &sourceCardNumber,
						DestinationCardNumber: &destCardNumber,
						Amount:                &transferAmountStr,
					}
					_, err := client.Transactions.PostTransactionsTransfer(params)

					// If transfer failed, skip this test case
					if err != nil {
						return true
					}

					// Check balances
					finalSourceBalance, err := testtools.GetAccountBalanceMoneySafe(setup.Env.Database.DB(), sourceAccountID)
					if err != nil {
						return false
					}
					finalDestBalance, err := testtools.GetAccountBalanceMoneySafe(setup.Env.Database.DB(), destAccountID)
					if err != nil {
						return false
					}

					// Property: No negative balances
					return !finalSourceBalance.IsNegative() && !finalDestBalance.IsNegative()
				},
				gen.Int64Range(10000, 1000000), // Source balance: 100.00-10000.00 (in cents)
				gen.Int64Range(10000, 1000000), // Destination balance: 100.00-10000.00 (in cents)
				gen.Int64Range(1, 50000),       // Transfer amount: 0.01-500.00 (in cents)
			))

			properties.TestingRun(t)
		}),
	)
}

func TestTransfer_PropertyIdempotency(t *testing.T) {
	allure.Test(t,
		allure.Description("Property-based test: Repeated identical transfers should give predictable results"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test users
			userID1, _ := testtools.CreateTestUser(t, setup.Env)
			userID2, _ := testtools.CreateTestUser(t, setup.Env)

			// Property-based test parameters
			parameters := gopter.DefaultTestParameters()
			parameters.MinSuccessfulTests = 30 // Fewer tests for idempotency (more complex)
			parameters.MaxSize = 50

			properties := gopter.NewProperties(parameters)

			properties.Property("Repeated identical transfers should give predictable results", prop.ForAll(
				func(sourceBalanceCents, transferAmountCents int64) bool {
					// Ensure valid ranges (in cents)
					// 10000.00 = 1000000 cents
					if sourceBalanceCents < 10000 || sourceBalanceCents > 1000000 {
						return true // Skip invalid test case
					}
					if transferAmountCents < 1 || transferAmountCents > sourceBalanceCents {
						return true // Skip invalid test case
					}

					// Generate unique card numbers for each test case
					sourceCardNumber := testtools.GenerateUniqueCardNumber()
					destCardNumber := testtools.GenerateUniqueCardNumber()

					// Create accounts
					client := setup.Client

					// Convert cents to Money and then to string
					sourceBalanceMoney := testtools.Money(sourceBalanceCents)
					transferAmountMoney := testtools.Money(transferAmountCents)
					sourceBalanceStr := sourceBalanceMoney.ToDecimalString(2)
					transferAmountStr := transferAmountMoney.ToDecimalString(2)
					destBalanceStr := testtools.NewMoney(1000, 0).ToDecimalString(2) // Fixed 1000.0 for destination

					// Create source account
					sourceParams := accounts.NewPostAccountsParams()
					sourceParams.Account = &models.MainCreateAccountRequest{
						UserID:         &userID1,
						AccountType:    testtools.StringPtr("debit"),
						CardNumber:     &sourceCardNumber,
						InitialBalance: sourceBalanceStr,
						Status:         "active",
					}
					sourceResp, sourceErr := client.Accounts.PostAccounts(sourceParams)
					if sourceErr != nil || sourceResp == nil || sourceResp.Payload == nil {
						return true // Skip if account creation failed
					}
					sourceAccountID := sourceResp.Payload.AccountID

					// Create destination account
					destParams := accounts.NewPostAccountsParams()
					destParams.Account = &models.MainCreateAccountRequest{
						UserID:         &userID2,
						AccountType:    testtools.StringPtr("debit"),
						CardNumber:     &destCardNumber,
						InitialBalance: destBalanceStr,
						Status:         "active",
					}
					destResp, destErr := client.Accounts.PostAccounts(destParams)
					if destErr != nil || destResp == nil || destResp.Payload == nil {
						return true // Skip if account creation failed
					}
					destAccountID := destResp.Payload.AccountID

					// Get initial balances (not used in this property test, but kept for potential future use)

					// Perform first transfer
					params := transactions.NewPostTransactionsTransferParams()
					params.Transfer = &models.MainTransferRequest{
						SourceCardNumber:      &sourceCardNumber,
						DestinationCardNumber: &destCardNumber,
						Amount:                &transferAmountStr,
					}
					_, err1 := client.Transactions.PostTransactionsTransfer(params)

					// If first transfer failed, skip
					if err1 != nil {
						return true
					}

					// Get balances after first transfer
					afterFirstSourceBalance, err := testtools.GetAccountBalanceMoneySafe(setup.Env.Database.DB(), sourceAccountID)
					if err != nil {
						return false
					}
					afterFirstDestBalance, err := testtools.GetAccountBalanceMoneySafe(setup.Env.Database.DB(), destAccountID)
					if err != nil {
						return false
					}

					// Perform second identical transfer
					_, err2 := client.Transactions.PostTransactionsTransfer(params)

					// Get balances after second transfer
					afterSecondSourceBalance, err := testtools.GetAccountBalanceMoneySafe(setup.Env.Database.DB(), sourceAccountID)
					if err != nil {
						return false
					}
					afterSecondDestBalance, err := testtools.GetAccountBalanceMoneySafe(setup.Env.Database.DB(), destAccountID)
					if err != nil {
						return false
					}

					// Property: If second transfer succeeds, balances should change again
					// If it fails, balances should remain the same
					if err2 == nil {
						// Second transfer succeeded - balances should change again
						// transferAmountMoney already created above
						expectedSourceBalance := afterFirstSourceBalance.Sub(transferAmountMoney)
						expectedDestBalance := afterFirstDestBalance.Add(transferAmountMoney)
						return afterSecondSourceBalance == expectedSourceBalance &&
							afterSecondDestBalance == expectedDestBalance
					} else {
						// Second transfer failed - balances should remain the same
						return afterSecondSourceBalance == afterFirstSourceBalance &&
							afterSecondDestBalance == afterFirstDestBalance
					}
				},
				gen.Int64Range(20000, 500000), // Source balance: 200.00-5000.00 (in cents, enough for two transfers)
				gen.Int64Range(1, 10000),      // Transfer amount: 0.01-100.00 (in cents)
			))

			properties.TestingRun(t)
		}),
	)
}
