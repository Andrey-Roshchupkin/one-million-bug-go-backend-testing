import express from 'express';
const { Router } = express;
type Request = express.Request;
type Response = express.Response;
import { Database } from 'sqlite';

export const transactionRouter = Router();

/**
 * @swagger
 * components:
 *   schemas:
 *     TransferRequest:
 *       type: object
 *       properties:
 *         sourceCardNumber:
 *           type: string
 *           description: Card number of the source account
 *         destinationCardNumber:
 *           type: string
 *           description: Card number of the destination account
 *         amount:
 *           type: number
 *           minimum: 0.01
 *           description: Amount to transfer (must be positive)
 *       required:
 *         - sourceCardNumber
 *         - destinationCardNumber
 *         - amount
 *     TransferResponse:
 *       type: object
 *       properties:
 *         message:
 *           type: string
 *           description: Transaction status message
 *     Transaction:
 *       type: object
 *       properties:
 *         transaction_id:
 *           type: integer
 *           description: Unique identifier for the transaction
 *         source_account_id:
 *           type: integer
 *           description: ID of the source account
 *         destination_account_id:
 *           type: integer
 *           description: ID of the destination account
 *         amount:
 *           type: number
 *           description: Transaction amount
 *         status:
 *           type: string
 *           enum: [completed, failed, pending]
 *           description: Transaction status
 *         created_at:
 *           type: string
 *           format: date-time
 *           description: Transaction timestamp
 */

/**
 * @swagger
 * tags:
 *   name: Transactions
 *   description: Financial transaction operations
 */

/**
 * @swagger
 * /api/transactions/transfer:
 *   post:
 *     summary: Transfer funds between accounts
 *     description: |
 *       Transfers funds from one account to another.
 *       
 *       This endpoint handles money transfers between different accounts and cards.
 *       
 *     tags: [Transactions]
 *     requestBody:
 *       required: true
 *       content:
 *         application/json:
 *           schema:
 *             $ref: '#/components/schemas/TransferRequest'
 *     responses:
 *       200:
 *         description: Transaction completed (may contain vulnerability)
 *         content:
 *           application/json:
 *             schema:
 *               $ref: '#/components/schemas/TransferResponse'
 *       400:
 *         description: Invalid transfer details or insufficient funds
 *         content:
 *           application/json:
 *             schema:
 *               $ref: '#/components/schemas/ErrorResponse'
 *       404:
 *         description: One or both cards not found
 *         content:
 *           application/json:
 *             schema:
 *               $ref: '#/components/schemas/ErrorResponse'
 *       500:
 *         description: Transaction failed
 *         content:
 *           application/json:
 *             schema:
 *               $ref: '#/components/schemas/ErrorResponse'
 */
transactionRouter.post('/transfer', async (req: Request, res: Response) => {
  const { sourceCardNumber, destinationCardNumber, amount } = req.body;
  const db = (req as any).db as Database;

  if (!sourceCardNumber || !destinationCardNumber || !amount || amount <= 0) {
    return res.status(400).json({ error: 'Invalid transfer details' });
  }

  await db.run('BEGIN TRANSACTION');
  try {
    const sourceCard = await db.get(
      'SELECT * FROM cards WHERE card_number = ?',
      [sourceCardNumber]
    );
    const destinationCard = await db.get(
      'SELECT * FROM cards WHERE card_number = ?',
      [destinationCardNumber]
    );

    if (!sourceCard || !destinationCard) {
      await db.run('ROLLBACK');
      return res.status(404).json({ error: 'One or both cards not found' });
    }

    const sourceAccount = await db.get(
      'SELECT * FROM accounts WHERE account_id = ?',
      [sourceCard.account_id]
    );
    const destinationAccount = await db.get(
      'SELECT * FROM accounts WHERE account_id = ?',
      [destinationCard.account_id]
    );

    if (sourceAccount.status === 'blocked' || sourceAccount.balance < amount) {
      await db.run('ROLLBACK');
      return res
        .status(400)
        .json({ error: 'Source account is blocked or has insufficient funds' });
    }

    // 1. Debit the source account
    console.log(
      `[LOG]: Debiting source account ${sourceAccount.account_id} with amount ${amount}`
    );
    await db.run(
      'UPDATE accounts SET balance = balance - ? WHERE account_id = ?',
      [amount, sourceAccount.account_id]
    );

    // --- THE VULNERABILITY IS HERE ---
    if (destinationAccount.status === 'blocked') {
      console.log(
        `[BUG]: Destination account ${destinationAccount.account_id} is blocked. Returning funds...`
      );
      await db.run(
        'UPDATE accounts SET balance = balance + ? WHERE account_id = ?',
        [amount, sourceAccount.account_id]
      );

      console.log(`[BUG]: But we are still crediting the destination account.`);
      await db.run(
        'UPDATE accounts SET balance = balance + ? WHERE account_id = ?',
        [amount, destinationAccount.account_id]
      );

      await db.run(
        'INSERT INTO transactions (source_account_id, destination_account_id, amount, status) VALUES (?, ?, ?, ?)',
        [
          sourceAccount.account_id,
          destinationAccount.account_id,
          amount,
          'failed',
        ]
      );
      await db.run('COMMIT');

      return res.status(200).json({
        message:
          'Transaction failed, but funds were returned to source account and incorrectly credited to destination.',
      });
    }

    // Complete the transaction
    console.log(
      `[LOG]: Crediting destination account ${destinationAccount.account_id} with amount ${amount}`
    );
    await db.run(
      'UPDATE accounts SET balance = balance + ? WHERE account_id = ?',
      [amount, destinationAccount.account_id]
    );

    await db.run(
      'INSERT INTO transactions (source_account_id, destination_account_id, amount, status) VALUES (?, ?, ?, ?)',
      [
        sourceAccount.account_id,
        destinationAccount.account_id,
        amount,
        'completed',
      ]
    );
    await db.run('COMMIT');

    res.status(200).json({ message: 'Transaction completed successfully' });
  } catch (error: any) {
    console.error('Transaction error:', error);
    await db.run('ROLLBACK');
    res
      .status(500)
      .json({ error: 'Transaction failed', details: error.message });
  }
});
