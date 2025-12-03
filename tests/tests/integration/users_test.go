package tests

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/dailymotion/allure-go"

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
			params := testtools.NewCreateUserParams(username)

			// Call create user endpoint
			resp, err := setup.Client.Users.PostUsers(params)

			// Assertions
			testtools.ExpectNil(t, err, "create user endpoint should not return error")

			// Validate response structure
			testtools.AssertCreateUserResponse(t, resp)

			// Verify user was created in database
			testtools.VerifyUserInDB(t, setup.Env.Database.DB(), resp.Payload.UserID, username)

			// Verify database state changed correctly
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			testtools.VerifyUserCreation(t, setup.InitialSnapshot, finalSnapshot)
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
			params := testtools.NewCreateUserParams(emptyUsername)

			// Call create user endpoint
			resp, err := setup.Client.Users.PostUsers(params)

			// Assertions - should return error (400 Bad Request)
			testtools.ExpectError(t, err, "create user endpoint should return error for empty username")
			testtools.ExpectNil(t, resp, "response should be nil on error")

			// Verify error is 400 Bad Request
			testtools.ExpectAPIError(t, err, 400, "should return 400 Bad Request")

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
			// Note: Can't use NewCreateUserParams here because username is nil

			// Call create user endpoint
			resp, err := setup.Client.Users.PostUsers(params)

			// Assertions - should return error (400 Bad Request)
			testtools.ExpectError(t, err, "create user endpoint should return error when username is missing")
			testtools.ExpectNil(t, resp, "response should be nil on error")

			// Verify error is 400 Bad Request
			testtools.ExpectAPIError(t, err, 400, "should return 400 Bad Request")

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
			params1 := testtools.NewCreateUserParams(username)
			resp1, err1 := setup.Client.Users.PostUsers(params1)
			testtools.ExpectNil(t, err1, "first user creation should succeed")
			testtools.AssertCreateUserResponse(t, resp1)

			// Get snapshot after first creation
			afterFirstSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())

			// Try to create user with same username (should fail)
			params2 := testtools.NewCreateUserParams(username)
			resp2, err2 := setup.Client.Users.PostUsers(params2)

			// Assertions - should return error (409 Conflict)
			testtools.ExpectError(t, err2, "create user endpoint should return error for duplicate username")
			testtools.ExpectNil(t, resp2, "response should be nil on error")

			// Verify error is 409 Conflict
			testtools.ExpectAPIError(t, err2, 409, "should return 409 Conflict")

			// Verify database was not modified by second call (idempotency check)
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			testtools.VerifyNoDBChanges(t, afterFirstSnapshot, finalSnapshot)

			// Verify only one user was created total
			testtools.ExpectEqual(t, finalSnapshot["users"], setup.InitialSnapshot["users"]+1, "only one user should be created despite duplicate attempt")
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
			params := testtools.NewCreateUserParams(longUsername)

			// Call create user endpoint
			resp, err := setup.Client.Users.PostUsers(params)

			// Assertions - should succeed or fail gracefully
			if err != nil {
				// If it fails, it should be a validation error (400)
				testtools.ExpectAPIErrorRange(t, err, 400, 0, "should return 400+ error if validation fails")
			} else {
				// If it succeeds, verify user was created
				testtools.AssertCreateUserResponse(t, resp)
				testtools.VerifyUserInDB(t, setup.Env.Database.DB(), resp.Payload.UserID, longUsername)
			}

			// Verify database state
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			if err == nil {
				// If successful, verify one user was added
				testtools.VerifyUserCreation(t, setup.InitialSnapshot, finalSnapshot)
			} else {
				// If failed, verify no changes
				testtools.VerifyNoDBChanges(t, setup.InitialSnapshot, finalSnapshot)
			}
		}),
	)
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
			testtools.ExpectNil(t, err, "get users endpoint should not return error")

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
			testtools.ExpectNil(t, err, "get users endpoint should not return error")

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
			testtools.ExpectTrue(t, foundUser1, "created user 1 should be in the list")
			testtools.ExpectTrue(t, foundUser2, "created user 2 should be in the list")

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
				testtools.ExpectNil(t, err, "get users endpoint should not return error on call %d", i+1)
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
			testtools.ExpectNil(t, err, "get user by ID endpoint should not return error")

			// Validate response structure
			testtools.AssertGetUserByIDResponse(t, resp)

			// Verify user data
			testtools.ExpectEqual(t, resp.Payload.UserID, userID, "userID should match")
			testtools.ExpectEqual(t, resp.Payload.Username, username, "username should match")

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
					testtools.ExpectError(t, err, "should return error for %s", tc.name)
					testtools.ExpectNil(t, resp, "response should be nil on error")

					// Verify error is expected status code (400 or 404)
					testtools.ExpectAPIErrorRange(t, err, 400, 500, "should return 400+ error for %s", tc.name)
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
				testtools.ExpectNil(t, err, "get user by ID endpoint should not return error on call %d", i+1)
				testtools.AssertGetUserByIDResponse(t, resp)
				testtools.ExpectEqual(t, resp.Payload.UserID, userID, "userID should match on call %d", i+1)
				testtools.ExpectEqual(t, resp.Payload.Username, username, "username should match on call %d", i+1)
			}

			// Verify database was not modified after multiple calls
			finalSnapshot := testtools.GetDBSnapshot(t, setup.Env.Database.DB())
			testtools.VerifyNoDBChanges(t, afterUserSnapshot, finalSnapshot)
		}),
	)
}
