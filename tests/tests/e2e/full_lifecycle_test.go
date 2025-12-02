package tests

import (
	"fmt"
	"testing"
	"time"

	"github.com/dailymotion/allure-go"
	"github.com/onsi/gomega"

	"bank-bug-server-tests/client/apiclient/transactions"
	"bank-bug-server-tests/client/apiclient/users"
	"bank-bug-server-tests/client/models"
	"tests/testinfra"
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
			userID1, err := createTestUserE2E(t, setup.Env, username1)
			setup.G.Expect(err).To(gomega.BeNil(), "should create first user successfully")
			setup.G.Expect(userID1).To(gomega.BeNumerically(">", 0), "user ID should be positive")

			// Step 2: Register second user
			username2 := fmt.Sprintf("e2e_user_%d", time.Now().UnixNano()+1)
			userID2, err := createTestUserE2E(t, setup.Env, username2)
			setup.G.Expect(err).To(gomega.BeNil(), "should create second user successfully")
			setup.G.Expect(userID2).To(gomega.BeNumerically(">", 0), "user ID should be positive")

			// Step 3: Create account for first user (balance 0)
			cardNumber1 := testtools.GenerateUniqueCardNumber()
			accountID1, cardID1, err := createTestAccountE2E(t, setup.Env, userID1, "debit", testtools.NewMoney(0, 0), cardNumber1, "active")
			setup.G.Expect(err).To(gomega.BeNil(), "should create account for first user")
			setup.G.Expect(accountID1).To(gomega.BeNumerically(">", 0), "account ID should be positive")
			setup.G.Expect(cardID1).To(gomega.BeNumerically(">", 0), "card ID should be positive")

			// Verify initial balance is 0
			initialBalance1 := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), accountID1)
			setup.G.Expect(initialBalance1).To(gomega.Equal(testtools.NewMoney(0, 0)), "initial balance should be 0")

			// Step 4: Create account for second user (with initial balance for receiving transfer)
			cardNumber2 := testtools.GenerateUniqueCardNumber()
			accountID2, cardID2, err := createTestAccountE2E(t, setup.Env, userID2, "debit", testtools.NewMoney(100, 0), cardNumber2, "active")
			setup.G.Expect(err).To(gomega.BeNil(), "should create account for second user")
			setup.G.Expect(accountID2).To(gomega.BeNumerically(">", 0), "account ID should be positive")
			setup.G.Expect(cardID2).To(gomega.BeNumerically(">", 0), "card ID should be positive")

			// Get initial balances
			initialBalance2 := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), accountID2)
			initialTotalBalance := testtools.GetTotalBalanceMoney(t, setup.Env.Database.DB())

			// Step 5: Transfer from first user to second user
			// Note: First user has 0 balance, so we need to add money first
			// For this E2E test, we'll create account with initial balance for first user
			// Actually, let's recreate first account with initial balance
			// Or better: create another account for first user with balance
			cardNumber1WithBalance := testtools.GenerateUniqueCardNumber()
			accountID1WithBalance, _, err := createTestAccountE2E(t, setup.Env, userID1, "debit", testtools.NewMoney(500, 0), cardNumber1WithBalance, "active")
			setup.G.Expect(err).To(gomega.BeNil(), "should create account with balance for first user")

			transferAmount := testtools.NewMoney(200, 0)
			transferAmountStr := transferAmount.ToDecimalString(2)

			params := transactions.NewPostTransactionsTransferParams()
			params.Transfer = &models.MainTransferRequest{
				SourceCardNumber:      &cardNumber1WithBalance,
				DestinationCardNumber: &cardNumber2,
				Amount:                &transferAmountStr,
			}

			resp, err := setup.Client.Transactions.PostTransactionsTransfer(params)
			setup.G.Expect(err).To(gomega.BeNil(), "transfer should succeed")
			testtools.AssertTransferResponse(t, resp)

			// Step 6: Verify balances after transfer
			finalBalance1 := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), accountID1WithBalance)
			finalBalance2 := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), accountID2)
			finalTotalBalance := testtools.GetTotalBalanceMoney(t, setup.Env.Database.DB())

			expectedBalance1 := testtools.NewMoney(500, 0).Sub(transferAmount) // 500 - 200 = 300
			expectedBalance2 := initialBalance2.Add(transferAmount)            // 100 + 200 = 300

			setup.G.Expect(finalBalance1).To(gomega.Equal(expectedBalance1),
				"first user balance should be %s, got %s", expectedBalance1, finalBalance1)
			setup.G.Expect(finalBalance2).To(gomega.Equal(expectedBalance2),
				"second user balance should be %s, got %s", expectedBalance2, finalBalance2)

			// Step 7: Verify total balance remains constant
			setup.G.Expect(finalTotalBalance).To(gomega.Equal(initialTotalBalance.Add(testtools.NewMoney(500, 0))),
				"total balance should remain constant (initial + new account balance)")

			// Step 8: Verify transaction in database
			testtools.VerifyTransferInDBWithMoney(t, setup.Env.Database.DB(), accountID1WithBalance, accountID2, transferAmount)

			// Step 9: Verify no negative balances (banking invariant)
			testtools.VerifyNoNegativeBalances(t, setup.Env.Database.DB())
		}),
	)
}

// createTestUserE2E creates a test user with a specific username (for E2E tests)
func createTestUserE2E(t *testing.T, env *testinfra.Environment, username string) (int64, error) {
	t.Helper()

	client := testtools.CreateAPIClient(env)

	params := users.NewPostUsersParams()
	params.User = &models.MainCreateUserRequest{
		Username: &username,
	}

	resp, err := client.Users.PostUsers(params)
	if err != nil {
		return 0, err
	}

	if resp == nil || resp.Payload == nil {
		return 0, fmt.Errorf("create user response is nil")
	}

	return resp.Payload.UserID, nil
}

// createTestAccountE2E creates a test account (for E2E tests, uses testtools.CreateTestAccountWithCard internally)
func createTestAccountE2E(t *testing.T, env *testinfra.Environment, userID int64, accountType string, initialBalance testtools.Money, cardNumber string, status string) (int64, int64, error) {
	t.Helper()

	accountID, cardID := testtools.CreateTestAccountWithCard(t, env, userID, accountType, initialBalance, cardNumber, status)
	return accountID, cardID, nil
}
