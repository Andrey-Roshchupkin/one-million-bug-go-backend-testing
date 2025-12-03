package model

// User represents a user in the system
// swagger:model main.User
type User struct {
	UserID   int    `json:"user_id" db:"user_id"`
	Username string `json:"username" db:"username"`
}

// Account represents a bank account
// swagger:model main.Account
type Account struct {
	AccountID   int    `json:"account_id" db:"account_id"`
	UserID      int    `json:"user_id" db:"user_id"`
	AccountType string `json:"account_type" db:"account_type"`                              // "debit" or "investment"
	Balance     Money  `json:"balance" db:"balance" swaggertype:"string" example:"1000.50"` // stored in cents, serialized as decimal string
	Status      string `json:"status" db:"status"`                                          // "active" or "blocked"
}

// Card represents a card linked to an account
// swagger:model main.Card
type Card struct {
	CardID     int    `json:"card_id" db:"card_id"`
	AccountID  int    `json:"account_id" db:"account_id"`
	CardNumber string `json:"card_number" db:"card_number"`
	Status     string `json:"status" db:"status"` // "active" or "blocked"
}

// Transaction represents a transaction between accounts
type Transaction struct {
	TransactionID        int    `json:"transaction_id" db:"transaction_id"`
	SourceAccountID      int    `json:"source_account_id" db:"source_account_id"`
	DestinationAccountID int    `json:"destination_account_id" db:"destination_account_id"`
	Amount               Money  `json:"amount" db:"amount" swaggertype:"string" example:"100.50"` // stored in cents, serialized as decimal string
	Status               string `json:"status" db:"status"`                                       // "pending", "completed", "failed", "returned"
	Timestamp            string `json:"timestamp" db:"timestamp"`
}

// AccountWithCards represents an account with its associated cards
// swagger:model main.AccountWithCards
type AccountWithCards struct {
	Account
	Cards []Card `json:"cards"`
}

// UserWithAccounts represents a user with all their accounts and cards
// swagger:model main.UserWithAccounts
type UserWithAccounts struct {
	User
	Accounts []AccountWithCards `json:"accounts"`
}

// Request/Response models

// TransferRequest represents a transfer request
// swagger:model main.TransferRequest
type TransferRequest struct {
	SourceCardNumber      string `json:"sourceCardNumber" binding:"required" example:"1234567890123456"`
	DestinationCardNumber string `json:"destinationCardNumber" binding:"required" example:"9876543210987654"`
	Amount                string `json:"amount" binding:"required" example:"100.50"` // Decimal string, e.g., "100.50"
}

// CreateUserRequest represents a request to create a user
// swagger:model main.CreateUserRequest
type CreateUserRequest struct {
	Username string `json:"username" binding:"required" example:"john_doe"`
}

// CreateUserResponse represents a response after creating a user
// swagger:model main.CreateUserResponse
type CreateUserResponse struct {
	Message string `json:"message" example:"User created successfully"`
	UserID  int64  `json:"userId" example:"1"`
}

// CreateAccountRequest represents a request to create an account
// swagger:model main.CreateAccountRequest
type CreateAccountRequest struct {
	UserID         int    `json:"userId" binding:"required" example:"1"`
	AccountType    string `json:"accountType" binding:"required,oneof=debit investment" example:"debit" enums:"debit,investment"`
	InitialBalance string `json:"initialBalance" binding:"required" example:"1000.00"` // Decimal string, e.g., "1000.00"
	CardNumber     string `json:"cardNumber" binding:"required" example:"1234567890123456"`
	Status         string `json:"status" example:"active" enums:"active,blocked"`
}

// CreateAccountResponse represents a response after creating an account
// swagger:model main.CreateAccountResponse
type CreateAccountResponse struct {
	Message    string `json:"message" example:"Account and card created successfully"`
	AccountID  int64  `json:"accountId" example:"1"`
	CardNumber string `json:"cardNumber" example:"1234567890123456"`
}

// GenerateTestDataRequest represents a request to generate test data
// swagger:model main.GenerateTestDataRequest
type GenerateTestDataRequest struct {
	NumberOfUsers   int    `json:"numberOfUsers" example:"5" minimum:"1" maximum:"100"`
	AccountsPerUser int    `json:"accountsPerUser" example:"2" minimum:"1" maximum:"10"`
	BalanceMin      string `json:"balanceMin" example:"1000.00"`  // Decimal string
	BalanceMax      string `json:"balanceMax" example:"10000.00"` // Decimal string
}

// GenerateTestDataResponse represents a response after generating test data
// swagger:model main.GenerateTestDataResponse
type GenerateTestDataResponse struct {
	Message string `json:"message" example:"Test data generated successfully: 5 users with 2 accounts each"`
}

// ErrorResponse represents an error response
// swagger:model main.ErrorResponse
type ErrorResponse struct {
	Error   string `json:"error" example:"Invalid request"`
	Details string `json:"details,omitempty" example:"Additional error details"`
}

// HealthResponse represents a health check response
// swagger:model main.HealthResponse
type HealthResponse struct {
	Status    string `json:"status" example:"ok"`
	Timestamp string `json:"timestamp" example:"2024-01-01T00:00:00Z"`
	Uptime    int    `json:"uptime" example:"3600"`
}
