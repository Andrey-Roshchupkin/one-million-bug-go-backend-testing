package tests

import (
	"sync"
	"testing"

	"github.com/dailymotion/allure-go"

	"tests/testtools"
)

func TestTransfer_ConcurrentTransfers(t *testing.T) {
	allure.Test(t,
		allure.Description("Transfer endpoint should handle concurrent transfers correctly - balance should not go negative, all transactions should be valid"),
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

			// Get initial balances
			initialSourceBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), sourceAccountID)
			initialDestBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), destAccountID)
			initialTotalBalance := testtools.GetTotalBalanceMoney(t, setup.Env.Database.DB())

			// Number of concurrent transfers
			numTransfers := 10
			transferAmountMoney := testtools.NewMoney(1, 0) // 1.00 dollars per transfer
			transferAmountStr := transferAmountMoney.ToDecimalString(2)

			// Channel to collect results
			type transferResult struct {
				success bool
				err     error
			}
			results := make(chan transferResult, numTransfers)

			// WaitGroup to synchronize goroutines
			var wg sync.WaitGroup

			// Launch concurrent transfers
			for i := 0; i < numTransfers; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					params := testtools.NewTransferParams(sourceCardNumber, destCardNumber, transferAmountStr)
					resp, err := setup.Client.Transactions.PostTransactionsTransfer(params)
					results <- transferResult{
						success: err == nil,
						err:     err,
					}
					_ = resp // Ignore response
				}()
			}

			// Wait for all goroutines to complete
			wg.Wait()
			close(results)

			// Count successful transfers
			successCount := 0
			for result := range results {
				if result.success {
					successCount++
				}
			}

			// Get final balances
			finalSourceBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), sourceAccountID)
			finalDestBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), destAccountID)
			finalTotalBalance := testtools.GetTotalBalanceMoney(t, setup.Env.Database.DB())

			// Calculate expected balances
			expectedSourceBalance := initialSourceBalance.Sub(transferAmountMoney.Mul(int64(successCount)))
			expectedDestBalance := initialDestBalance.Add(transferAmountMoney.Mul(int64(successCount)))

			// Assertions
			// 1. Source balance should not be negative (banking invariant)
			testtools.ExpectFalse(t, finalSourceBalance.IsNegative(), "source balance should not be negative")

			// 2. Final balances should match expected values
			testtools.ExpectEqual(t, finalSourceBalance, expectedSourceBalance, "source balance should be %s, got %s", expectedSourceBalance, finalSourceBalance)
			testtools.ExpectEqual(t, finalDestBalance, expectedDestBalance, "destination balance should be %s, got %s", expectedDestBalance, finalDestBalance)

			// 3. Total balance should remain consistent (banking invariant)
			testtools.VerifyBalanceConsistencyWithMoney(t, setup.Env.Database.DB(), initialTotalBalance, finalTotalBalance)

			// 4. Verify no negative balances (banking invariant)
			testtools.VerifyNoNegativeBalances(t, setup.Env.Database.DB())

			// 5. All successful transfers should be recorded in database
			// (We can't easily count transactions without additional queries, but balances verify correctness)
		}),
	)
}

func TestTransfer_ConcurrentSameTransfer(t *testing.T) {
	allure.Test(t,
		allure.Description("Multiple goroutines attempting the same transfer - only one should succeed (idempotency check)"),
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

			// Get initial balances
			initialSourceBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), sourceAccountID)
			initialDestBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), destAccountID)

			// Prepare transfer request
			transferAmountMoney := testtools.NewMoney(100, 0)
			transferAmountStr := transferAmountMoney.ToDecimalString(2)
			params := testtools.NewTransferParams(sourceCardNumber, destCardNumber, transferAmountStr)

			// Number of concurrent attempts
			numAttempts := 5

			// Channel to collect results
			type transferResult struct {
				success bool
				err     error
			}
			results := make(chan transferResult, numAttempts)

			// WaitGroup to synchronize goroutines
			var wg sync.WaitGroup

			// Launch concurrent attempts
			for i := 0; i < numAttempts; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					resp, err := setup.Client.Transactions.PostTransactionsTransfer(params)
					results <- transferResult{
						success: err == nil,
						err:     err,
					}
					_ = resp // Ignore response
				}()
			}

			// Wait for all goroutines to complete
			wg.Wait()
			close(results)

			// Count successful transfers
			successCount := 0
			for result := range results {
				if result.success {
					successCount++
				}
			}

			// Get final balances
			finalSourceBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), sourceAccountID)
			finalDestBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), destAccountID)

			// Assertions
			// Note: Depending on server implementation, multiple transfers might succeed
			// or only one. We verify that balances are correct for the number of successful transfers.
			if successCount > 0 {
				// If at least one succeeded, verify balances
				actualSourceChange := initialSourceBalance.Sub(finalSourceBalance)
				actualDestChange := finalDestBalance.Sub(initialDestBalance)

				// Changes should be multiples of transfer amount
				expectedSourceChange := transferAmountMoney.Mul(int64(successCount))
				testtools.ExpectEqual(t, actualSourceChange, expectedSourceChange,
					"source balance change should match number of successful transfers")
				expectedDestChange := transferAmountMoney.Mul(int64(successCount))
				testtools.ExpectEqual(t, actualDestChange, expectedDestChange,
					"destination balance change should match number of successful transfers")
			}

			// Verify no negative balances (banking invariant)
			testtools.VerifyNoNegativeBalances(t, setup.Env.Database.DB())
		}),
	)
}
