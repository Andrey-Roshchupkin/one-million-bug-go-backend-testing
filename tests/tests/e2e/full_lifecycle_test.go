package tests

import (
	"fmt"
	"testing"
	"time"

	"github.com/dailymotion/allure-go"

	"tests/testtools"
)

// TestFullLifecycle_UserRegistrationToTransfer tests the complete user lifecycle:
// 1. Register user
// 2. Create account (balance 0)
// 3. Transfer to another user
// 4. Verify balance
// 5. Verify transactions in DB
func TestFullLifecycle_UserRegistrationToTransfer(t *testing.T) {
	allure.Test(t,
		allure.Description("E2E: Complete user lifecycle from registration to transfer"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Step 1: Register first user
			username1 := fmt.Sprintf("e2e_user_%d", time.Now().UnixNano())
			userID1, _ := testtools.CreateTestUserWithUsername(t, setup.Env, username1)
			testtools.ExpectGreaterThan(t, int64(userID1), 0, "user ID should be positive")

			// Step 2: Register second user
			username2 := fmt.Sprintf("e2e_user_%d", time.Now().UnixNano()+1)
			userID2, _ := testtools.CreateTestUserWithUsername(t, setup.Env, username2)
			testtools.ExpectGreaterThan(t, int64(userID2), 0, "user ID should be positive")

			// Step 3: Create account for first user (balance 0)
			cardNumber1 := testtools.GenerateUniqueCardNumber()
			accountID1, cardID1 := testtools.CreateTestAccountWithCard(t, setup.Env, userID1, "debit", testtools.NewMoney(0, 0), cardNumber1, "active")
			testtools.ExpectGreaterThan(t, int64(accountID1), 0, "account ID should be positive")
			testtools.ExpectGreaterThan(t, int64(cardID1), 0, "card ID should be positive")

			// Verify initial balance is 0
			initialBalance1 := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), accountID1)
			testtools.ExpectEqual(t, initialBalance1, testtools.NewMoney(0, 0), "initial balance should be 0")

			// Step 4: Create account for second user (with initial balance for receiving transfer)
			cardNumber2 := testtools.GenerateUniqueCardNumber()
			accountID2, cardID2 := testtools.CreateTestAccountWithCard(t, setup.Env, userID2, "debit", testtools.NewMoney(100, 0), cardNumber2, "active")
			testtools.ExpectGreaterThan(t, int64(accountID2), 0, "account ID should be positive")
			testtools.ExpectGreaterThan(t, int64(cardID2), 0, "card ID should be positive")

			// Get initial balances
			initialBalance2 := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), accountID2)
			initialTotalBalance := testtools.GetTotalBalanceMoney(t, setup.Env.Database.DB())

			// Step 5: Transfer from first user to second user
			// Note: First user has 0 balance, so we need to add money first
			// For this E2E test, we'll create account with initial balance for first user
			// Actually, let's recreate first account with initial balance
			// Or better: create another account for first user with balance
			cardNumber1WithBalance := testtools.GenerateUniqueCardNumber()
			accountID1WithBalance, _ := testtools.CreateTestAccountWithCard(t, setup.Env, userID1, "debit", testtools.NewMoney(500, 0), cardNumber1WithBalance, "active")

			transferAmount := testtools.NewMoney(200, 0)
			transferAmountStr := transferAmount.ToDecimalString(2)

			params := testtools.NewTransferParams(cardNumber1WithBalance, cardNumber2, transferAmountStr)

			resp, err := setup.Client.Transactions.PostTransactionsTransfer(params)
			testtools.ExpectNil(t, err, "transfer should succeed")
			testtools.AssertTransferResponse(t, resp)

			// Step 6: Verify balances after transfer
			finalBalance1 := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), accountID1WithBalance)
			finalBalance2 := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), accountID2)
			finalTotalBalance := testtools.GetTotalBalanceMoney(t, setup.Env.Database.DB())

			expectedBalance1 := testtools.NewMoney(500, 0).Sub(transferAmount) // 500 - 200 = 300
			expectedBalance2 := initialBalance2.Add(transferAmount)            // 100 + 200 = 300

			testtools.ExpectEqual(t, finalBalance1, expectedBalance1, "first user balance should be %s, got %s", expectedBalance1, finalBalance1)
			testtools.ExpectEqual(t, finalBalance2, expectedBalance2, "second user balance should be %s, got %s", expectedBalance2, finalBalance2)

			// Step 7: Verify total balance remains constant
			expectedTotalBalance := initialTotalBalance.Add(testtools.NewMoney(500, 0))
			testtools.ExpectEqual(t, finalTotalBalance, expectedTotalBalance,
				"total balance should remain constant (initial + new account balance)")

			// Step 8: Verify transaction in database
			testtools.VerifyTransferInDBWithMoney(t, setup.Env.Database.DB(), accountID1WithBalance, accountID2, transferAmount)

			// Step 9: Verify no negative balances (banking invariant)
			testtools.VerifyNoNegativeBalances(t, setup.Env.Database.DB())
		}),
	)
}
