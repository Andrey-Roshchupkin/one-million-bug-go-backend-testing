import { faker } from '@faker-js/faker';
import { DatabaseService } from './databaseService';

export async function generateTestData(
  numberOfUsers: number,
  accountsPerUser: number,
  initialBalanceRange: { min: number; max: number }
): Promise<void> {
  const dbPath = './bank_bug_model.db';
  const dbService = new DatabaseService(dbPath);
  await dbService.initialize();
  const db = dbService.getDbInstance();

  console.log(
    `Generating ${numberOfUsers} users with ${accountsPerUser} accounts each...`
  );

  try {
    for (let i = 0; i < numberOfUsers; i++) {
      const username = faker.internet.username();
      const userResult = await db.run(
        'INSERT INTO users (username) VALUES (?)',
        [username]
      );
      const userId = userResult.lastID;

      console.log(`- Created user: ${username} (ID: ${userId})`);

      for (let j = 0; j < accountsPerUser; j++) {
        const accountType = j % 2 === 0 ? 'debit' : 'investment';
        const initialBalance = faker.number.float({
          min: initialBalanceRange.min,
          max: initialBalanceRange.max,
          fractionDigits: 2,
        });
        const accountStatus = i === 0 && j === 1 ? 'blocked' : 'active'; // Intentionally block one account for the vulnerability test

        const accountResult = await db.run(
          'INSERT INTO accounts (user_id, account_type, balance, status) VALUES (?, ?, ?, ?)',
          [userId, accountType, initialBalance, accountStatus]
        );
        const accountId = accountResult.lastID;

        const cardNumber = faker.finance.creditCardNumber();
        const cardStatus = accountStatus;

        await db.run(
          'INSERT INTO cards (account_id, card_number, status) VALUES (?, ?, ?)',
          [accountId, cardNumber, cardStatus]
        );

        if (i === 0 && j === 1) {
          console.log(
            `  - Created ${accountType} account (ID: ${accountId}) for user ${userId} with BLOCKED status and card ${cardNumber}`
          );
        } else {
          console.log(
            `  - Created ${accountType} account (ID: ${accountId}) for user ${userId} with balance ${initialBalance.toFixed(
              2
            )} and card ${cardNumber}`
          );
        }
      }
    }
    console.log('\nTest data generation completed successfully.');
  } catch (error) {
    console.error('An error occurred during data generation:', error);
  } finally {
    // We don't need to explicitly close the database connection, it's handled by sqlite
  }
}

// Check command-line arguments and run the script
const args = process.argv.slice(2);
const users = parseInt(args[0]) || 5;
const accounts = parseInt(args[1]) || 2;
const balanceMin = parseFloat(args[2]) || 1000;
const balanceMax = parseFloat(args[3]) || 10000;

generateTestData(users, accounts, { min: balanceMin, max: balanceMax });
