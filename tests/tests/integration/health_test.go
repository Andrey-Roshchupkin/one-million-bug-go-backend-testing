package tests

import (
	"testing"

	"github.com/dailymotion/allure-go"
	"github.com/onsi/gomega"

	"bank-bug-server-tests/client/apiclient/health"
	"tests/testtools"
)

func TestHealth_HappyPath(t *testing.T) {
	allure.Test(t,
		allure.Description("Health endpoint should return OK status (happy path)"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Call health endpoint
			params := health.NewGetHealthParams()
			resp, err := setup.Client.Health.GetHealth(params)

			// Assertions
			setup.G.Expect(err).To(gomega.BeNil(), "health endpoint should not return error")

			// Validate response structure
			testtools.AssertHealthResponse(t, resp)

			// Verify database was not modified
			setup.VerifyNoDBChanges(t)
		}),
	)
}

func TestHealth_Idempotency(t *testing.T) {
	allure.Test(t,
		allure.Description("Health endpoint should be idempotent - multiple calls should not change database"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Call health endpoint multiple times
			params := health.NewGetHealthParams()
			for i := 0; i < 5; i++ {
				resp, err := setup.Client.Health.GetHealth(params)
				setup.G.Expect(err).To(gomega.BeNil(), "health endpoint should not return error on call %d", i+1)
				testtools.AssertHealthResponse(t, resp)
			}

			// Verify database was not modified after multiple calls
			setup.VerifyNoDBChanges(t)
		}),
	)
}
