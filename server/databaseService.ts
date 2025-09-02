import sqlite3 from 'sqlite3';
import { open } from 'sqlite';

export class DatabaseService {
  private db: any;
  private dbPath: string;

  constructor(dbPath: string) {
    this.dbPath = dbPath;
  }

  public async initialize(): Promise<void> {
    try {
      this.db = await open({
        filename: this.dbPath,
        driver: sqlite3.Database,
        mode: sqlite3.OPEN_READWRITE | sqlite3.OPEN_CREATE,
      });
      console.log('Database connection established successfully.');
      await this.createTables();
    } catch (error) {
      console.error('Failed to initialize database:', error);
      throw error;
    }
  }

  private async createTables(): Promise<void> {
    const schema = `
            CREATE TABLE IF NOT EXISTS users (
                user_id INTEGER PRIMARY KEY AUTOINCREMENT,
                username TEXT UNIQUE NOT NULL,
                created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
            );

            CREATE TABLE IF NOT EXISTS accounts (
                account_id INTEGER PRIMARY KEY AUTOINCREMENT,
                user_id INTEGER NOT NULL,
                account_type TEXT NOT NULL CHECK(account_type IN ('debit', 'investment')),
                balance REAL NOT NULL DEFAULT 0.0,
                status TEXT NOT NULL CHECK(status IN ('active', 'blocked')) DEFAULT 'active',
                FOREIGN KEY(user_id) REFERENCES users(user_id)
            );

            CREATE TABLE IF NOT EXISTS cards (
                card_id INTEGER PRIMARY KEY AUTOINCREMENT,
                account_id INTEGER NOT NULL,
                card_number TEXT UNIQUE NOT NULL,
                status TEXT NOT NULL CHECK(status IN ('active', 'blocked')) DEFAULT 'active',
                FOREIGN KEY(account_id) REFERENCES accounts(account_id)
            );

            CREATE TABLE IF NOT EXISTS transactions (
                transaction_id INTEGER PRIMARY KEY AUTOINCREMENT,
                source_account_id INTEGER NOT NULL,
                destination_account_id INTEGER NOT NULL,
                amount REAL NOT NULL,
                status TEXT NOT NULL CHECK(status IN ('pending', 'completed', 'failed', 'returned')),
                timestamp TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
                FOREIGN KEY(source_account_id) REFERENCES accounts(account_id),
                FOREIGN KEY(destination_account_id) REFERENCES accounts(account_id)
            );
        `;
    await this.db.exec(schema);
    console.log('Database tables created or already exist.');
  }

  public getDbInstance(): any {
    if (!this.db) {
      throw new Error('Database not initialized. Call initialize() first.');
    }
    return this.db;
  }
}

// Example usage - commented out for testing
/*
(async () => {
  const dbPath = './bank_bug_model.db';
  const dbService = new DatabaseService(dbPath);

  try {
    await dbService.initialize();
    const db = dbService.getDbInstance();

    // Now you can use `db` to execute queries
    // For example: await db.run('INSERT INTO users (username) VALUES (?)', ['testuser']);
    console.log('Database ready for use.');
  } catch (error) {
    console.error('An error occurred during database setup:', error);
  }
})();
*/
