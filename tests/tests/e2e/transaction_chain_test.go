package tests

import (
	"fmt"
	"testing"
	"time"

	"github.com/dailymotion/allure-go"
	"github.com/onsi/gomega"

	"bank-bug-server-tests/client/apiclient/transactions"
	"bank-bug-server-tests/client/models"
	"tests/testtools"
)

// TestTransactionChain_MultipleUsers tests a chain of transfers between multiple users
// User1 -> User2 -> User3 -> User1 (circular chain)
// Verifies that total balance remains constant and no negative balances occur
func TestTransactionChain_MultipleUsers(t *testing.T) {
	allure.Test(t,
		allure.Description("E2E: Chain of transfers between multiple users - total balance should remain constant"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create 3 users
			numUsers := 3
			userIDs := make([]int64, numUsers)
			cardNumbers := make([]string, numUsers)
			accountIDs := make([]int64, numUsers)

			for i := 0; i < numUsers; i++ {
				username := fmt.Sprintf("chain_user_%d_%d", i, time.Now().UnixNano())
				userID, err := createTestUserE2E(t, setup.Env, username)
				setup.G.Expect(err).To(gomega.BeNil(), "should create user %d", i)
				userIDs[i] = userID

				// Create account with initial balance
				cardNumber := testtools.GenerateUniqueCardNumber()
				cardNumbers[i] = cardNumber
				initialBalance := testtools.NewMoney(1000, 0) // Each user starts with 1000.00
				accountID, _, err := createTestAccountE2E(t, setup.Env, userID, "debit", initialBalance, cardNumber, "active")
				setup.G.Expect(err).To(gomega.BeNil(), "should create account for user %d", i)
				accountIDs[i] = accountID
			}

			// Get initial total balance
			initialTotalBalance := testtools.GetTotalBalanceMoney(t, setup.Env.Database.DB())

			// Create chain of transfers: User0 -> User1 -> User2 -> User0
			transferAmount := testtools.NewMoney(100, 0)
			transferAmountStr := transferAmount.ToDecimalString(2)

			// Transfer 1: User0 -> User1
			params1 := transactions.NewPostTransactionsTransferParams()
			params1.Transfer = &models.MainTransferRequest{
				SourceCardNumber:      &cardNumbers[0],
				DestinationCardNumber: &cardNumbers[1],
				Amount:                &transferAmountStr,
			}
			resp1, err1 := setup.Client.Transactions.PostTransactionsTransfer(params1)
			setup.G.Expect(err1).To(gomega.BeNil(), "transfer from user 0 to user 1 should succeed")
			testtools.AssertTransferResponse(t, resp1)

			// Transfer 2: User1 -> User2
			params2 := transactions.NewPostTransactionsTransferParams()
			params2.Transfer = &models.MainTransferRequest{
				SourceCardNumber:      &cardNumbers[1],
				DestinationCardNumber: &cardNumbers[2],
				Amount:                &transferAmountStr,
			}
			resp2, err2 := setup.Client.Transactions.PostTransactionsTransfer(params2)
			setup.G.Expect(err2).To(gomega.BeNil(), "transfer from user 1 to user 2 should succeed")
			testtools.AssertTransferResponse(t, resp2)

			// Transfer 3: User2 -> User0 (completing the circle)
			params3 := transactions.NewPostTransactionsTransferParams()
			params3.Transfer = &models.MainTransferRequest{
				SourceCardNumber:      &cardNumbers[2],
				DestinationCardNumber: &cardNumbers[0],
				Amount:                &transferAmountStr,
			}
			resp3, err3 := setup.Client.Transactions.PostTransactionsTransfer(params3)
			setup.G.Expect(err3).To(gomega.BeNil(), "transfer from user 2 to user 0 should succeed")
			testtools.AssertTransferResponse(t, resp3)

			// Verify final balances
			// Expected: Each user should have 1000.00 (initial) - 100.00 (sent) + 100.00 (received) = 1000.00
			expectedBalance := testtools.NewMoney(1000, 0)
			for i := 0; i < numUsers; i++ {
				finalBalance := testtools.GetAccountBalanceMoney(t, setup.Env.Database.DB(), accountIDs[i])
				setup.G.Expect(finalBalance).To(gomega.Equal(expectedBalance),
					"user %d balance should be %s, got %s", i, expectedBalance, finalBalance)
			}

			// Verify total balance remains constant
			finalTotalBalance := testtools.GetTotalBalanceMoney(t, setup.Env.Database.DB())
			setup.G.Expect(finalTotalBalance).To(gomega.Equal(initialTotalBalance),
				"total balance should remain constant: expected %s, got %s", initialTotalBalance, finalTotalBalance)

			// Verify no negative balances
			testtools.VerifyNoNegativeBalances(t, setup.Env.Database.DB())

			// Verify all transactions were created
			for i := 0; i < numUsers; i++ {
				sourceIdx := i
				destIdx := (i + 1) % numUsers
				testtools.VerifyTransferInDBWithMoney(t, setup.Env.Database.DB(), accountIDs[sourceIdx], accountIDs[destIdx], transferAmount)
			}
		}),
	)
}

// Helper functions are in full_lifecycle_test.go
