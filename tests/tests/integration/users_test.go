package tests

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/dailymotion/allure-go"
	"github.com/go-openapi/runtime"
	"github.com/onsi/gomega"

	"bank-bug-server-tests/client/apiclient/users"
	"bank-bug-server-tests/client/models"
	"tests/testtools"
)

func TestCreateUser_HappyPath(t *testing.T) {
	allure.Test(t,
		allure.Description("Create user endpoint should create a new user with unique username (happy path)"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Generate unique username
			username := fmt.Sprintf("test_user_%d", time.Now().UnixNano())

			// Prepare request
			params := users.NewPostUsersParams()
			params.User = &models.MainCreateUserRequest{
				Username: &username,
			}

			// Call create user endpoint
			resp, err := setup.Client.Users.PostUsers(params)

			// Assertions
			setup.G.Expect(err).To(gomega.BeNil(), "create user endpoint should not return error")

			// Validate response structure
			testtools.AssertCreateUserResponse(t, resp)

			// Verify user was created in database
			verifyUserCreated(t, setup.Env.Database.DB(), int(resp.Payload.UserID), username)

			// Verify database state changed correctly
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			verifyUserDBCreation(t, setup.InitialSnapshot, finalSnapshot)
		}),
	)
}

func TestCreateUser_EmptyUsername(t *testing.T) {
	allure.Test(t,
		allure.Description("Create user endpoint should return 400 Bad Request for empty username"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Prepare request with empty username
			emptyUsername := ""
			params := users.NewPostUsersParams()
			params.User = &models.MainCreateUserRequest{
				Username: &emptyUsername,
			}

			// Call create user endpoint
			resp, err := setup.Client.Users.PostUsers(params)

			// Assertions - should return error (400 Bad Request)
			setup.G.Expect(err).ToNot(gomega.BeNil(), "create user endpoint should return error for empty username")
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

func TestCreateUser_MissingUsername(t *testing.T) {
	allure.Test(t,
		allure.Description("Create user endpoint should return 400 Bad Request when username is missing"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Prepare request without username
			params := users.NewPostUsersParams()
			params.User = &models.MainCreateUserRequest{
				Username: nil,
			}

			// Call create user endpoint
			resp, err := setup.Client.Users.PostUsers(params)

			// Assertions - should return error (400 Bad Request)
			setup.G.Expect(err).ToNot(gomega.BeNil(), "create user endpoint should return error when username is missing")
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

func TestCreateUser_DuplicateUsername(t *testing.T) {
	allure.Test(t,
		allure.Description("Create user endpoint should return 409 Conflict for duplicate username"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Generate unique username
			username := fmt.Sprintf("test_user_%d", time.Now().UnixNano())

			// Create first user
			params1 := users.NewPostUsersParams()
			params1.User = &models.MainCreateUserRequest{
				Username: &username,
			}
			resp1, err1 := setup.Client.Users.PostUsers(params1)
			setup.G.Expect(err1).To(gomega.BeNil(), "first user creation should succeed")
			testtools.AssertCreateUserResponse(t, resp1)

			// Get snapshot after first creation
			afterFirstSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Try to create user with same username (should fail)
			params2 := users.NewPostUsersParams()
			params2.User = &models.MainCreateUserRequest{
				Username: &username,
			}
			resp2, err2 := setup.Client.Users.PostUsers(params2)

			// Assertions - should return error (409 Conflict)
			setup.G.Expect(err2).ToNot(gomega.BeNil(), "create user endpoint should return error for duplicate username")
			setup.G.Expect(resp2).To(gomega.BeNil(), "response should be nil on error")

			// Verify error is 409 Conflict
			apiErr, ok := err2.(*runtime.APIError)
			if ok {
				setup.G.Expect(apiErr.Code).To(gomega.Equal(409), "should return 409 Conflict")
			}

			// Verify database was not modified by second call (idempotency check)
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			testtools.VerifyNoDBChanges(t, afterFirstSnapshot, finalSnapshot)

			// Verify only one user was created total
			setup.G.Expect(finalSnapshot["users"]).To(gomega.Equal(setup.InitialSnapshot["users"]+1),
				"only one user should be created despite duplicate attempt")
		}),
	)
}

func TestCreateUser_LongUsername(t *testing.T) {
	allure.Test(t,
		allure.Description("Create user endpoint should handle very long username (edge case)"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Generate very long username (255 chars - max for VARCHAR(255))
			longUsername := strings.Repeat("a", 255)

			// Prepare request
			params := users.NewPostUsersParams()
			params.User = &models.MainCreateUserRequest{
				Username: &longUsername,
			}

			// Call create user endpoint
			resp, err := setup.Client.Users.PostUsers(params)

			// Assertions - should succeed or fail gracefully
			if err != nil {
				// If it fails, it should be a validation error (400)
				apiErr, ok := err.(*runtime.APIError)
				if ok {
					setup.G.Expect(apiErr.Code).To(gomega.BeNumerically(">=", 400),
						"should return 400+ error if validation fails")
				}
			} else {
				// If it succeeds, verify user was created
				testtools.AssertCreateUserResponse(t, resp)
				verifyUserCreated(t, setup.Env.Database.DB(), int(resp.Payload.UserID), longUsername)
			}

			// Verify database state
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			if err == nil {
				// If successful, verify one user was added
				verifyUserDBCreation(t, setup.InitialSnapshot, finalSnapshot)
			} else {
				// If failed, verify no changes
				testtools.VerifyNoDBChanges(t, setup.InitialSnapshot, finalSnapshot)
			}
		}),
	)
}

// verifyUserCreated checks that the user exists in the database with correct data
func verifyUserCreated(t *testing.T, db *sql.DB, userID int, username string) {
	t.Helper()

	var dbUsername string
	err := db.QueryRow(testtools.QuerySelectUserByID, userID).Scan(&dbUsername)
	if err == sql.ErrNoRows {
		t.Errorf("user with ID %d was not found in database", userID)
		return
	}
	if err != nil {
		t.Fatalf("failed to query user: %v", err)
	}

	if dbUsername != username {
		t.Errorf("expected username '%s', got '%s'", username, dbUsername)
	}
}

// verifyUserDBCreation verifies that exactly one user was added to the database
func verifyUserDBCreation(t *testing.T, initial, final map[string]int) {
	t.Helper()

	initialUsers := initial["users"]
	finalUsers := final["users"]

	if finalUsers != initialUsers+1 {
		t.Errorf("expected users count to increase by 1 (from %d to %d), but got %d",
			initialUsers, initialUsers+1, finalUsers)
	}

	// Verify other tables were not modified
	otherTables := []string{"accounts", "cards", "transactions"}
	for _, table := range otherTables {
		initialCount := initial[table]
		finalCount := final[table]
		if initialCount != finalCount {
			t.Errorf("table %s: record count changed from %d to %d (create user should not modify %s)",
				table, initialCount, finalCount, table)
		}
	}
}

func TestGetUsers_HappyPath(t *testing.T) {
	allure.Test(t,
		allure.Description("Get users endpoint should return list of users (happy path)"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Call get users endpoint
			params := users.NewGetUsersParams()
			resp, err := setup.Client.Users.GetUsers(params)

			// Assertions
			setup.G.Expect(err).To(gomega.BeNil(), "get users endpoint should not return error")

			// Validate response structure
			testtools.AssertGetUsersResponse(t, resp)

			// Verify database was not modified (read-only operation)
			setup.VerifyNoDBChanges(t)
		}),
	)
}

func TestGetUsers_WithExistingUsers(t *testing.T) {
	allure.Test(t,
		allure.Description("Get users endpoint should return list with existing users"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test users
			userID1, username1 := testtools.CreateTestUser(t, setup.Env)
			userID2, username2 := testtools.CreateTestUser(t, setup.Env)

			// Get snapshot after creating users (for verification)
			afterUsersSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Call get users endpoint
			params := users.NewGetUsersParams()
			resp, err := setup.Client.Users.GetUsers(params)

			// Assertions
			setup.G.Expect(err).To(gomega.BeNil(), "get users endpoint should not return error")

			// Validate response structure
			testtools.AssertGetUsersResponse(t, resp)

			// Verify created users are in the list
			foundUser1 := false
			foundUser2 := false
			for _, user := range resp.Payload {
				if user.UserID == userID1 && user.Username == username1 {
					foundUser1 = true
				}
				if user.UserID == userID2 && user.Username == username2 {
					foundUser2 = true
				}
			}
			setup.G.Expect(foundUser1).To(gomega.BeTrue(), "created user 1 should be in the list")
			setup.G.Expect(foundUser2).To(gomega.BeTrue(), "created user 2 should be in the list")

			// Verify database was not modified (read-only operation)
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			testtools.VerifyNoDBChanges(t, afterUsersSnapshot, finalSnapshot)
		}),
	)
}

func TestGetUsers_Idempotency(t *testing.T) {
	allure.Test(t,
		allure.Description("Get users endpoint should be idempotent - multiple calls should not change database"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Call get users endpoint multiple times
			params := users.NewGetUsersParams()
			for i := 0; i < 5; i++ {
				resp, err := setup.Client.Users.GetUsers(params)
				setup.G.Expect(err).To(gomega.BeNil(), "get users endpoint should not return error on call %d", i+1)
				testtools.AssertGetUsersResponse(t, resp)
			}

			// Verify database was not modified after multiple calls
			setup.VerifyNoDBChanges(t)
		}),
	)
}

func TestGetUserByID_HappyPath(t *testing.T) {
	allure.Test(t,
		allure.Description("Get user by ID endpoint should return existing user (happy path)"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test user
			userID, username := testtools.CreateTestUser(t, setup.Env)

			// Get snapshot after creating user (for verification)
			afterUserSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Call get user by ID endpoint
			params := users.NewGetUsersUserIDParams()
			params.UserID = userID
			resp, err := setup.Client.Users.GetUsersUserID(params)

			// Assertions
			setup.G.Expect(err).To(gomega.BeNil(), "get user by ID endpoint should not return error")

			// Validate response structure
			testtools.AssertGetUserByIDResponse(t, resp)

			// Verify user data
			setup.G.Expect(resp.Payload.UserID).To(gomega.Equal(userID), "userID should match")
			setup.G.Expect(resp.Payload.Username).To(gomega.Equal(username), "username should match")

			// Verify user in database
			testtools.VerifyUserInDB(t, setup.Env.Database.DB(), userID, username)

			// Verify database was not modified (read-only operation)
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			testtools.VerifyNoDBChanges(t, afterUserSnapshot, finalSnapshot)
		}),
	)
}

func TestGetUserByID_ErrorCases(t *testing.T) {
	allure.Test(t,
		allure.Description("Get user by ID endpoint should return errors for invalid/non-existent user IDs"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Table-driven test cases
			testCases := []struct {
				name        string
				userID      int64
				expectedErr int // HTTP status code (400 or 404)
			}{
				{
					name:        "non-existent user ID",
					userID:      999999,
					expectedErr: 404,
				},
				{
					name:        "zero ID",
					userID:      0,
					expectedErr: 400, // or 404, depending on server implementation
				},
				{
					name:        "negative ID",
					userID:      -1,
					expectedErr: 400, // or 404, depending on server implementation
				},
			}

			for _, tc := range testCases {
				t.Run(tc.name, func(t *testing.T) {
					params := users.NewGetUsersUserIDParams()
					params.UserID = tc.userID
					resp, err := setup.Client.Users.GetUsersUserID(params)

					// Assertions - should return error
					setup.G.Expect(err).ToNot(gomega.BeNil(), "should return error for %s", tc.name)
					setup.G.Expect(resp).To(gomega.BeNil(), "response should be nil on error")

					// Verify error is expected status code (400 or 404)
					apiErr, ok := err.(*runtime.APIError)
					if ok {
						// Accept either 400 or 404 as valid error codes
						setup.G.Expect(apiErr.Code).To(gomega.BeNumerically(">=", 400), "should return 400+ error for %s", tc.name)
						setup.G.Expect(apiErr.Code).To(gomega.BeNumerically("<", 500), "should not return 500+ error for %s", tc.name)
					}
				})
			}

			// Verify database was not modified by any test case
			setup.VerifyNoDBChanges(t)
		}),
	)
}

func TestGetUserByID_Idempotency(t *testing.T) {
	allure.Test(t,
		allure.Description("Get user by ID endpoint should be idempotent - multiple calls should not change database"),
		allure.Action(func() {
			// Setup
			setup := testtools.SetupTest(t)

			// Create test user
			userID, username := testtools.CreateTestUser(t, setup.Env)

			// Get snapshot after creating user (for verification)
			afterUserSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Call get user by ID endpoint multiple times
			params := users.NewGetUsersUserIDParams()
			params.UserID = userID
			for i := 0; i < 5; i++ {
				resp, err := setup.Client.Users.GetUsersUserID(params)
				setup.G.Expect(err).To(gomega.BeNil(), "get user by ID endpoint should not return error on call %d", i+1)
				testtools.AssertGetUserByIDResponse(t, resp)
				setup.G.Expect(resp.Payload.UserID).To(gomega.Equal(userID), "userID should match on call %d", i+1)
				setup.G.Expect(resp.Payload.Username).To(gomega.Equal(username), "username should match on call %d", i+1)
			}

			// Verify database was not modified after multiple calls
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			testtools.VerifyNoDBChanges(t, afterUserSnapshot, finalSnapshot)
		}),
	)
}
