package testtools

// SQL queries used in tests
// These queries are extracted from assertions.go to make them easier to maintain
// when database schema changes.

const (
	// User queries
	QuerySelectUserByID = "SELECT username FROM users WHERE user_id = $1"

	// Account queries
	QuerySelectAccountByID      = "SELECT user_id, account_type, balance, status FROM accounts WHERE account_id = $1"
	QuerySelectAccountBalance   = "SELECT balance FROM accounts WHERE account_id = $1"
	QuerySelectTotalBalance     = "SELECT COALESCE(SUM(balance), 0)::BIGINT FROM accounts"
	QuerySelectNegativeBalances = "SELECT COUNT(*) FROM accounts WHERE balance < 0"

	// Card queries
	QuerySelectCardByID       = "SELECT account_id, card_number, status FROM cards WHERE card_id = $1"
	QuerySelectCardIDByNumber = "SELECT card_id FROM cards WHERE card_number = $1"
	QueryCountCardsByAccount  = "SELECT COUNT(*) FROM cards WHERE account_id = $1"

	// Transaction queries
	// Note: Uses exact comparison since amount is stored as BIGINT (cents)
	QuerySelectTransaction = `SELECT transaction_id, source_account_id, destination_account_id, amount, status 
	                         FROM transactions 
	                         WHERE source_account_id = $1 AND destination_account_id = $2 
	                         AND amount = $3
	                         ORDER BY timestamp DESC LIMIT 1`

	// Table count query (used with fmt.Sprintf for table name)
	QueryCountTableRecords = "SELECT COUNT(*) FROM %s"
)
